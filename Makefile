# Mascut developer tasks. `make check` is what CI (or you) should run.
.PHONY: build test fmt check golden-update install

build:
	go build -o bin/mascut ./cmd/mascut

install:
	go install ./cmd/mascut

test:
	go test ./...

# Format all Go code (gofmt) and, once the GUI exists, its frontend (Biome).
fmt:
	gofmt -w .
	@if [ -d gui/frontend/node_modules ]; then cd gui/frontend && npx biome format --write .; fi

# Fail if anything is unformatted, then vet and test.
check:
	@test -z "$$(gofmt -l . | tee /dev/stderr)" || (echo "run: make fmt" && exit 1)
	go vet ./...
	go test ./...
	@if [ -d gui/frontend/node_modules ]; then cd gui/frontend && npx biome check .; fi

# Rewrite compiler golden files after an intended output change.
golden-update:
	go test ./internal/compile/hyperframes -update
