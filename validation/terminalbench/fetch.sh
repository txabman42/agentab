#!/bin/sh
# Download the job results of 7 public submissions to the Terminal-Bench 2.0 leaderboard:
# the agent Terminus 2 (version 2.0.0) with 7 models, 89 tasks, 5 trials for each task.
# Source: the Hugging Face dataset harborframework/terminal-bench-2-leaderboard, at one fixed revision.
# License of the data: Apache-2.0 (the card of the dataset).
# Each file is 7 to 37 KB of JSON: for each reward value and each type of exception, the names of the trials.
# It holds no log and no conversation text. No credentials.
# A file that is already in the folder is not downloaded again.
# Usage: sh fetch.sh FOLDER
# The files are data from the internet. Keep them in their own folder and read them with python3 -I.
set -eu
out="$1"
here="$(cd "$(dirname "$0")" && pwd)"
base="https://huggingface.co/datasets/harborframework/terminal-bench-2-leaderboard/resolve/572b2614be2c0cb2527e14f5b1e4026f1072e6c1/submissions/terminal-bench/2.0"
while IFS= read -r job; do
  version="${job%%/*}"
  name="${job#*/}"
  mkdir -p "$out/$version"
  file="$out/$version/$name.json"
  [ -s "$file" ] && continue
  curl -fsSL -A "results-listing-probe" --max-time 120 "$base/$job/result.json" -o "$file.part"
  mv -f "$file.part" "$file"
  sleep 0.2
done < "$here/jobs.txt"
