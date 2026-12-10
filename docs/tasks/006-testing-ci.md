# 006 — Testing and CI

## Objective
Add parser and CLI edge-case tests. Configure GitHub Actions for native Go build, vet and tests on Linux, macOS and Windows; run race tests on supported runners.

## Acceptance criteria
CI configuration is valid; go build ./..., go vet ./... and go test ./... pass; race results documented.

## Suggested Copilot prompt
Read the repository instructions and this task. Guide me through the implementation without editing files. Review and validate my changes when requested.

## Suggested commit
`ci: validate Panyx across platforms`
