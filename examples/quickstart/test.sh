#!/bin/sh
# The test of the example: eval.py makes the result files that are in results/, and
# agentab reads them and gives the recorded report.
# Usage: sh examples/quickstart/test.sh [BINARY]
# The default binary is bin/agentab, which "make build" makes. "make check" runs this test.
# It needs python3 (standard library only).
set -u
here="$(cd "$(dirname "$0")" && pwd)"
root="$(cd "$here/../.." && pwd)"
binary="${1:-$root/bin/agentab}"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
failed=0

# 1. The script makes the same files as the files of the repository.
if ! command -v python3 > /dev/null; then
  echo "FAIL: python3 is not installed, and this test runs eval.py with it"
  exit 1
fi
if ! python3 -I -B "$here/eval.py" "$work/results" > "$work/eval.txt" 2>&1; then
  echo "FAIL: eval.py stopped with an error:"
  cat "$work/eval.txt"
  failed=1
elif ! diff -r "$here/results" "$work/results" > "$work/diff.txt" 2>&1; then
  echo "FAIL: eval.py does not make the files of results/:"
  head -20 "$work/diff.txt"
  failed=1
fi

# 2. The command of the README on the files of the repository gives the recorded report.
# The command runs in the folder of the repository, with the paths that the README shows.
cd "$root" || exit 1
"$binary" compare --baseline examples/quickstart/results/baseline/*.jsonl \
                  --candidate examples/quickstart/results/candidate/*.jsonl > "$work/got.txt" 2> "$work/stderr.txt"
code=$?
if [ "$code" -ne 0 ]; then
  echo "FAIL: agentab compare: exit code $code, want 0 (the verdict of the example is better)"
  cat "$work/stderr.txt"
  failed=1
fi
if ! diff "$here/want.txt" "$work/got.txt" > "$work/diff.txt" 2>&1; then
  echo "FAIL: the report is not the recorded report want.txt:"
  cat "$work/diff.txt"
  failed=1
fi

# 3. The noise report reads the runs of the baseline.
if ! "$binary" noise examples/quickstart/results/baseline/*.jsonl > "$work/noise.txt" 2>&1; then
  echo "FAIL: agentab noise on the files of the baseline:"
  cat "$work/noise.txt"
  failed=1
fi

if [ "$failed" -ne 0 ]; then
  exit 1
fi
echo "examples/quickstart/test.sh: all cases pass."
