#!/bin/sh
# Make the test files of the reader for Inspect AI again.
# Usage: sh internal/input/testdata/inspect/make.sh
# It builds a Docker image with the pinned runner (the build needs the network), then runs
# make_logs.py in a container with no network, no capabilities, and a user that is not root.
# It writes the logs and expected.json into this folder. The logs have dates and random
# identifiers, so new files are not the same bytes as the files before.
# Update the files only on purpose, and say why in the commit message.
set -eu
here="$(cd "$(dirname "$0")" && pwd)"
image="agentab-inspect-testdata:0.3.298"
docker build --quiet --tag "$image" --file "$here/Dockerfile" "$here" > /dev/null
out="$here/out"
rm -rf "$out"
mkdir -p "$out"
docker run --rm --network none --cap-drop ALL --security-opt no-new-privileges --cpus 1 --memory 3g \
  -v "$here/make_logs.py":/work/make_logs.py:ro -v "$here/retry_task.py":/work/retry_task.py:ro -v "$out":/work/out \
  "$image" python /work/make_logs.py /work/out
for f in "$out"/*.json "$out"/*.eval; do
  mv -f "$f" "$here/"
done
rmdir "$out"
