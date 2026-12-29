#!/bin/sh
# Download the 120 report files of a public set of results on SWE-bench Verified:
# 12 agent versions (2 scaffolds, 3 models, 2 temperatures), 500 tasks, 10 runs each.
# Source: the Hugging Face dataset ASSERT-KTH/agentic-evals-artifacts, at one fixed revision.
# License of the data: CC BY 4.0 (the card of the dataset). The README of this folder has the citation.
# Each file is about 49 KB of JSON: the lists of the task identifiers by outcome. It holds no patch and no log.
# No credentials. A file that is already in the folder is not downloaded again.
# Usage: sh fetch.sh FOLDER
# The files are data from the internet. Keep them in their own folder and read them with python3 -I.
set -eu
out="$1"
here="$(cd "$(dirname "$0")" && pwd)"
base="https://huggingface.co/datasets/ASSERT-KTH/agentic-evals-artifacts/resolve/5db0c4b69382d160a313d7ceaded915398c63e13"
while IFS= read -r path; do
  version="${path%%/*}"
  rest="${path#*/}"
  folder="${rest%%/*}"
  run="${folder##*_}"
  case "$run" in [0-9]) ;; *) echo "no run number in $path" >&2; exit 1 ;; esac
  mkdir -p "$out/$version"
  file="$out/$version/run_$run.json"
  [ -s "$file" ] && continue
  curl -fsSL -A "results-listing-probe" --max-time 120 "$base/$path" -o "$file.part"
  mv -f "$file.part" "$file"
  sleep 0.2
done < "$here/reports.txt"
