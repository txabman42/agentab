#!/bin/sh
# All versions and all pairs of the public Terminal-Bench 2.0 results of the agent Terminus 2 (7 versions, 89 tasks, 5 runs)
# through the checks of validation/checks/.
# Usage: sh validation/terminalbench/checks.sh
# It downloads the data files that are not in the data folder, converts them, runs the
# checks, and compares each output with the recorded output in this folder.
# It needs go, python3, and curl, and no other package. It takes about 5 minutes.
set -eu
here="$(cd "$(dirname "$0")" && pwd)"
data="$here/data"
out="$here/out"
mkdir -p "$data" "$out"
sh "$here/fetch.sh" "$data"
python3 -I "$here/to_plain.py" "$data" "$out" > "$out/to_plain_output.txt"
status=0
if [ ! -f "$here/to_plain_output.txt" ]; then
  echo "NO recorded output: to_plain_output.txt (the output of this run is $out/to_plain_output.txt)"
  status=1
elif diff -q "$here/to_plain_output.txt" "$out/to_plain_output.txt" > /dev/null; then
  echo "same as the recorded output: to_plain_output.txt"
else
  echo "DIFFERENT from the recorded output: to_plain_output.txt (compare $here/to_plain_output.txt with $out/to_plain_output.txt)"
  status=1
fi
sh "$here/../checks/run.sh" terminal-bench-2 "$out/plain" "$out/groups.txt" "$out" "$here" || status=1
exit $status
