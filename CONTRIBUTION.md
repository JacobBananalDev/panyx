# Contributing to Panyx

Contributions and issue reports are welcome. Before starting a larger change,
check the [roadmap](docs/roadmap.md) and [architecture](docs/architecture.md).
For substantial changes, consider opening an issue to discuss the approach.

## Development

Install Go 1.27.4 or newer. GNU Make is optional; Docker and Guix are not
required.

Make focused changes, and add tests for new or changed behavior. Keep the
command entry point thin and prefer the Go standard library.

Before submitting, run:

```sh
go fmt ./...
go build ./...
go vet ./...
go test ./...
go test -race ./...  # where supported
```

## Logs and test data

Treat logs as untrusted input. Do not execute or upload log contents, and use
synthetic, sanitized examples in tests and issue reports. Preserve unfamiliar
input and describe analysis findings as heuristics, not proven root causes.

## Submitting changes

Open a pull request describing the change, why it is needed, and the checks you
ran. Mention any relevant issue and note any checks you could not run.
