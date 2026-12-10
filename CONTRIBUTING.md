# Contributing to Panyx

Contributions and issue reports are welcome. Before starting a larger change,
check the [roadmap](docs/roadmap.md) and [architecture](docs/architecture.md).
For substantial changes, consider opening an issue to discuss the approach.

## Development

Install Go 1.27.4 or newer and Git. GNU Make is optional; Docker and Guix are
not required. Native Go commands remain available without Make.

Make focused changes and add tests for new or changed behavior. Keep the command
entry point thin and prefer the Go standard library. Check the active task
document and work on one task at a time.

## Git hooks

Install the repository's local hooks with:

```sh
git config --local core.hooksPath hooks
```

Or use `make hooks` where Make is available. Run `make hooks-check` to verify
the hook setup. On Windows, run Git commands and hooks from Git Bash.

Hooks provide local feedback for formatting, static analysis including Gosec,
staged secrets, conflict markers, commit messages, tests, builds, and dependency
vulnerabilities. They are not a security boundary and may be bypassed; CI runs
the required validation independently.

## Validation

Without Make, run the native Go checks:

```sh
go fmt ./...
go build ./...
go vet ./...
go test ./...
go test -race ./...  # where supported
```

With Make, `make check` runs the core checks and `make ci` runs the CI validation
set. Run `make security` for security checks, including Gosec, or `make vuln`
and `make secrets` for the corresponding focused checks. `make setup` prepares
local development tools, including the pinned Gosec version.

## Logs and test data

Treat logs as untrusted input. Panyx processes crash logs locally; do not upload
or transmit their contents through tests, hooks, CI, or issue reports. Use
synthetic, sanitized examples, including for secret-detection tests. Preserve
unfamiliar input and describe analysis findings as heuristics, not proven root
causes.

Report vulnerabilities privately as described in [SECURITY.md](SECURITY.md).

## Submitting changes

Open a pull request describing the change, why it is needed, and the checks you
ran. Mention any relevant issue and note any checks you could not run.
