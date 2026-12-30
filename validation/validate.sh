#!/bin/sh
# Run all checks on real data, and compare each output with its recorded output.
# Usage: sh validation/validate.sh   (or: make validate)
# It runs each script of the list below also when an earlier one fails, and it gives
# exit code 1 if one of them fails. It needs go, python3, and curl, and no other
# package. The first run needs the network and downloads about 9 MB.
set -u
here="$(cd "$(dirname "$0")" && pwd)"
failed=""
for script in tau2/reproduce.sh tau2/noise_check.sh tau2/compare_check.sh tau2/readme.sh tau2/checks.sh swebench/checks.sh terminalbench/checks.sh; do
  echo "== validation/$script"
  if ! sh "$here/$script"; then
    failed="$failed validation/$script"
  fi
done
if [ -n "$failed" ]; then
  echo "FAILED:$failed"
  exit 1
fi
echo "All outputs are the same as the recorded outputs."
