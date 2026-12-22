$ErrorActionPreference = "Stop"
$root = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
$outDir = Join-Path $root "dist"
New-Item -ItemType Directory -Force -Path $outDir | Out-Null

$env:CGO_ENABLED = "0"
Push-Location $root
try {
  go test ./...
  go build -trimpath -ldflags="-s -w" -o (Join-Path $outDir "bridge.exe") .\cmd\bridge
  Write-Host "Built $(Join-Path $outDir 'bridge.exe')"
} finally {
  Pop-Location
}