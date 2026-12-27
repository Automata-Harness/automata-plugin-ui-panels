#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"
TAG="${1:?usage: release.sh <tag>}"
command -v go >/dev/null || {
    echo "release: go missing" >&2
    exit 2
}
rm -rf dist
mkdir -p dist
go build -trimpath -o "dist/$(basename "$ROOT")" .
git archive --format=tar.gz --prefix="${PWD##*/}-$TAG/" -o "dist/source-$TAG.tar.gz" HEAD
(cd dist && sha256sum ./* >SHA256SUMS)
echo "release: built artifacts for $TAG"
