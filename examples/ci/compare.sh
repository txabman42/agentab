#!/bin/sh
# An example for a CI job: compare the candidate with the baseline, and pass or fail
# the job from the verdict of agentab. Copy this file and change it for your job.
#
# Usage: sh compare.sh BASELINE_FOLDER CANDIDATE_FOLDER [MARGIN]
#
#   BASELINE_FOLDER    The result files of the baseline: one file for each execution
#                      of the eval. Your eval makes these files before this script
#                      runs. agentab does not run the agent.
#   CANDIDATE_FOLDER   The result files of the candidate, on the same tasks.
#   MARGIN             The smallest difference that is important to you, in points.
#                      Without it, the verdict "not different" is not possible.
#
# Settings (environment variables):
#   AGENTAB     The command. The default is "agentab".
#   NOT_KNOWN   What the job does when the verdict is "not known": "fail" (the
#               default) or "pass".
#
# Exit code:
#   0  better or not different: the job passes.
#   1  worse: the job fails.
#   2  not known: the data are not sufficient for a verdict. The report says what is
#      missing. The job fails, unless NOT_KNOWN is "pass".
#   3  error: agentab could not compare the files, or the script was used incorrectly.
set -u

if [ $# -lt 2 ] || [ $# -gt 3 ]; then
  echo "Usage: sh compare.sh BASELINE_FOLDER CANDIDATE_FOLDER [MARGIN]" >&2
  exit 3
fi
baseline="$1"
candidate="$2"
agentab="${AGENTAB:-agentab}"
for folder in "$baseline" "$candidate"; do
  if [ ! -d "$folder" ] || [ -z "$(ls "$folder")" ]; then
    echo "compare.sh: the folder $folder does not exist or has no file" >&2
    exit 3
  fi
done

report="$(mktemp)"
trap 'rm -f "$report"' EXIT
if [ $# -eq 3 ]; then
  "$agentab" compare --baseline "$baseline"/* --candidate "$candidate"/* --margin "$3" > "$report"
else
  "$agentab" compare --baseline "$baseline"/* --candidate "$candidate"/* > "$report"
fi
code=$?
cat "$report"

# The script reads the exit code and the verdict line of the report. A program that
# stops because of a fault can give an exit code with no report. For example, the Go
# runtime gives exit code 2 when the memory is full, and 2 is also "not known".
# The verdict line can have an explanation in brackets after the verdict.
verdict="$(sed -n 's/^  verdict  *//p' "$report" | sed 's/ (.*//')"
case "$code:$verdict" in
  "0:better" | "0:not different")
    echo "compare.sh: the verdict is \"$verdict\". The job passes."
    exit 0
    ;;
  "1:worse")
    echo "compare.sh: the candidate is worse. The job fails."
    exit 1
    ;;
  "2:not known")
    echo "compare.sh: the verdict is \"not known\". The data are not sufficient for a verdict."
    echo "compare.sh: the line \"missing\" of the report says which data are necessary."
    if [ "${NOT_KNOWN:-fail}" = "pass" ]; then
      echo "compare.sh: NOT_KNOWN=pass, so the job passes with no verdict."
      exit 0
    fi
    exit 2
    ;;
esac
echo "compare.sh: agentab gave exit code $code and no verdict that agrees with it. The job fails." >&2
exit 3
