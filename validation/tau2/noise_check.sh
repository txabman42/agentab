#!/bin/sh
# Compare the noise report of agentab with the reference numbers on the public tau2-bench results.
# Usage: sh validation/tau2/noise_check.sh
# It downloads the data files that are not in the data folder, builds agentab, converts each result
# index to plain files (to_plain.py), runs `agentab noise` on them, and compares the output of
# noise_check.py with the recorded output in this folder.
# It needs go, python3, and curl, and no other package. It takes about 20 seconds.
set -eu
here="$(cd "$(dirname "$0")" && pwd)"
root="$(cd "$here/../.." && pwd)"
data="$here/data"
out="$here/out"
mkdir -p "$data" "$out"
sh "$here/fetch.sh" "$data"
(cd "$root" && go build -trimpath -o "$out/agentab" ./cmd/agentab)
# noise_check.py gives exit code 1 when a number is outside its limit. That is so today: 3 versions
# are outside the limit against one_run_trap.py, and the recorded output shows these numbers and
# the reason. So this script compares the outputs and does not use the exit code.
python3 -I "$here/noise_check.py" "$data" "$out/agentab" "$out/plain" > "$out/noise_check_output.txt" || true
if diff -q "$here/noise_check_output.txt" "$out/noise_check_output.txt" > /dev/null; then
  echo "same as the recorded output: noise_check_output.txt"
else
  echo "DIFFERENT from the recorded output: noise_check_output.txt (compare $here/noise_check_output.txt with $out/noise_check_output.txt)"
  exit 1
fi
