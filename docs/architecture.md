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

The `analyze` command reads a file or stdin, then passes the parsed log through the analyzer and text reporter. Parsing and output errors are reported to stderr; reports are written to stdout. Frame classification and candidate locations are heuristic and do not claim a definitive root cause.
