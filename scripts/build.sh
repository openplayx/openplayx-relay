#!/usr/bin/env bash
# Build static release binaries (no cgo) with the pinned sing-box and frp
# modules from the root go.mod. Usage: scripts/build.sh [os/arch ...]
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"
name="$(basename "$(go list -m)")"
version="${VERSION:-$(git describe --tags --always --dirty 2>/dev/null || echo dev)}"
targets=("$@")
[ ${#targets[@]} -gt 0 ] || targets=(linux/amd64 linux/arm64)
mkdir -p "$root/dist"
# http2legacy: sing-box 1.12 needs the original x/net HTTP/2 transport on Go 1.27+.
for target in "${targets[@]}"; do
  os="${target%/*}" arch="${target#*/}"
  output="$root/dist/${name}-${os}-${arch}"
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -tags http2legacy -trimpath \
    -ldflags "-s -w -X main.version=${version}" -o "$output" ./cmd/openplayx-relay
  echo "dist/${name}-${os}-${arch}"
done
(cd "$root/dist" && shasum -a 256 "${name}"-* > SHA256SUMS)
