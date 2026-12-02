# Requires PowerShell 5+.
# One-liner: powershell -ExecutionPolicy Bypass -File setup.ps1

$ErrorActionPreference = 'Stop'
Write-Host "🛠  simple-recommendations setup (Windows)" -ForegroundColor Cyan

if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
  Write-Host "Go is not installed. Install Go 1.22 or newer: https://go.dev/dl/" -ForegroundColor Red
  exit 1
}

Write-Host "Using $(go env GOVERSION)" -ForegroundColor Yellow

Write-Host "🧪 Running tests …" -ForegroundColor Yellow
go test ./...

Write-Host "🔨 Building …" -ForegroundColor Yellow
go build ./...

Write-Host "`n✅  Setup complete. Run: go run .\cmd\demo" -ForegroundColor Green
