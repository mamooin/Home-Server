# HomeCtl

HomeCtl is a Go-based command-line tool for checking and documenting the health of a home server or VM environment.

The project starts as a small CLI and will grow through focused stages: local storage, system diagnostics, Docker checks, monitored services, history, reports, and end-to-end tests.

## Quick Start

```bash
go run ./cmd/homectl --help
go test ./...
```

## Development

```bash
make fmt
make test
make vet
```
