#!/bin/sh
# The test of scripts/release.sh. It makes the archives of a test version in a
# temporary folder and checks them.
#
# Usage: sh scripts/release_test.sh
#
# It needs go, tar, and sha256sum or shasum. It takes about 30 seconds the first time,
# because the Go tool builds the standard library for each system.
set -u
# The order of sort must not depend on the language settings of the machine.
LC_ALL=C
export LC_ALL
here="$(cd "$(dirname "$0")" && pwd)"
root="$(cd "$here/.." && pwd)"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
version="v0.0.0-test"
systems="linux/amd64 linux/arm64 darwin/amd64 darwin/arm64"
failed=0

ok() { echo "ok:   $1"; }
fail() {
  echo "FAIL: $1"
  failed=1
}

# code NAME WANT COMMAND...: the command gives the exit code WANT.
code() {
  name="$1"
  want="$2"
  shift 2
  "$@" > "$tmp/stdout" 2> "$tmp/stderr"
  got=$?
  if [ "$got" -eq "$want" ]; then ok "$name: exit code $got"; else
    fail "$name: exit code $got, want $want"
    cat "$tmp/stdout" "$tmp/stderr"
  fi
}

cd "$root" || exit 1

# A wrong call makes no file.
code "no version" 2 sh scripts/release.sh
code "a version with no letter v" 2 sh scripts/release.sh 0.1.0 "$tmp/bad1"
code "a version that is not three numbers" 2 sh scripts/release.sh v1.0 "$tmp/bad2"
code "a version with an option of the linker in it" 2 sh scripts/release.sh "v1.0.0 -X main.version=v9.9.9" "$tmp/bad3"
code "three arguments" 2 sh scripts/release.sh "$version" "$tmp/bad4" more
for folder in bad1 bad2 bad3 bad4; do
  if [ -e "$tmp/$folder" ]; then fail "a wrong call made the folder $folder"; fi
done

# The release of the test version.
out="$tmp/dist"
code "the archives of $version" 0 sh scripts/release.sh "$version" "$out"

want_files="checksums.txt"
for system in $systems; do
  want_files="$want_files agentab_${version#v}_${system%/*}_${system#*/}.tar.gz"
done
got_files="$(cd "$out" 2> /dev/null && find . -type f | sed 's|^\./||' | sort | tr '\n' ' ' | sed 's/ $//')"
want_sorted="$(echo "$want_files" | tr ' ' '\n' | sort | tr '\n' ' ' | sed 's/ $//')"
if [ "$got_files" = "$want_sorted" ]; then ok "the folder has one archive for each system, and the checksums"; else
  fail "the folder has: $got_files. Want: $want_sorted"
fi

if command -v sha256sum > /dev/null 2>&1; then sum="sha256sum"; else sum="shasum -a 256"; fi
if (cd "$out" && $sum -c checksums.txt > "$tmp/sums" 2>&1) && [ "$(grep -c ': OK$' "$tmp/sums")" -eq 4 ]; then
  ok "checksums.txt has the SHA-256 of each of the 4 archives"
else
  fail "checksums.txt does not agree with the archives"
  cat "$tmp/sums"
fi

this_system="$(go env GOOS)/$(go env GOARCH)"
ran=0
for system in $systems; do
  name="agentab_${version#v}_${system%/*}_${system#*/}"
  mkdir -p "$tmp/unpack"
  if ! tar -xzf "$out/$name.tar.gz" -C "$tmp/unpack" 2> "$tmp/stderr"; then
    fail "$name: tar cannot read the archive"
    continue
  fi
  got="$(cd "$tmp/unpack" && find . -type f | sort | tr '\n' ' ' | sed 's/ $//')"
  want="./$name/LICENSE ./$name/README.md ./$name/agentab"
  if [ "$got" = "$want" ]; then ok "$name: the binary, the license, and the README"; else
    fail "$name: the archive has: $got. Want: $want"
  fi
  built="$(go version -m "$tmp/unpack/$name/agentab" 2> /dev/null)"
  if echo "$built" | grep -q "GOOS=${system%/*}\$" && echo "$built" | grep -q "GOARCH=${system#*/}\$" &&
    echo "$built" | grep -q 'CGO_ENABLED=0$' && echo "$built" | grep -q -- '-trimpath=true$'; then
    ok "$name: the binary is for ${system%/*} and ${system#*/}, with no C code and no local paths"
  else
    fail "$name: the build settings are wrong"
    echo "$built"
  fi
  if [ "$system" = "$this_system" ]; then
    ran=1
    text="$("$tmp/unpack/$name/agentab" --version 2>&1)"
    if [ "$text" = "agentab $version" ]; then ok "$name: --version prints \"$text\""; else
      fail "$name: --version prints \"$text\", want \"agentab $version\""
    fi
  fi
  rm -rf "$tmp/unpack"
done
if [ "$ran" -eq 0 ]; then echo "note: no archive is for this system ($this_system), so no binary ran"; fi

# A second release into the same folder changes nothing.
before="$(cd "$out" 2> /dev/null && cat checksums.txt)"
code "a folder that is not empty" 2 sh scripts/release.sh "$version" "$out"
if [ -n "$before" ] && [ "$before" = "$(cd "$out" 2> /dev/null && cat checksums.txt)" ]; then ok "the folder did not change"; else
  fail "the second call changed the folder"
fi

if [ "$failed" -ne 0 ]; then
  echo "scripts/release_test.sh: a case FAILED."
  exit 1
fi
echo "scripts/release_test.sh: all cases pass."
