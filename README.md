# simple-recommendations

A minimal recommendations service for a stack-building exercise. It builds the final stack for one viewer.

## What It Does

The service takes candidate lists from several sources, merges them, ranks the candidates, and fills a final stack of 12 to 20 recommendations.

## Architecture

### Sources
Each source returns a candidate list with a fixed cap. A source drops candidates that cannot be shown.

### Merge and rank
The builder joins the lists, removes duplicate users, and orders the candidates by ranking score.

### Finalize and fill
The final pass applies the final checks and fills the stack.

## Quick Start

Requires Go 1.22 or newer.

```bash
./setup.sh
```

On Windows:

```powershell
powershell -ExecutionPolicy Bypass -File setup.ps1
```

Or run the steps by hand:

```bash
go test ./...
go build ./...
go run ./cmd/demo
```

## Usage

```bash
go run ./cmd/demo
go run ./cmd/demo -viewer u_002
```

## Layout

- `internal/stack` — pipeline and stack builder
- `internal/util` — shared helpers
- `internal/model` — data types
- `internal/obs` — structured logging
- `cmd/demo` — local runner for one viewer

## Requirements

- Go 1.22 or newer
- No external services or API keys

## Configuration

- `internal/stack/config.go` holds the stack size targets.
- `internal/stack/testdata/candidates_40.json` holds the sample list.

## Docs

See `docs/stack.md` for the pipeline contract.
