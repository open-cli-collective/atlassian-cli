.PHONY: build test lint tidy check all build-cfl build-jtk test-shared lint-shared install-hooks

# Standard keyring opt-out tags (cli-common working-with-secrets.md §1.10):
# exclude the 1Password and passage backends credstore never exposes.
export GOFLAGS := -tags=keyring_no1password,keyring_nopassage

# CI gate: everything that must pass before merge
check: tidy lint test build

all: check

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

# Build all binaries into bin/
build:
	go build -v -o bin/cfl ./tools/cfl/cmd/cfl
	$(call sign-local,bin/cfl,cfl)
	go build -v -o bin/jtk ./tools/jtk/cmd/jtk
	$(call sign-local,bin/jtk,jtk)

# Run tests with race detector
test:
	go test -race ./shared/...
	go test -race ./tools/cfl/...
	go test -race ./tools/jtk/...

# Lint with golangci-lint (config in each module's .golangci.yml)
lint:
	cd shared && golangci-lint run
	cd tools/cfl && golangci-lint run
	cd tools/jtk && golangci-lint run

# Tidy and verify modules are clean
tidy:
	cd shared && go mod tidy
	cd tools/cfl && go mod tidy
	cd tools/jtk && go mod tidy
	git diff --exit-code shared/go.mod shared/go.sum tools/cfl/go.mod tools/cfl/go.sum tools/jtk/go.mod tools/jtk/go.sum

# Build individual tools to bin/
build-cfl:
	go build -v -o bin/cfl ./tools/cfl/cmd/cfl
	$(call sign-local,bin/cfl,cfl)

build-jtk:
	go build -v -o bin/jtk ./tools/jtk/cmd/jtk
	$(call sign-local,bin/jtk,jtk)

test-shared:
	go test -v -race -coverprofile=coverage-shared.out ./shared/...

lint-shared:
	cd shared && golangci-lint run

install-hooks:
	cp hooks/pre-commit .git/hooks/pre-commit
	chmod +x .git/hooks/pre-commit
	@echo "Pre-commit hook installed."
