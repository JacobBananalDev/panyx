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

Run `make security` for `go mod verify` and Gosec, `make vuln` for
govulncheck, and `make secrets` for staged-change secret detection. The pinned
Go tools are Gosec v2.30.0, Gitleaks v8.30.1, and govulncheck v1.11.0; they are
declared in `go.mod` as tools, separate from Panyx's runtime dependencies.
`make ci` runs the complete local validation set, including a working-tree
secret scan.

GNU Make is optional for native Go commands. Contributors who enable local Git
hooks need Make because the hooks run the repository's Make targets.

After the version-controlled hooks are available, install them in this clone
with:

```sh
git config --local core.hooksPath .hooks
```

Hooks provide local feedback only. They are not an enforcement boundary and
may be bypassed; CI must independently run required build, test, source,
dependency, and secret checks. CI workflows should use least-privilege
permissions and must not expose secrets or privileged credentials to
untrusted pull request code.

## Tool responsibilities

- **Gosec** v2.30.0 checks Go source for common security issues.
- **govulncheck** v1.11.0 identifies known vulnerabilities reachable through Go
  dependencies and application code.
- **Gitleaks** v8.30.1 detects staged secrets locally and scans the working tree
  in CI. Use synthetic values when testing detection.
- **CodeQL** v4.39.5 provides additional static analysis on trusted pushes to
  `main` and on a schedule.
- **Dependabot** proposes updates for Go modules and GitHub Actions dependencies.

The CI workflow runs read-only validation for pull requests and the default
branch, with build, vet, and test coverage on Linux, macOS, and Windows; race
tests run on Linux. CodeQL analysis runs on trusted pushes to `main` and on a
schedule, not on pull requests with a write-capable security-events token.
GitHub Actions references are pinned to full commit SHAs; Dependabot checks Go
modules and workflow actions weekly. Repository maintainers should require the
CI checks before merging.

Review findings before suppressing them. Keep any accepted exception narrow,
local to the finding, and accompanied by its rationale.

## Vulnerability reporting

Report vulnerabilities privately and follow the responsible disclosure
guidance in [SECURITY.md](../SECURITY.md). Do not include real crash logs,
credentials, or personal data in a report; provide a synthetic reproduction
where possible.
