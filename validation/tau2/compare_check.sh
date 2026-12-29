#!/bin/sh
# Check `agentab compare` on the public tau2-bench results.
# Usage: sh validation/tau2/compare_check.sh
# It downloads the data files that are not in the data folder, builds agentab, runs
# compare_check.py, and compares its output with the recorded output in this folder.
# compare_check.py starts the agentab command about 40,000 times.
# It needs go, python3, and curl, and no other package. It takes about 2 minutes.
set -eu
here="$(cd "$(dirname "$0")" && pwd)"
root="$(cd "$here/../.." && pwd)"
data="$here/data"
out="$here/out"
mkdir -p "$data" "$out"
sh "$here/fetch.sh" "$data"
(cd "$root" && go build -trimpath -o "$out/agentab" ./cmd/agentab)
# compare_check.py gives exit code 1 when a number is outside its limit. This script compares
# the outputs first. Then it fails if the exit code was not 0, so that a recorded output with a
# number outside its limit cannot pass.
code=0
python3 -I "$here/compare_check.py" "$data" "$out/agentab" "$out/compare" > "$out/compare_check_output.txt" || code=$?
status=0
if diff -q "$here/compare_check_output.txt" "$out/compare_check_output.txt" > /dev/null; then
  echo "same as the recorded output: compare_check_output.txt"
else
  echo "DIFFERENT from the recorded output: compare_check_output.txt (compare $here/compare_check_output.txt with $out/compare_check_output.txt)"
  status=1
fi
if [ "$code" -ne 0 ]; then
  echo "FAILED, with exit code $code: compare_check.py"
  status=1
fi
exit $status
