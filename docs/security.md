# Security

## Data handling

Panyx analyzes crash logs locally. The application, tests, Git hooks, and CI
must not upload or transmit log contents. Logs may contain secrets or personal
data, so use synthetic, sanitized fixtures for tests and security checks.
Security tools may contact vulnerability or advisory services, but must never
send crash-log contents.

## Local validation

Use the native Go commands without Make:

```sh
go build ./...
go vet ./...
go test ./...
go mod verify
```

Run `make security` for the pinned Gosec source analysis. Gosec is declared as a
Go tool in `go.mod`, separate from Panyx's runtime dependencies. Security tools
and their versions should be pinned in the repository so local and automated
checks use reproducible versions.

After the version-controlled hooks are available, install them in this clone
with:

```sh
git config --local core.hooksPath hooks
```

Hooks provide local feedback only. They are not an enforcement boundary and
may be bypassed; CI must independently run required build, test, source,
dependency, and secret checks. CI workflows should use least-privilege
permissions and must not expose secrets or privileged credentials to
untrusted pull request code.

## Tool responsibilities

- **Gosec** checks Go source for common security issues.
- **govulncheck** identifies known vulnerabilities reachable through Go
  dependencies and application code.
- **Gitleaks** detects secrets in staged changes and repository history. Use
  synthetic values when testing detection.
- **CodeQL** provides additional static analysis in GitHub Actions.
- **Dependabot** proposes updates for Go modules and GitHub Actions dependencies.

Review findings before suppressing them. Keep any accepted exception narrow,
local to the finding, and accompanied by its rationale.

## Vulnerability reporting

Report vulnerabilities privately and follow the responsible disclosure
guidance in [SECURITY.md](../SECURITY.md). Do not include real crash logs,
credentials, or personal data in a report; provide a synthetic reproduction
where possible.
