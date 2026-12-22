# Build & package (`cmd/bridge`)

Pure Go static binary (no CGO). Load secrets via environment at runtime only.

## Prerequisites

```powershell
go version
```

## Windows `.exe`

```powershell
.\scripts\build.ps1
# Output: dist\bridge.exe
```

Manual:

```powershell
$env:CGO_ENABLED = "0"
go build -trimpath -ldflags="-s -w" -o dist\bridge.exe .\cmd\bridge
```

## Linux binary (from Windows cross-compile)

```powershell
$env:CGO_ENABLED = "0"
$env:GOOS = "linux"
$env:GOAMD64 = "v1"
go build -trimpath -ldflags="-s -w" -o dist\bridge-linux-amd64 .\cmd\bridge
Remove-Item Env:GOOS
```

On Linux/macOS:

```bash
./scripts/build.sh
# Output: dist/bridge
```

## Docker

```bash
docker build -t starlink-bridge:local .
docker run --rm -p 9090:9090 \
  -e STARLINK_CLIENT_ID -e STARLINK_CLIENT_SECRET \
  -e STARLINK_TELEMETRY_URL -e STARLINK_TOKEN_URL \
  -e BRIDGE_DISCORD_WEBHOOK_URL \
  starlink-bridge:local
```

Pass credentials with env files or orchestrator secrets; never bake them into the image.

## Verify

```powershell
go test ./...
go build -o dist\bridge.exe .\cmd\bridge
```