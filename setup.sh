#!/usr/bin/env bash
# One-shot bootstrap for macOS / Linux.
# Checks the Go toolchain, then runs the tests and builds the demo.

set -euo pipefail

echo "🛠  simple-recommendations setup (macOS/Linux)"

if ! command -v go >/dev/null 2>&1; then
  echo "Go is not installed."
  echo "Install Go 1.22 or newer: https://go.dev/dl/"
  exit 1
fi

echo "Using $(go env GOVERSION)"

echo "🧪 Running tests …"
go test ./...

echo "🔨 Building …"
go build ./...

echo -e "\n✅  Setup complete. Run: go run ./cmd/demo\n"
