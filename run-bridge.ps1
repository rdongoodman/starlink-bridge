# Load .env from this folder and start starlink-bridge (Windows).
$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot

if (-not (Test-Path ".env")) {
    Write-Host "Missing .env — copy .env.example to .env, edit it, then run this script again."
    exit 1
}

Get-Content .env | ForEach-Object {
    if ($_ -match '^\s*([^#=]+)=(.*)$') {
        Set-Item -Path "env:$($matches[1].Trim())" -Value $matches[2].Trim()
    }
}

if (-not $env:STARLINK_CLIENT_ID -or -not $env:STARLINK_CLIENT_SECRET) {
    Write-Host "Set STARLINK_CLIENT_ID and STARLINK_CLIENT_SECRET in .env"
    exit 1
}

$hasDiscord = $env:BRIDGE_DISCORD_WEBHOOK_URL -and $env:BRIDGE_DISCORD_WEBHOOK_URL -notmatch '^(your_|REPLACE)'
$hasGeneric = $env:WEBHOOK_URL -and $env:WEBHOOK_HMAC_SECRET
if (-not $hasDiscord -and -not $hasGeneric) {
    Write-Host "Set BRIDGE_DISCORD_WEBHOOK_URL and/or WEBHOOK_URL + WEBHOOK_HMAC_SECRET in .env"
    exit 1
}

$exe = if (Test-Path ".\bridge.exe") { ".\bridge.exe" } elseif (Test-Path ".\bridge") { ".\bridge" } else {
    Write-Host "bridge.exe not found in this folder."
    exit 1
}

Write-Host "Starting starlink-bridge (leave this window open). Status: http://127.0.0.1:9090/status"
& $exe