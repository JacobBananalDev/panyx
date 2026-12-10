# Panyx

<p align="center">
  <img src="assets/panyx.png" alt="Panyx mascot investigating a stack trace" width="320">
</p>

<p align="center"><strong>Find the fault. Cut through the noise.</strong></p>

Panyx is an early-stage Go CLI project aiming to make panic logs and stack traces easier to inspect. The command-line application is currently a scaffold; log parsing and analysis are not implemented yet.

## Design goals

- Analyze panic logs locally, without uploading them or requiring network access.
- Preserve unfamiliar input and report uncertainty rather than claiming a proven root cause.
- Produce clear, deterministic summaries that help developers investigate failures.

See the [architecture](docs/architecture.md) and [roadmap](docs/roadmap.md) for the current design and planned work.

## Requirements

- Go 1.27.4 or newer
- GNU Make is optional; the native Go commands below work without it.

Panyx does not require Docker, Guix, or YSH.

## Get started

Clone the repository and build the command:

```sh
git clone https://github.com/JacobBananalDev/panyx.git
cd panyx

mkdir -p dist
go build -o dist/panyx ./cmd/panyx
```

The current scaffold can be run with `./dist/panyx`; panic-log analysis is not available yet.

## Development

Use the Go toolchain directly; Make is only a convenience:

| Make target | Native command |
| --- | --- |
| `make build` | `mkdir -p dist && go build -o dist/panyx ./cmd/panyx` |
| `make test` | `go test ./...` |
| `make lint` | `go vet ./...` |
| `make fmt` | `go fmt ./...` |
| `make clean` | `rm -f dist/panyx` |

Run the test and lint checks before submitting changes:

```sh
go test ./...
go vet ./...
```

## Contributing

Contributions and issue reports are welcome. Before starting a larger change, check the [roadmap](docs/roadmap.md) and [architecture](docs/architecture.md).

## License

See [LICENSE](LICENSE).
