#!/bin/bash
# Build openspeedtest.fpk:
#   1. download the OpenSpeedTest web files matching package/manifest's version
#      (pinned commit and SHA-256 sums in www.sha256),
#   2. compile the server for arm64 and amd64,
#   3. pack with fnpack, then fix file modes (fnpack on Windows packs scripts
#      as 0666).
#   FNPACK=/path/to/fnpack ./build.sh
set -e
cd "$(dirname "$0")"
FNPACK="${FNPACK:-fnpack}"
PIN="$PWD/www.sha256"

VERSION="$(sed -n 's/^version=//p' package/manifest | cut -d- -f1)"
[ "$(sed -n 's/^# version //p' "$PIN")" = "$VERSION" ] \
  || { echo "www.sha256 is not for OpenSpeedTest $VERSION: run tools/pin-www.sh $VERSION" >&2; exit 1; }
COMMIT="$(sed -n 's/^# commit //p' "$PIN")"
URL="https://raw.githubusercontent.com/openspeedtest/Docker-Image/$COMMIT/files/www"
CACHE=".cache/$VERSION/www"

grep -v '^#' "$PIN" | while read -r _ path; do
  [ -f "$CACHE/$path" ] && continue
  mkdir -p "$(dirname "$CACHE/$path")"
  curl -fsSL "$URL/$path" -o "$CACHE/$path.part"
  mv "$CACHE/$path.part" "$CACHE/$path"
done
(cd "$CACHE" && grep -v '^#' "$PIN" | sha256sum -c --quiet -)

rm -rf package/app/www package/app/licenses
mkdir -p package/app/licenses package/app/bin
cp -r "$CACHE" package/app/www
mv package/app/www/License.md package/app/licenses/OpenSpeedTest-License.md

for arch in arm64 amd64; do
  (cd src && CGO_ENABLED=0 GOOS=linux GOARCH=$arch \
    go build -trimpath -ldflags="-s -w" -o "../package/app/bin/openspeedtest-server-$arch" .)
done

(cd package && "$FNPACK" build --nosign)
mkdir -p dist
mv package/*.fpk dist/openspeedtest.fpk
python -I tools/fixperms.py dist/openspeedtest.fpk
echo "Built dist/openspeedtest.fpk (OpenSpeedTest $VERSION)"
