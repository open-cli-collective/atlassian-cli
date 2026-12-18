.PHONY: build test test-cover test-short lint tidy check clean install deps

BINARY := cfl
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
DATE := $(shell date -u '+%Y-%m-%dT%H:%M:%SZ')
LDFLAGS := -ldflags "-s -w \
	-X github.com/open-cli-collective/atlassian-go/version.Version=$(VERSION) \
	-X github.com/open-cli-collective/atlassian-go/version.Commit=$(COMMIT) \
	-X github.com/open-cli-collective/atlassian-go/version.BuildDate=$(DATE)"

# Build the binary
# sign-local(path,binary): on macOS outside CI, sign a local build with the
# developer's Apple Development certificate under the release identifier, so
# Keychain access by the binary itself keeps its grant across rebuilds.
# Skipped silently in CI, off macOS, or with LOCAL_CODESIGN=0; warns and keeps
# the build with no certificate or when codesign fails; fails on a missing
# binary. LOCAL_CODESIGN_IDENTITY picks a certificate by name or SHA-1.
# See cli-common docs/distribution.md.
define sign-local
@[ -f "$(1)" ] || { echo "error: $(1) not found; fix the path passed to sign-local" >&2; exit 1; }; \
if [ "$$(uname -s)" = Darwin ] && [ -z "$${CI:-}" ] && [ "$${LOCAL_CODESIGN:-1}" != 0 ]; then \
	id="$${LOCAL_CODESIGN_IDENTITY:-$$(security find-identity -v -p codesigning 2>/dev/null | awk '/"Apple Development: /{print $$2; exit}')}"; \
	if [ -z "$$id" ]; then echo "note: $(2) left ad-hoc signed (no Apple Development certificate)" >&2; \
	elif out=$$(codesign --force --timestamp=none --sign "$$id" --identifier "org.open-cli-collective.$(2)" "$(1)" 2>&1); then echo "signed $(2) as org.open-cli-collective.$(2)"; \
	else printf 'warning: could not sign %s, so macOS will ask for Keychain access again:\n%s\n' "$(2)" "$$out" >&2; fi; \
fi
endef

build:
	go build $(LDFLAGS) -o bin/$(BINARY) ./cmd/cfl
	$(call sign-local,bin/$(BINARY),$(BINARY))

# Run all tests with race detection
test:
	go test -v -race ./...

# Run tests with coverage report
test-cover:
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

# Run short tests only (skip slow/integration tests)
test-short:
	go test -v -short ./...

# Run linter
lint:
	golangci-lint run

# Clean build artifacts
clean:
	rm -rf bin/ dist/ coverage.out coverage.html

# Install binary to GOPATH/bin
install: build
	cp bin/$(BINARY) $(shell go env GOPATH)/bin/

# Tidy and verify modules are clean
tidy:
	go mod tidy
	git diff --exit-code go.mod go.sum

# CI gate: everything that must pass before merge
check: tidy lint test build

# Download dependencies
deps:
	go mod download
	go mod tidy

# Run the CLI (for development)
run:
	go run ./cmd/cfl $(ARGS)

# Format code
fmt:
	go fmt ./...
	goimports -w .

# Verify module
verify:
	go mod verify
