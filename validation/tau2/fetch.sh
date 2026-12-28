#!/bin/sh
# Download the small result index of 17 public tau2-bench submissions (domain banking_knowledge).
# Each file is about 170 KB (gzip JSON). No credentials. Each file holds the task definitions and, for each
# run, the task id, the reward, the cost, and the duration. It holds no conversation text.
# A file that is already in the folder is not downloaded again.
# Usage: sh fetch.sh EMPTY_FOLDER
# The files are data from the internet. Keep them in their own folder and read them with: python3 -I check.py FOLDER
# reproduce.sh does all steps.
set -eu
out="$1"
base="https://sierra-tau-bench-public.s3.amazonaws.com/submissions"
for s in claude-fable-5_sierra_2026-08-04 claude-opus-4-8_sierra_2026-08-04 claude-opus-5_sierra_2026-08-04 \
  glm-5-2_sierra_2026-08-04 gpt-5-6-sol_sierra_2026-08-04 grok-4-5_sierra_2026-08-04 inkling_sierra_2026-08-04 \
  kimi-k3_sierra_2026-08-04 qwen3-8-max_sierra_2026-08-04 claude-opus-4-6_sierra_2026-05-05 \
  claude-opus-4-7_sierra_2026-05-05 gemini-2-5-pro_sierra_2026-05-05 gemini-3-1-pro-preview_sierra_2026-05-05 \
  gpt-5-5_sierra_2026-05-05 grok-4-1-fast_sierra_2026-05-05 grok-4-2_sierra_2026-05-05 grok-4-fast_sierra_2026-05-05; do
  [ -s "$out/$s.json.gz" ] && continue
  curl -fsS -A "results-listing-probe" --max-time 120 "$base/$s/trajectories/banking_knowledge/results.json" -o "$out/$s.json.gz.part"
  mv -f "$out/$s.json.gz.part" "$out/$s.json.gz"
  sleep 0.3
done
