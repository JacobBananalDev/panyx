# Contributing to Panyx

Contributions and issue reports are welcome. Before starting a larger change,
check the [roadmap](docs/roadmap.md) and [architecture](docs/architecture.md).
For bugs and feature requests, search or open a
[GitHub issue](https://github.com/JacobBananalDev/panyx/issues) to discuss the
scope. Accepted work may be organized into
[release milestones](https://github.com/JacobBananalDev/panyx/milestones).

## Development

Install Go 1.27.5 or newer and Git. GNU Make is optional for native Go commands;
contributors who enable local hooks need Make. Docker and Guix are not required.

Make focused changes and add tests for new or changed behavior. Keep the command
entry point thin and prefer the Go standard library. Use the related GitHub
issue to clarify scope and acceptance expectations.

## Git hooks

Install the repository's local hooks with:

```sh
git config --local core.hooksPath .hooks
```

Or use `make hooks` where Make is available. Run `make hooks-check` to verify
the hook setup. The hooks use Make targets. On Windows, install Make and run Git
commands and hooks from Git Bash.

The `pre-commit` hook checks formatting, static analysis including Gosec, staged
secrets, and conflict markers. `commit-msg` enforces Conventional Commits,
`post-commit` prints a non-blocking reminder, and `pre-push` runs CI checks,
including tests, a build, and vulnerability scanning. Hooks provide local
feedback and may be bypassed; CI runs the required validation independently.

## Validation

Without Make, run the native Go checks:

```sh
go fmt ./...
go build ./...
go vet ./...
go test ./...
go test -race ./...  # where supported
```

With Make, `make fmt-check` verifies formatting without modifying files;
`make fmt` applies formatting. `make check` runs formatting validation, lint,
tests, and build checks. Use `make security` for module integrity and Gosec,
`make vuln` for govulncheck, and `make secrets` for staged changes. `make ci`
runs the full CI validation set, including a working-tree secret scan.

Run `make setup` to download the pinned development tools and install hooks in
this clone. Make is not required for native Go build and test commands, but it
is required when the local hooks are enabled.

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
