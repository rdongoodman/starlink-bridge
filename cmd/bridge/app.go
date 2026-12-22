package main

import (
	"context"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"starlink-bridge/internal/dispatcher"
	"starlink-bridge/internal/poller"
	"starlink-bridge/internal/resolver"
	"starlink-bridge/internal/state"
)

type bridgeApp struct {
	cfg       config
	poll      *poller.Poller
	resolve   *resolver.Resolver
	engine    *state.Engine
	dispatch  *dispatcher.Dispatcher
	dlq       *dispatcher.DLQ
	metrics   *metricsStore
	dests     []dispatcher.Destination
	inflight  sync.WaitGroup
}

func newApp(cfg config) *bridgeApp {
	httpClient := &http.Client{Timeout: 70 * time.Second}
	tokens := poller.NewTokenCache(httpClient, "")
	dlq := dispatcher.NewDLQ(cfg.DLQPath)
	return &bridgeApp{
		cfg:      cfg,
		poll:     poller.NewPoller(tokens, nil, httpClient),
		resolve:  resolver.NewResolver(),
		engine:   state.NewEngine(cfg.FlapState),
		dispatch: dispatcher.New(dlq, httpClient),
		dlq:      dlq,
		metrics:  &metricsStore{},
		dests:    cfg.Destinations,
	}
}

func (a *bridgeApp) run(ctx context.Context) error {
	batchSize := a.cfg.PollBatchSize
	linger := a.cfg.PollMaxLingerMs
	opts := poller.PollOptions{BatchSize: &batchSize, MaxLingerMs: &linger}

	for {
		if err := ctx.Err(); err != nil {
			a.inflight.Wait()
			return err
		}
		start := time.Now()
		batch, err := a.poll.Poll(ctx, a.cfg.Credentials, opts)
		latency := time.Since(start)
		if err != nil {
			slog.Error("poll failed", "err", err, "latency_ms", latency.Milliseconds())
			a.metrics.recordPoll(latency, false, 0, a.dlq.Depth())
			continue
		}

		resolved := a.resolve.ResolveBatch(batch)
		events, err := a.engine.ProcessPoll(batch, resolved)
		if err != nil {
			slog.Error("state failed", "err", err)
			a.metrics.recordPoll(latency, false, len(resolved.Alerts), a.dlq.Depth())
			continue
		}
		a.metrics.recordPoll(latency, true, len(resolved.Alerts), a.dlq.Depth())

		for _, ev := range events {
			ev := ev
			for _, dest := range a.dests {
				dest := dest
				a.inflight.Add(1)
				go func() {
					defer a.inflight.Done()
					if err := a.dispatch.Send(ctx, dest, ev); err != nil {
						slog.Error("dispatch failed", "dest", dest.ID, "event_id", ev.EventID, "err", err)
					}
					a.metrics.recordPoll(latency, true, len(resolved.Alerts), a.dlq.Depth())
				}()
			}
			if len(a.dests) == 0 {
				slog.Info("event", "type", ev.EventType, "device_id", ev.DeviceID, "event_id", ev.EventID)
			}
		}
	}
}