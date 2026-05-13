# Bespoke — Agent Instructions

## Tech Stack
- Language: Go 1.23+
- CLI framework: [Cobra](https://github.com/spf13/cobra) for command structure
- Config: [Viper](https://github.com/spf13/viper) for configuration management
- These are non-negotiable; do not introduce alternative libraries for these concerns.

## Commands
- `go build ./...` — build
- `go test ./...` — run tests
- `go vet ./...` — lint

## Conventions
- All CLI commands live under `cmd/`
- Config schema types live under `internal/config/`
- Keep Cobra command definitions thin; business logic belongs in `internal/`