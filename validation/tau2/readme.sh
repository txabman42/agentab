#!/bin/sh
# The outputs of agentab that the README and docs/guide.md show, on the public tau2-bench results.
# Usage: sh validation/tau2/readme.sh
# It downloads the data files that are not in the data folder, builds agentab, converts
# three result indexes to plain files (to_plain.py), runs the three commands of these pages,
# and compares the output with the recorded output in this folder (readme_output.txt).
# The test of the README (readme_test.go, in make check) compares the pages with that file.
# It needs go, python3, and curl, and no other package. It takes some seconds.
set -eu
here="$(cd "$(dirname "$0")" && pwd)"
root="$(cd "$here/../.." && pwd)"
data="$here/data"
out="$here/out/readme"
mkdir -p "$data" "$out"
sh "$here/fetch.sh" "$data"
(cd "$root" && go build -trimpath -o "$out/agentab" ./cmd/agentab)
older="claude-opus-4-7_sierra_2026-05-05"
base="claude-opus-4-8_sierra_2026-08-04"
cand="claude-opus-5_sierra_2026-08-04"
for version in "$older" "$base" "$cand"; do
  python3 -I "$here/to_plain.py" "$data/$version.json.gz" "$out/$version" > /dev/null
done

# show NAME ARGUMENTS... writes one part of the output: the name, the command, the output of
# agentab, and the exit code. The files have names relative to the output folder.
show() {
  name="$1"; shift
  echo "== $name"
  echo "\$ agentab $*"
  code=0
  ./agentab "$@" || code=$?
  echo "exit code $code"
}

cd "$out"
{
  show "compare" compare --baseline "$base"/run0.jsonl "$base"/run1.jsonl "$base"/run2.jsonl "$base"/run3.jsonl \
    --candidate "$cand"/run0.jsonl "$cand"/run1.jsonl "$cand"/run2.jsonl "$cand"/run3.jsonl
  show "compare with a margin" compare --baseline "$older"/run0.jsonl "$older"/run1.jsonl "$older"/run2.jsonl "$older"/run3.jsonl \
    --candidate "$base"/run0.jsonl "$base"/run1.jsonl "$base"/run2.jsonl "$base"/run3.jsonl --margin 3
  show "noise" noise "$base"/run0.jsonl "$base"/run1.jsonl "$base"/run2.jsonl "$base"/run3.jsonl
} > "$out/readme_output.txt" 2>&1
if diff -q "$here/readme_output.txt" "$out/readme_output.txt" > /dev/null 2>&1; then
  echo "same as the recorded output: readme_output.txt"
else
  echo "DIFFERENT from the recorded output: readme_output.txt (compare $here/readme_output.txt with $out/readme_output.txt)"
  exit 1
fi
