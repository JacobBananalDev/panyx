# Architecture

```text
File or stdin -> CLI -> Parser -> Analyzer -> Reporter -> stdout
                       errors ------------------------> stderr
```

- `cmd/panyx`: argument parsing and process exit status.
- `internal/parser`: panic messages, goroutine headers, function and location lines; preserve raw or unknown input.
- `internal/analyzer`: frame classification and candidate application locations, with explicit uncertainty.
- `internal/report`: deterministic human-readable output.
- `testdata`: synthetic, sanitized logs.

Keep parsing independent of the CLI and reporting. Use readers and writers to make tests independent of the filesystem. Analyze locally, with no network access required.
