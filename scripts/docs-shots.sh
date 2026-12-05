#!/usr/bin/env bash
# Capturas del instalador (TUI) para la documentación, en docs/capturas.
# Las de cactushell salen de shell/preview/render.sh (make preview).
# Necesita Go, Node y Playwright con Chromium.
set -euo pipefail
repo=$(cd "$(dirname "$0")/.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
CACTUS_SHOTS="$work" go test -C "$repo" ./internal/tui -run TestScreenshots -count=1 >/dev/null
node "$repo/scripts/docs-shots.js" "$work" "$repo/docs/capturas"
