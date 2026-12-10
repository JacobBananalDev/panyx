# Panyx

<p align="center">
  <img src="assets/panyx.png" alt="Panyx mascot investigating a stack trace" width="320">
</p>

<p align="center"><strong>Find the fault. Cut through the noise.</strong></p>

Panyx is an early-stage Go CLI project aiming to make panic logs and stack traces easier to inspect. The CLI provides help and validates `analyze` arguments, but log parsing and analysis are not implemented yet.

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

Run `./dist/panyx` for help. The `analyze` command reports that analysis is not implemented yet and does not read its input.

Output uses ANSI colors by default, including when redirected. Set `NO_COLOR`
to a nonempty value to disable them.

## Development

Use the Go toolchain directly; Make is only a convenience:

| Make target | Native command |
| --- | --- |
| `make run` | `go run ./cmd/panyx` |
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

Contributions and issue reports are welcome. See the [contribution guide](CONTRIBUTION.md) to get started.

## License

See [LICENSE](LICENSE).
