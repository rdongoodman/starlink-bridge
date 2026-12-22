package main

import (
	"context"
	"math/rand"
	"sync"
	"time"
)

type fleetOverrides struct {
	disruptPhase map[string]int
	chaos        map[string]string
}

type fleetController struct {
	mu               sync.Mutex
	seq              int
	disruptInterval  time.Duration
	disruptDevices   []string
	disruptPhase     map[string]int
	chaos            map[string]string
}

func newFleetController(interval time.Duration) *fleetController {
	devs := []string{
		fleetDeviceID(1), fleetDeviceID(2), fleetDeviceID(3), fleetDeviceID(4),
	}
	return &fleetController{
		disruptInterval: interval,
		disruptDevices:  devs,
		disruptPhase:    make(map[string]int),
		chaos:           make(map[string]string),
	}
}

func (c *fleetController) poll() ([]any, map[string]map[string]string) {
	c.mu.Lock()
	seq := c.seq
	c.seq++
	ov := c.snapshotLocked()
	c.mu.Unlock()
	return fleetBatch(seq, ov), fleetAlertsEnum()
}

func (c *fleetController) snapshotLocked() *fleetOverrides {
	ov := &fleetOverrides{
		disruptPhase: make(map[string]int, len(c.disruptPhase)),
		chaos:        make(map[string]string, len(c.chaos)),
	}
	for k, v := range c.disruptPhase {
		ov.disruptPhase[k] = v
	}
	for k, v := range c.chaos {
		ov.chaos[k] = v
	}
	return ov
}

func (c *fleetController) runDisrupt(ctx context.Context) {
	if c.disruptInterval <= 0 {
		return
	}
	ticker := time.NewTicker(c.disruptInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.advanceDisrupt()
		}
	}
}

func (c *fleetController) advanceDisrupt() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, id := range c.disruptDevices {
		c.disruptPhase[id] = (c.disruptPhase[id] + 1) % 4
	}
}

func (c *fleetController) applyChaos(action, deviceID string) (string, string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if deviceID == "" {
		deviceID = fleetDeviceID(rand.Intn(fleetTotal) + 1)
	}
	switch action {
	case "", "random":
		switch rand.Intn(3) {
		case 0:
			action = "alert"
		case 1:
			action = "silence"
		default:
			action = "recovery"
		}
	}
	switch action {
	case "alert":
		c.chaos[deviceID] = "alert"
	case "silence":
		c.chaos[deviceID] = "silent"
	case "recovery":
		delete(c.chaos, deviceID)
	default:
		action = "recovery"
		delete(c.chaos, deviceID)
	}
	return deviceID, action
}