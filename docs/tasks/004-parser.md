# 004 — Parser

## Objective
Parse panic messages, goroutine headers, function names, source locations and line numbers. Handle multiple goroutines, truncated input and unknown lines. Add synthetic fixtures and table-driven tests.

## Acceptance criteria
Valid fixtures produce expected structured frames; malformed input never panics; scanner errors propagate.

## Suggested Copilot prompt
Read the repository instructions and this task. Guide me through the implementation without editing files. Review and validate my changes when requested.

## Suggested commit
`feat: parse Go panic logs`
