# Architecture

```text
File or stdin -> CLI -> Parser -> Analyzer -> Reporter -> stdout
                       errors ------------------------> stderr
```

- `cmd/panyx`: process entry point; passes arguments and streams to the CLI and exits with its status.
- `internal/cli`: argument parsing, command dispatch, help, and error handling.
- `internal/parser`: panic messages, goroutine headers, function and location lines; preserve raw or unknown input.
- `internal/analyzer`: frame classification and candidate application locations, with explicit uncertainty.
- `internal/report`: deterministic human-readable output.
- `testdata`: synthetic, sanitized logs.

Keep parsing independent of the CLI and reporting. Use readers and writers to make tests independent of the filesystem. Analyze locally, with no network access required.

Analysis is not implemented yet. Until the parser and analyzer are available, `analyze` reports this as an operational error; it does not read the input.
