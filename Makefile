GO ?= go
BIN_DIR ?= dist
BINARY := $(BIN_DIR)/panyx

# Run the Panyx
.PHONY: run
run:
	$(GO) run ./cmd/panyx

# Build the Panyx binary
.PHONY: build
build:
	mkdir -p $(BIN_DIR)
	$(GO) build -o $(BINARY) ./cmd/panyx

# Run tests for the Panyx project
.PHONY: test
test:
	$(GO) test ./...

# Lint the Panyx project
.PHONY: lint
lint:
	$(GO) vet ./...

# Check Go formatting without modifying source files.
.PHONY: fmt-check
fmt-check:
	@if ! unformatted_files="$$(find . -type f -name '*.go' ! -path './.git/*' -exec gofmt -l {} +)"; then \
		printf 'Unable to check Go formatting; ensure gofmt is installed.\n' >&2; \
		exit 1; \
	fi; \
	if [ -n "$$unformatted_files" ]; then \
		printf 'Go formatting check failed for:\n%s\n' "$$unformatted_files" >&2; \
		printf 'Run gofmt -w <file> and stage the result.\n' >&2; \
		exit 1; \
	fi; \
	printf 'Go formatting check passed.\n'

# Reject unresolved conflict markers in staged additions.
.PHONY: conflict-check
conflict-check:
	@conflict_files="$$(git diff --cached --unified=0 --no-ext-diff -- | awk 'index($$0, "+++ b/") == 1 { file = substr($$0, 7) } substr($$0, 1, 1) == "+" && (substr($$0, 2, 7) == "<<<<<<<" || substr($$0, 2, 7) == "=======" || substr($$0, 2, 7) == ">>>>>>>" || substr($$0, 2, 7) == "|||||||") && !seen[file]++ { print file }')"; \
	if [ -n "$$conflict_files" ]; then \
		printf 'Merge-conflict markers found in staged file(s):\n%s\nResolve these markers and stage the fix.\n' "$$conflict_files" >&2; \
		exit 1; \
	fi

# Scan staged changes for secrets, redacting detected values from output.
.PHONY: secrets
secrets:
	$(GO) tool gitleaks git --staged --redact --verbose .

# Scan the working tree for secrets in CI.
.PHONY: secrets-ci
secrets-ci:
	$(GO) tool gitleaks dir --redact --verbose .

# Download modules for the project and pinned development tools.
.PHONY: setup tools
setup: tools hooks

# Configure this checkout to use the version-controlled hooks.
.PHONY: hooks
hooks:
	git config --local core.hooksPath .hooks
	$(MAKE) hooks-check

# Check hook files, syntax, executable bits, and local Git configuration.
.PHONY: hooks-check
hooks-check:
	@if ! hooks_path="$$(git config --local --get core.hooksPath)"; then \
		printf 'Git hooks are not configured; run make hooks.\n' >&2; \
		exit 1; \
	fi; \
	if [ "$$hooks_path" != '.hooks' ]; then \
		printf 'Git core.hooksPath is %s, expected .hooks; run make hooks.\n' "$$hooks_path" >&2; \
		exit 1; \
	fi; \
	for hook in pre-commit commit-msg post-commit pre-push; do \
		if [ ! -x ".hooks/$$hook" ]; then \
			printf 'Missing executable hook: .hooks/%s\n' "$$hook" >&2; \
			exit 1; \
		fi; \
		if ! sh -n ".hooks/$$hook"; then \
			printf 'Invalid shell syntax in .hooks/%s\n' "$$hook" >&2; \
			exit 1; \
		fi; \
	done; \
	printf 'Git hooks are installed and valid.\n'

tools:
	$(GO) mod download

# Run source and dependency integrity checks.
.PHONY: security
security:
	$(GO) mod verify
	$(GO) tool gosec ./...

# Scan Go dependencies and reachable symbols for known vulnerabilities.
.PHONY: vuln
vuln:
	$(GO) tool govulncheck ./...

# Run the core local checks without mutating source files.
.PHONY: check
check: fmt-check lint test
	$(GO) build ./...

# Run the complete CI validation set.
.PHONY: ci
ci: check security vuln secrets-ci

# Format the Panyx project
.PHONY: fmt
fmt:
	$(GO) fmt ./...

# Clean the Panyx project
.PHONY: clean
clean:
	rm -f -- "$(BINARY)"