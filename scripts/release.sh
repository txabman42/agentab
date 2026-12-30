#!/bin/sh
# Make the archives of one release of agentab.
#
# Usage: sh scripts/release.sh VERSION [FOLDER]
#
#   VERSION  The version with the letter v, for example v0.1.0. It is the name of the tag.
#   FOLDER   The folder for the archives. The default is dist. It must be empty, or not exist.
#
# For each system, the script builds the binary with VERSION as its version text and
# makes one archive with the binary, the license, and the README. Then it writes
# checksums.txt with the SHA-256 of each archive.
#
# The script makes no tag and publishes nothing. It builds the files of the working
# tree, so run it in a clean copy of the tag. It needs go, tar, and sha256sum or shasum.
#
# Exit codes: 0 the archives are made, 1 a step failed, 2 the call is wrong.
set -eu
systems="linux/amd64 linux/arm64 darwin/amd64 darwin/arm64"

if [ "$#" -lt 1 ] || [ "$#" -gt 2 ]; then
  echo "usage: sh scripts/release.sh VERSION [FOLDER]" >&2
  exit 2
fi
version="$1"
out="${2:-dist}"
# The version goes into the options of the linker and into the names of the files, so
# only a plain version is accepted: v, three numbers, and an optional part after a hyphen.
if ! printf '%s\n' "$version" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.]+)?$' ||
  [ "$(printf '%s\n' "$version" | wc -l)" -ne 1 ]; then
  echo "release.sh: the version must be like v0.1.0 or v0.1.0-rc.1" >&2
  exit 2
fi
if [ -e "$out" ] && { [ ! -d "$out" ] || [ -n "$(ls -A "$out")" ]; }; then
  echo "release.sh: $out is not an empty folder. Give a folder that is empty or does not exist" >&2
  exit 2
fi

root="$(cd "$(dirname "$0")/.." && pwd)"
mkdir -p "$out"
out="$(cd "$out" && pwd)"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
cd "$root"

go version
for system in $systems; do
  os="${system%/*}"
  arch="${system#*/}"
  name="agentab_${version#v}_${os}_${arch}"
  mkdir "$work/$name"
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath \
    -ldflags "-s -w -X main.version=$version" -o "$work/$name/agentab" ./cmd/agentab
  cp LICENSE README.md "$work/$name/"
  tar -czf "$out/$name.tar.gz" -C "$work" "$name"
  echo "made $name.tar.gz"
done

if command -v sha256sum > /dev/null 2>&1; then sum="sha256sum"; else sum="shasum -a 256"; fi
(cd "$out" && $sum agentab_*.tar.gz > checksums.txt)
echo "made checksums.txt"
