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
# compare_check.py gives exit code 1 when a number is outside its limit. The recorded output
# shows the numbers, so this script compares the outputs and does not stop here.
python3 -I "$here/compare_check.py" "$data" "$out/agentab" "$out/compare" > "$out/compare_check_output.txt" || true
if diff -q "$here/compare_check_output.txt" "$out/compare_check_output.txt" > /dev/null; then
  echo "same as the recorded output: compare_check_output.txt"
else
  echo "DIFFERENT from the recorded output: compare_check_output.txt (compare $here/compare_check_output.txt with $out/compare_check_output.txt)"
  exit 1
fi
