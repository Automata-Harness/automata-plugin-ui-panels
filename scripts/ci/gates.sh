#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"
sh scripts/gates/shell_lint.sh
bash scripts/gates/format.sh
command -v go >/dev/null || {
    echo "gates: go missing" >&2
    exit 2
}
unformatted="$(gofmt -l . | grep -v '^$' || true)"
[ -z "$unformatted" ] || {
    echo "gates: gofmt needed: $unformatted" >&2
    exit 1
}
go vet ./...
go test ./...
build_dir="$(mktemp -d)"
trap 'rm -rf "$build_dir"' EXIT
for pkg in $(go list -f '{{if eq .Name "main"}}{{.ImportPath}}{{end}}' ./...); do
    go build -o "$build_dir/$(basename "$pkg")" "$pkg"
done
