#!/usr/bin/env bash
# Build only the standalone fictional inventory. No tags or uploads.
set -euo pipefail
cd "$(dirname "$0")"
export CGO_ENABLED=1 GOWORK=off
if [[ $# -gt 1 || ( $# -eq 1 && $1 != check ) ]]; then
    echo "Usage: bash release.sh [check]" >&2
    exit 2
fi
go version
go mod download
go mod verify
go vet -mod=readonly ./...
go test -mod=readonly -race -count=1 -v ./...
python3 -B -m unittest -v test_snapshot
if [[ ${1:-} == check ]]; then
    exit 0
fi

version=$(sed -n 's/^const version = "\(.*\)"$/\1/p' cmd/dashboard/main.go)
[[ $version =~ ^v[0-9]+\.[0-9]+\.[0-9]+-rc\.[0-9]+$ ]] || exit 1
name="castline-inventory-$version-$(go env GOOS)-$(go env GOARCH)"
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
mkdir "$stage/$name"
go build -mod=readonly -trimpath -buildvcs=false -o "$stage/$name/dashboard" ./cmd/dashboard
cp README.md ROADMAP.md snapshot.py "$stage/$name/"
timeout 120s python3 -B browser_check.py "$stage/$name/dashboard"
tar -C "$stage" -czf "$stage/$name.tar.gz" "$name"
(cd "$stage" && sha256sum "$name.tar.gz" > "$name.tar.gz.sha256")
mkdir -p dist
cp "$stage/$name.tar.gz" "$stage/$name.tar.gz.sha256" dist/
(cd dist && sha256sum -c "$name.tar.gz.sha256")
echo "Verified archive: dist/$name.tar.gz"
