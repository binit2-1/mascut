# Mascut developer tasks. `make check` is what CI (or you) should run.
.PHONY: build test fmt check golden-update install gui gui-dev renderer dist check-version

build:
	go build -o bin/mascut ./cmd/mascut

# The command for every folder, and the skill for Claude Code and Codex.
install: build
	install -Dm755 bin/mascut $(HOME)/.local/bin/mascut
	$(HOME)/.local/bin/mascut skill install --global

test:
	go test ./...

# Format all Go code (gofmt) and, once the GUI exists, its frontend (Biome).
fmt:
	gofmt -w .
	@if [ -d gui/frontend/node_modules ]; then cd gui/frontend && pnpm exec biome format --write .; fi

# Fail if anything is unformatted, then vet and test.
check:
	@test -z "$$(gofmt -l . | tee /dev/stderr)" || (echo "run: make fmt" && exit 1)
	go vet ./...
	go test ./...
	@if [ -d gui/frontend/node_modules ]; then cd gui/frontend && pnpm exec biome check .; fi

# Rewrite compiler golden files after an intended output change.
golden-update:
	go test ./internal/compile/hyperframes -update

# Rebuild the embedded renderer bundle (assets/renderer) after editing
# gui/frontend/src/renderer.
renderer:
	cd gui/frontend && pnpm run build:renderer

# Desktop GUI (Wails v2, needs gtk3-devel + webkit2gtk4.1-devel on Fedora).
gui:
	cd gui && wails build -tags webkit2_41 -clean

gui-dev:
	cd gui && wails dev -tags webkit2_41

# What people install: a Windows installer, a .deb, an .rpm and an Arch package in
# dist/ (needs podman; see scripts/dist/build.sh).
dist: check-version
	scripts/dist/build.sh

# A published version is never built again: see RELEASING.md.
check-version:
	@v=v$$(sed -n 's/.*"productVersion": "\(.*\)".*/\1/p' gui/wails.json); \
	if git rev-parse -q --verify "refs/tags/$$v" >/dev/null; then echo "$$v is published already. Raise productVersion in gui/wails.json."; exit 1; fi; \
	echo "building $$v"
