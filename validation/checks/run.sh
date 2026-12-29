#!/bin/sh
# Run the checks of validation/checks/ on one data set, and compare each output with
# the recorded output of that data set.
# Usage: sh run.sh NAME PLAIN_FOLDER GROUPS_FILE OUT_FOLDER RECORDED_FOLDER
#   PLAIN_FOLDER      one folder for each version, with its plain files
#   GROUPS_FILE       each line has the versions that ran in the same conditions
#   RECORDED_FOLDER   the folder with noise_output.txt, pairs_output.txt,
#                     invariant_output.txt, and cells_output.txt
# The scripts give an exit code that is not 0 when a number is outside its limit. This
# script does not stop there: it runs each check and compares each output with the
# recorded output. Its exit code is 1 if an output is different from the recorded
# output, or if a check gave an exit code that is not 0.
# It needs go and python3, and no other package.
set -eu
name="$1"
plain="$2"
groups="$3"
out="$4"
recorded="$5"
here="$(cd "$(dirname "$0")" && pwd)"
root="$(cd "$here/../.." && pwd)"
mkdir -p "$out"
(cd "$root" && go build -trimpath -o "$out/agentab" ./cmd/agentab)

failed=""
python3 -I "$here/noise.py" "$name" "$plain" "$out/agentab" > "$out/noise_output.txt" || failed="$failed noise.py"
python3 -I "$here/pairs.py" "$name" "$plain" "$groups" "$out/agentab" "$out/work" > "$out/pairs_output.txt" || failed="$failed pairs.py"
python3 -I "$here/invariant.py" "$name" "$plain" "$groups" "$out/agentab" "$out/work" > "$out/invariant_output.txt" || failed="$failed invariant.py"
# The test TestRealData writes its lines with the name of its file and a line number. The
# recorded output has only the lines of the test, without these.
python3 -I "$here/cells_input.py" "$name" "$plain" "$groups" "$out/cells.json"
(cd "$root" && AGENTAB_REAL="$out/cells.json" go test -count=1 -v -timeout 60m -run 'TestRealData$' ./internal/compare/) \
  > "$out/cells_test.txt" || failed="$failed TestRealData"
sed -n 's/^    real_test\.go:[0-9]*: //p' "$out/cells_test.txt" > "$out/cells_output.txt"

status=0
if [ -n "$failed" ]; then
  echo "FAILED, with an exit code that is not 0:$failed"
  status=1
fi
for f in noise_output.txt pairs_output.txt invariant_output.txt cells_output.txt; do
  if [ ! -f "$recorded/$f" ]; then
    echo "NO recorded output: $f (the output of this run is $out/$f)"
    status=1
  elif diff -q "$recorded/$f" "$out/$f" > /dev/null; then
    echo "same as the recorded output: $f"
  else
    echo "DIFFERENT from the recorded output: $f (compare $recorded/$f with $out/$f)"
    status=1
  fi
done
exit $status
