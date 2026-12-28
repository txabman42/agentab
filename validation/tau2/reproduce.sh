#!/bin/sh
# Reproduce the reference numbers from the public tau2-bench results.
# Usage: sh validation/tau2/reproduce.sh
# It downloads the data files that are not in the data folder. Then it runs the checks and
# compares their outputs with the recorded outputs in this folder.
# It needs python3 and curl, and no other package. It takes about 3 minutes.
set -eu
here="$(cd "$(dirname "$0")" && pwd)"
data="$here/data"
out="$here/out"
mkdir -p "$data" "$out"
sh "$here/fetch.sh" "$data"
python3 -I "$here/check.py" "$data" \
  claude-opus-4-8_sierra_2026-08-04,claude-opus-5_sierra_2026-08-04 \
  claude-opus-4-7_sierra_2026-05-05,claude-opus-4-8_sierra_2026-08-04 \
  gpt-5-5_sierra_2026-05-05,gpt-5-6-sol_sierra_2026-08-04 \
  grok-4-fast_sierra_2026-05-05,grok-4-1-fast_sierra_2026-05-05 \
  claude-opus-5_sierra_2026-08-04,qwen3-8-max_sierra_2026-08-04 \
  > "$out/check_output.txt"
python3 -I "$here/one_run_trap.py" "$data" "$out/check_output.txt" > "$out/one_run_trap_output.txt"
python3 -I "$here/unit_check.py" "$data" \
  claude-opus-4-8_sierra_2026-08-04,claude-opus-5_sierra_2026-08-04 \
  claude-opus-4-7_sierra_2026-05-05,claude-opus-4-8_sierra_2026-08-04 \
  gpt-5-5_sierra_2026-05-05,gpt-5-6-sol_sierra_2026-08-04 \
  gemini-2-5-pro_sierra_2026-05-05,gemini-3-1-pro-preview_sierra_2026-05-05 \
  > "$out/unit_check_output.txt"
status=0
for f in check_output.txt one_run_trap_output.txt unit_check_output.txt; do
  if diff -q "$here/$f" "$out/$f" > /dev/null; then
    echo "same as the recorded output: $f"
  else
    echo "DIFFERENT from the recorded output: $f (compare $here/$f with $out/$f)"
    status=1
  fi
done
exit "$status"
