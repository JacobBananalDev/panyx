# Panyx

<p align="center">
  <img src="assets/panyx.png" alt="Panyx mascot investigating a stack trace" width="320">
</p>

<p align="center"><strong>Find the fault. Cut through the noise.</strong></p>

[![CI](https://github.com/JacobBananalDev/panyx/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/JacobBananalDev/panyx/actions/workflows/ci.yml)
[![CodeQL](https://github.com/JacobBananalDev/panyx/actions/workflows/codeql.yml/badge.svg?branch=main)](https://github.com/JacobBananalDev/panyx/actions/workflows/codeql.yml)
[![GitHub release](https://img.shields.io/github/v/release/JacobBananalDev/panyx)](https://github.com/JacobBananalDev/panyx/releases/latest)
[![Go version](https://img.shields.io/github/go-mod/go-version/JacobBananalDev/panyx)](https://github.com/JacobBananalDev/panyx/blob/main/go.mod)
[![License](https://img.shields.io/github/license/JacobBananalDev/panyx)](https://github.com/JacobBananalDev/panyx/blob/main/LICENSE)
[![Go Reference](https://pkg.go.dev/badge/github.com/JacobBananalDev/panyx.svg)](https://pkg.go.dev/github.com/JacobBananalDev/panyx)

Panyx is a lightweight, open-source CLI that helps Go developers investigate
panic logs and stack traces locally. It turns noisy traces into readable
summaries and identifies a possible application-frame candidate. Its findings
are heuristic, not a definitive root cause.

## Features

- **Flexible input:** Analyze panic logs from a file or stdin.
- **Panic patterns:** Recognize nil pointer, index out of range, and slice
  bounds out of range panic messages.
- **Stack summaries:** Parse goroutines and stack frames, with runtime,
  application-candidate, and unknown frame classifications.
- **Heuristic location:** Identify a possible failure location from a candidate
  frame in the first goroutine, without claiming a root cause.
- **Readable reports:** Get deterministic, plain-text summaries.
- **Local analysis:** Investigate logs without uploading them or requiring
  network access.
- **Color control:** Set a nonempty `NO_COLOR` to disable ANSI styling in help
  and error messages.

## Installation

Panyx requires Go 1.27.5 or newer. Install the latest release with:

```sh
go install github.com/JacobBananalDev/panyx/cmd/panyx@latest
```

Verify the installation:

```sh
panyx --help
```

If `panyx` is not found, add Go's binary directory to your `PATH`. Run
`go env GOBIN` to find it; if that is empty, use the `bin` directory inside
the first path returned by `go env GOPATH` (typically `~/go/bin` on Linux and
macOS or `%USERPROFILE%\go\bin` on Windows).

On Linux or macOS, add that directory to your shell's `PATH` in its profile
file. For example, with the default Go settings:

```sh
export PATH="$HOME/go/bin:$PATH"
```

On Windows, add the directory to your user `Path` in Environment Variables,
then open a new terminal.

To build from source instead:

```sh
git clone https://github.com/JacobBananalDev/panyx.git
cd panyx
go build -o dist/ ./cmd/panyx
```

Run the binary as `./dist/panyx` (or `.\dist\panyx.exe` in PowerShell), or
add `dist` to your `PATH` to use the commands below. For contributor setup,
see [Development](#development) and the [contribution guide](CONTRIBUTING.md).
Make, Docker, Guix, and YSH are not required to install or build Panyx.

## Quick Start

Analyze a saved panic log:

```sh
panyx analyze panic.log
```

Read from stdin when passing a log through a pipeline or shell redirection.
On Linux or macOS:

```sh
panyx analyze - < panic.log
```

In PowerShell:

```powershell
Get-Content -Raw panic.log | panyx analyze -
```

View the available commands:

```sh
panyx --help
```

For a source build, replace `panyx` with `./dist/panyx` (or
`.\dist\panyx.exe` in PowerShell).

### Example

Given this synthetic `panic.log`:

```text
panic: runtime error: index out of range [2] with length 1
goroutine 7 [running]:
runtime.gopanic()
	/usr/local/go/src/runtime/panic.go:123 +0x1
example.com/app.run()
	/workspace/app/run.go:42 +0x2
```

Run:

```sh
panyx analyze panic.log
```

Panyx reports:

```text
PANYX panic analysis

Panic message: runtime error: index out of range [2] with length 1
Panic classification: index out of range (message pattern)
Likely failure location (heuristic candidate): example.com/app.run() at /workspace/app/run.go:42

Summary: 1 goroutine; 2 frames (1 application candidate, 1 runtime frame, 0 unknown frames)

Goroutine 7 [running]: 2 frames (1 application candidate, 1 runtime frame, 0 unknown frames)
  [runtime] runtime.gopanic()
    /usr/local/go/src/runtime/panic.go:123
  [application candidate] example.com/app.run()
    /workspace/app/run.go:42
```

The report classifies the panic message and summarizes the stack frames. The
identified location is a heuristic candidate, not a definitive root cause.

## How It Works

Panyx parses the first panic message, goroutine headers, stack frames, and
available source locations. It classifies recognized panic-message patterns;
other messages remain unclassified.

Frames are categorized by function name and source path. Runtime functions or
runtime source paths identify runtime frames; other named frames are application
candidates. Frames without a usable function name are unknown unless their
source path identifies them as runtime.

For a possible failure location, Panyx selects the first application-candidate
frame in the first goroutine, excluding goroutine-creation frames. The source
location may be unavailable. A candidate may belong to a library rather than
application-owned code, and it does not establish a root cause.

Incomplete, unfamiliar, or malformed logs can produce missing or misleading
details. The parser retains some unrecognized input internally, but not all of
it appears in the report.

Analysis runs locally without network access, external analysis services, or
telemetry. Installation and development security tools may require network
access. Logs can contain sensitive data; use sanitized examples when sharing.
See the [architecture](docs/architecture.md), [security documentation](docs/security.md),
and [roadmap](docs/roadmap.md) for more information.

## Development

Install Go and Git, then clone the repository as shown in
[Installation](#installation). From the repository root, build and check the
project with:

```sh
go build ./...
go vet ./...
go test ./...
```

Make is optional for these commands but required for the local Git hooks. See
the [contribution guide](CONTRIBUTING.md) for setup and additional checks.

## Contributing

Contributions and issue reports are welcome. Browse or open a
[GitHub issue](https://github.com/JacobBananalDev/panyx/issues) for bugs and
feature requests, and see the [contribution guide](CONTRIBUTING.md) to get
started. The [architecture](docs/architecture.md) and [roadmap](docs/roadmap.md)
provide design and planning context.

For private vulnerability reports, see [SECURITY.md](SECURITY.md).

## License

Panyx is available under the [MIT License](LICENSE).
