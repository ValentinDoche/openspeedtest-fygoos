#!/bin/bash
# Build openspeedtest.fpk: compile the server for arm64 and amd64, pack with
# fnpack, then fix file modes (fnpack on Windows packs scripts as 0666).
#   FNPACK=/path/to/fnpack ./build.sh
set -e
cd "$(dirname "$0")"
FNPACK="${FNPACK:-fnpack}"

mkdir -p package/app/bin
for arch in arm64 amd64; do
  (cd src && CGO_ENABLED=0 GOOS=linux GOARCH=$arch \
    go build -trimpath -ldflags="-s -w" -o "../package/app/bin/openspeedtest-server-$arch" .)
done

(cd package && "$FNPACK" build --nosign)
mkdir -p dist
mv package/*.fpk dist/openspeedtest.fpk
python -I tools/fixperms.py dist/openspeedtest.fpk
echo "Built dist/openspeedtest.fpk"
