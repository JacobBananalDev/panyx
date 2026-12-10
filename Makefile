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

# Format the Panyx project
.PHONY: fmt
fmt:
	$(GO) fmt ./...

# Clean the Panyx project
.PHONY: clean
clean:
	rm -f -- "$(BINARY)"