#!/usr/bin/env bash
# Build the desktop app quickly: type check, app and renderer bundles run at
# the same time, then Go links them. `make gui` does the full clean build.
set -euo pipefail
cd "$(dirname "$0")/../gui"
wails generate module -tags webkit2_41 # the frontend types come from Go
cd frontend
pids=()
pnpm exec tsc & pids+=($!)
pnpm exec vite build --logLevel error & pids+=($!)
pnpm exec vite build --logLevel error --config vite.renderer.config.ts & pids+=($!)
for p in "${pids[@]}"; do wait "$p"; done
cd .. && wails build -tags webkit2_41 -s -nosyncgomod -v 0
