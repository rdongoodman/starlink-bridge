$ErrorActionPreference = "Stop"
$root = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)

$env:STARLINK_CLIENT_ID = "e2e-dev"
$env:STARLINK_CLIENT_SECRET = "e2e-dev"
$env:STARLINK_TOKEN_URL = "http://127.0.0.1:8080/api/auth/connect/token"
$env:STARLINK_TELEMETRY_URL = "http://127.0.0.1:8080/api/public/v2/telemetry-stream"
$env:MOCKSTREAM_LISTEN_ADDR = "127.0.0.1:8080"
$env:MOCKSTREAM_SCENARIO = "normal"
$env:BRIDGE_OPS_LISTEN_ADDR = "127.0.0.1:9090"
$env:BRIDGE_DISCORD_WEBHOOK_URL = "http://127.0.0.1:9999/"
$env:BRIDGE_FLAP_OPEN_POLLS = "1"
$env:BRIDGE_POLL_MAX_LINGER_MS = "0"
Remove-Item Env:BRIDGE_DISCORD_WEBHOOK_URL_PROD -ErrorAction SilentlyContinue
Remove-Item Env:WEBHOOK_URL -ErrorAction SilentlyContinue
Remove-Item Env:BRIDGE_ENV -ErrorAction SilentlyContinue

Push-Location $root
try {
  go build -o $env:TEMP\webhooksink.exe ./cmd/webhooksink
  go build -o $env:TEMP\mockstream.exe ./cmd/mockstream
  go build -o $env:TEMP\bridge.exe ./cmd/bridge

  $sink = Start-Process -FilePath $env:TEMP\webhooksink.exe -PassThru -WindowStyle Hidden
  $mock = Start-Process -FilePath $env:TEMP\mockstream.exe -PassThru -WindowStyle Hidden
  Start-Sleep -Seconds 1
  $bridge = Start-Process -FilePath $env:TEMP\bridge.exe -PassThru -WindowStyle Hidden

  $deadline = (Get-Date).AddSeconds(45)
  $ok = $false
  while ((Get-Date) -lt $deadline) {
    try {
      $r = Invoke-RestMethod -Uri "http://127.0.0.1:9999/status" -TimeoutSec 2
      if ($r.posts -ge 1) { $ok = $true; break }
    } catch {}
    Start-Sleep -Milliseconds 500
  }

  if (-not $ok) { throw "E2E FAIL: webhooksink posts=$($r.posts) after 45s" }
  Write-Host "E2E PASS: mockstream -> bridge -> webhooksink (Discord-shaped POST count >= 1)"

  Stop-Process -Id $bridge.Id -Force -ErrorAction SilentlyContinue
  Stop-Process -Id $mock.Id -Force -ErrorAction SilentlyContinue
  Stop-Process -Id $sink.Id -Force -ErrorAction SilentlyContinue
} finally {
  Pop-Location
}