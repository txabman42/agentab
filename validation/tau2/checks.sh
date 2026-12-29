#!/bin/sh
# All versions and all pairs of the public tau2-bench results (domain banking_knowledge)
# through the checks of validation/checks/.
# Usage: sh validation/tau2/checks.sh
# It downloads the data files that are not in the data folder, converts them, runs the
# checks, and compares each output with the recorded output in this folder.
# It needs go, python3, and curl, and no other package. It takes about 10 minutes:
# invariant.py starts the agentab command 410,000 times.
set -eu
here="$(cd "$(dirname "$0")" && pwd)"
data="$here/data"
out="$here/out/checks"
mkdir -p "$data" "$out"
sh "$here/fetch.sh" "$data"
python3 -I "$here/prepare.py" "$data" "$out" > "$out/prepare_output.txt"
status=0
if diff -q "$here/prepare_output.txt" "$out/prepare_output.txt" > /dev/null; then
  echo "same as the recorded output: prepare_output.txt"
else
  echo "DIFFERENT from the recorded output: prepare_output.txt (compare $here/prepare_output.txt with $out/prepare_output.txt)"
  status=1
fi
sh "$here/../checks/run.sh" tau2-bench "$out/plain" "$out/groups.txt" "$out" "$here" || status=1
exit $status
