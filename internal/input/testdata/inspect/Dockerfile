# Image that makes the test files of the reader for Inspect AI.
# The network is used for the build only. make.sh builds the image and runs make_logs.py in it.
FROM python:3.12-slim@sha256:df5f432ededef71dda688441d1e57f631b2427541ac6cce5cf65da41745d3f76
ENV PIP_DISABLE_PIP_VERSION_CHECK=1 PIP_NO_CACHE_DIR=1 PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1
RUN pip install "inspect-ai==0.3.298" && pip freeze > /pip-freeze.txt
RUN useradd --create-home --uid 10001 runner
USER runner
ENV HOME=/home/runner NO_COLOR=1 TERM=dumb INSPECT_DISPLAY=plain
WORKDIR /home/runner
