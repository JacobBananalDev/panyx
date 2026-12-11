# Panyx

<p align="center">
  <img src="assets/panyx.png" alt="Panyx mascot investigating a stack trace" width="320">
</p>

<p align="center"><strong>Find the fault. Cut through the noise.</strong></p>

Panyx is a lightweight Go CLI for inspecting panic logs and stack traces locally. The `analyze` command summarizes the panic message, goroutines, and stack frames, and identifies a likely application-frame candidate when possible. Its classifications are heuristic and do not claim a definitive root cause.

## Design goals

- Analyze panic logs locally, without uploading them or requiring network access.
- Preserve unfamiliar input and report uncertainty rather than claiming a proven root cause.
- Produce clear, deterministic summaries that help developers investigate failures.

See the [architecture](docs/architecture.md) and [roadmap](docs/roadmap.md) for the current design and planned work.

## Requirements

- Go 1.27.5 or newer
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

Analyze a panic log from a file:

```sh
./dist/panyx analyze path/to/panic.log
```

Or read a log from stdin:

```sh
./dist/panyx analyze - < path/to/panic.log
```

Reports are plain text. Unknown frame classifications and missing information
are shown without guessing. A nonempty `NO_COLOR` disables ANSI styling in help
and error messages.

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

Contributions and issue reports are welcome. Browse or open a
[GitHub issue](https://github.com/JacobBananalDev/panyx/issues) for bugs and
feature requests; planned release work is organized in
[milestones](https://github.com/JacobBananalDev/panyx/milestones). See the
[contribution guide](CONTRIBUTING.md) to get started.

For private vulnerability reports, see [SECURITY.md](SECURITY.md).

## License

See [LICENSE](LICENSE).
