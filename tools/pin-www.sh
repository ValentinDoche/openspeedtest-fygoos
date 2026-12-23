#!/bin/bash
# Pin the OpenSpeedTest web files of a release in www.sha256, for build.sh.
# OpenSpeedTest publishes no release assets or checksums: the files come from
# the Docker-Image repository at the release tag. Each file is checked against
# the git blob hash GitHub lists for the tagged tree before its SHA-256 is
# recorded.
#   tools/pin-www.sh 2.0.9
set -eo pipefail
cd "$(dirname "$0")/.."
VERSION="${1:?usage: tools/pin-www.sh <version>}"
REPO=openspeedtest/Docker-Image
API="https://api.github.com/repos/$REPO"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
# Windows has a python3 that only opens the Microsoft Store: run it to know.
PYTHON=python3
"$PYTHON" -I -c '' 2> /dev/null || PYTHON=python

# Python on Windows ends its lines with CRLF.
COMMIT="$(curl -fsSL "$API/commits/v$VERSION" | "$PYTHON" -I -c 'import json,sys; print(json.load(sys.stdin)["sha"])' | tr -d '\r')"
curl -fsSL "$API/git/trees/$COMMIT?recursive=1" | "$PYTHON" -I -c '
import json, sys
skip = {".gitignore", "README.md", "downloading", "upload", "hosted.html"}
for e in json.load(sys.stdin)["tree"]:
    p = e["path"]
    if e["type"] == "blob" and p.startswith("files/www/") and p[10:] not in skip:
        print(e["sha"], p[10:])
' | tr -d '\r' > "$TMP/list"

{
  echo "# OpenSpeedTest web files: github.com/$REPO, files/www"
  echo "# version $VERSION"
  echo "# commit $COMMIT"
  echo "# Regenerate for a new version with tools/pin-www.sh <version>."
  while read -r blob path; do
    f="$TMP/www/$path"
    mkdir -p "$(dirname "$f")"
    curl -fsSL "https://raw.githubusercontent.com/$REPO/$COMMIT/files/www/$path" -o "$f"
    [ "$(git hash-object --no-filters "$f")" = "$blob" ] \
      || { echo "$path does not match the tagged tree" >&2; exit 1; }
    (cd "$TMP/www" && sha256sum "$path" | sed 's/ \*/  /')
  done < "$TMP/list"
} > "$TMP/www.sha256"
mv "$TMP/www.sha256" www.sha256
echo "Pinned OpenSpeedTest $VERSION ($COMMIT) in www.sha256"
