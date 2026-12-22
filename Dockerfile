# Minimal runtime image for cmd/bridge (static Go binary).
FROM golang:1.27-alpine AS build
RUN apk add --no-cache ca-certificates git
WORKDIR /src
COPY go.mod ./
COPY cmd/ ./cmd/
COPY internal/ ./internal/
ENV CGO_ENABLED=0
RUN go build -trimpath -ldflags="-s -w" -o /bridge ./cmd/bridge

FROM alpine:3.20
RUN apk add --no-cache ca-certificates \
 && adduser -D -H -u 10001 bridge
USER bridge
COPY --from=build /bridge /bridge
EXPOSE 9090
ENTRYPOINT ["/bridge"]