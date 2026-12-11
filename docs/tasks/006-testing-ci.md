# 006 — Testing, CI/CD, and Repository Security

## Objective
Add parser and CLI edge-case tests; establish reproducible local checks, lightweight version-controlled Git hooks, and independent GitHub Actions security validation. Keep native Go build and test commands usable without Make or optional tooling.

## Acceptance criteria
- Parser and CLI edge cases have focused tests. `go build ./...`, `go vet ./...`, `go test ./...`, and `go test -race ./...` pass where supported; race-test platform coverage is documented.
- GitHub Actions validate build, vet, tests, and applicable security checks on supported platforms. Workflows use pinned third-party actions, least-privilege permissions, and do not expose secrets or privileged credentials to untrusted pull request code.
- The CI workflow uses read-only permissions on pull requests. CodeQL's write-capable analysis runs only on trusted pushes to `main` and on a schedule; no workflow uses `pull_request_target` or passes repository secrets to untrusted pull request code.
- CI is the authoritative enforcement boundary; local hooks are an opt-in contributor aid and can be bypassed without bypassing CI validation.
- The version-controlled `.hooks/` directory contains portable `pre-commit`, `commit-msg`, `post-commit`, and `pre-push` hooks. `pre-commit` checks Go formatting without modifying source, static analysis, staged secrets, and merge-conflict markers; `commit-msg` enforces Conventional Commits; `post-commit` prints a non-blocking confirmation; `pre-push` runs tests, build validation, and vulnerability scanning.
- Hook failures explain what failed and how to fix it. Hook setup uses `git config --local core.hooksPath .hooks`; Windows contributors can use Git Bash.
- The Makefile provides `setup`, `tools`, `hooks`, `hooks-check`, `security`, `vuln`, `secrets`, `check`, and `ci`, reusing existing targets rather than duplicating commands. Make is optional for native Go commands; contributors who enable local hooks need Make.
- Evaluate and integrate appropriate versions of govulncheck, Gosec, Gitleaks, CodeQL, and Dependabot. Pin development tool versions and GitHub Actions dependencies; avoid unnecessary runtime dependencies.
- Add `SECURITY.md`, `CONTRIBUTING.md`, and `docs/security.md`, and update this task, `docs/architecture.md`, `docs/roadmap.md`, and `docs/copilot-prompts.md`. Cover prerequisites, hook installation, security checks, vulnerability reporting, and responsible disclosure.
- Document and preserve the local-only handling of crash logs: sensitive log contents must not be uploaded or transmitted externally by Panyx, hooks, or CI.
- Validate successful and failing hook paths, including invalid commit messages, formatting violations, failed tests, and staged secret detection using synthetic secrets only. Record commands and results; do not use real credentials in tests.

## Suggested Copilot prompt
Read `.github/copilot-instructions.md`, `docs/roadmap.md`, `docs/architecture.md`, and this task. Inspect the repository, then guide me through this task one small step at a time. Explain what I should write and why; do not modify implementation files unless I explicitly ask. Wait for me to complete each step.

## Suggested commit
`ci: add repository security validation`
