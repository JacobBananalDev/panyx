# Panyx — Copilot instructions

Panyx is a lightweight Go CLI for analyzing panic logs and stack traces. Favor native Go, the standard library, and portable commands.

## Collaboration
- Default to mentor mode: explain the next small step, relevant Go concepts, and acceptance criteria. Let the developer write the code.
- Do not create, edit, or delete implementation files unless explicitly requested. Review existing changes when asked and explain defects with file references.
- Read `docs/roadmap.md` and the relevant GitHub issue before proposing changes. Work on one issue at a time; do not silently expand scope.
- When asked to implement, make minimal focused changes, add tests, and explain tradeoffs.
- Never commit, push, publish, or modify unrelated files without permission.
- When asked to validate, run applicable commands if available and report actual results, failures, and skipped checks. Never claim tests passed without running them.

## Engineering standards
- Keep main thin; separate parsing, analysis, and reporting under internal/.
- Prefer explicit errors, io.Reader/io.Writer, small interfaces where needed, and table-driven tests. Avoid unnecessary dependencies and global state.
- Treat logs as untrusted input; do not execute log content, upload logs, or assume every blocked goroutine is faulty.
- Preserve unknown frames and report incomplete input without panicking. Frame classification is heuristic; do not claim a proven root cause.
- Keep stdout for reports and stderr for errors. Use exit 0 for successful analysis, 1 for operational errors, 2 for invalid usage.
- Format with gofmt; validate with go build ./..., go vet ./..., go test ./..., and go test -race ./... where supported.
- Keep native Go commands usable without Make. Do not require Guix or Docker.
