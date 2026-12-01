#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"

mkdir -p .build dist
export GOPATH="$PWD/.build/gopath"
export GOCACHE="$PWD/.build/gocache"
export GOTMPDIR="$PWD/.build"
export TMPDIR="$PWD/.build"
export CGO_ENABLED=1

go mod download
# Test UI rendering without requiring a physical desktop in CI.
if [[ -z "${DISPLAY:-}" ]] && command -v xvfb-run >/dev/null; then
  xvfb-run -a go test -timeout 10m ./...
else
  go test -timeout 10m ./...
fi
go test -timeout 2m fyne.io/fyne/v2/internal/painter -run TestFontCache -count=1
go build -ldflags '-s -w' -o dist/ServerInstaller .
cp README.md assets/example.sh dist/
mkdir -p dist/assets
cp assets/example.sh dist/assets/
cp docs/THEME_FRAMEWORK.md dist/
mkdir -p dist/docs/illustrations
cp docs/THEME_FRAMEWORK.md dist/docs/
cp docs/illustrations/* dist/docs/illustrations/
mkdir -p dist/licenses
cp assets/material-symbols/LICENSE dist/licenses/Material-Symbols-LICENSE.txt
cp third_party/fyne/LICENSE dist/licenses/Fyne-LICENSE.txt
mkdir -p dist/licenses/fyne-fonts
cp third_party/fyne/theme/font/LICENSE*.txt dist/licenses/fyne-fonts/
mkdir -p dist/fonts
cp assets/fonts/README.txt dist/fonts/
for font in assets/fonts/*.ttc assets/fonts/*.ttf; do
  [[ ! -f "$font" ]] || cp "$font" dist/fonts/
done
(cd dist && sha256sum ServerInstaller > SHA256SUMS.txt)
echo "Built dist/ServerInstaller"
