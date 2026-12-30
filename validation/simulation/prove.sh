#!/bin/sh
# Run all cells of the simulation tests, print the rates of each cell, and compare the
# summary lines of the tests with the recorded output in this folder.
# Usage: sh validation/simulation/prove.sh   (or: make prove)
# The tests use fixed seeds, so each run gives the same lines. A summary line starts with
# "summary:" in the output of a test. The numbers of the simulation in the README and its
# pages come from summary_output.txt, and the test of the README (readme_test.go) compares them.
# It needs go, and no other package. It takes about 5 minutes.
set -u
here="$(cd "$(dirname "$0")" && pwd)"
root="$(cd "$here/../.." && pwd)"
out="$here/out"
mkdir -p "$out"
code=0
(cd "$root" && AGENTAB_PROVE=1 go test -count=1 -v -timeout 30m ./internal/stats/ ./internal/compare/) > "$out/prove_output.txt" 2>&1 || code=$?
cat "$out/prove_output.txt"
sed -n 's/^    [a-z_]*_test\.go:[0-9]*: summary: //p' "$out/prove_output.txt" > "$out/summary_output.txt"
status=0
if [ "$code" -ne 0 ]; then
  echo "FAILED, with exit code $code: the simulation tests"
  status=1
fi
if diff -q "$here/summary_output.txt" "$out/summary_output.txt" > /dev/null 2>&1; then
  echo "same as the recorded output: summary_output.txt"
else
  echo "DIFFERENT from the recorded output: summary_output.txt (compare $here/summary_output.txt with $out/summary_output.txt)"
  status=1
fi
exit $status
