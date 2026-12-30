#!/bin/sh
# The test of compare.sh with the real binary: one case for each exit code of agentab,
# and cases for a wrong use and for a program that stops with no report.
# Usage: sh examples/ci/test.sh [BINARY]
# The default binary is bin/agentab, which "make build" makes. "make check" runs this test.
set -u
here="$(cd "$(dirname "$0")" && pwd)"
root="$(cd "$here/../.." && pwd)"
binary="${1:-$root/bin/agentab}"
cases="$root/cmd/agentab/testdata/compare"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
failed=0

# sides CASE copies the input files of a case of the tests of the command to two folders.
sides() {
  rm -rf "$work/baseline" "$work/candidate"
  mkdir -p "$work/baseline" "$work/candidate"
  cp "$cases/$1"/base*.jsonl "$work/baseline/"
  cp "$cases/$1"/cand*.jsonl "$work/candidate/"
}

# expect NAME CODE TEXT COMMAND... runs the command. It fails the test if the exit code is
# not CODE or if the output does not have TEXT.
expect() {
  name="$1"; want_code="$2"; want_text="$3"; shift 3
  output="$("$@" 2>&1)"
  code=$?
  if [ "$code" -ne "$want_code" ]; then
    echo "FAIL: $name: exit code $code, want $want_code"
    failed=1
  elif ! printf '%s\n' "$output" | grep -q -F -- "$want_text"; then
    echo "FAIL: $name: the output does not have \"$want_text\""
    printf '%s\n' "$output" | sed 's/^/    /'
    failed=1
  else
    echo "ok:   $name: exit code $code"
  fi
}

run() { AGENTAB="$binary" sh "$here/compare.sh" "$@"; }

# The four exit codes of agentab, with the real binary.
sides better
expect "better: the job passes" 0 'the verdict is "better". The job passes.' run "$work/baseline" "$work/candidate"
sides not-different
expect "not different with a margin: the job passes" 0 'the verdict is "not different". The job passes.' run "$work/baseline" "$work/candidate" 5
sides worse
expect "worse: the job fails" 1 'the candidate is worse. The job fails.' run "$work/baseline" "$work/candidate"
sides not-known
expect "not known: the job asks for more data" 2 'the verdict is "not known"' run "$work/baseline" "$work/candidate" 20
expect "not known: the report says what is missing" 2 'To show a change of 20.0 points (the margin): about 46 tasks' run "$work/baseline" "$work/candidate" 20
expect "not known with NOT_KNOWN=pass: the job passes" 0 'NOT_KNOWN=pass' env NOT_KNOWN=pass AGENTAB="$binary" sh "$here/compare.sh" "$work/baseline" "$work/candidate" 20
sides error-missing-field
expect "an input error: the job fails with the message of agentab" 3 'cand.jsonl, line 2: the field "task" is missing' run "$work/baseline" "$work/candidate"
sides better
expect "a wrong margin: the job fails" 3 'the margin "large" is not a number' run "$work/baseline" "$work/candidate" large

# A wrong use of the script.
expect "no arguments" 3 'Usage: sh compare.sh' run
expect "a folder that does not exist" 3 'does not exist or has no file' run "$work/baseline" "$work/nothing"
mkdir -p "$work/empty"
expect "a folder with no file" 3 'does not exist or has no file' run "$work/baseline" "$work/empty"
expect "a command that does not exist" 3 'gave exit code 127' env AGENTAB="$work/no-such-command" sh "$here/compare.sh" "$work/baseline" "$work/candidate"

# A program that stops because of a fault that Go cannot catch gives exit code 2 and no report
# (docs/adr/0023-an-error-of-the-program.md). The job must not read this as "not known". The
# real binary has no known input that does this, so this case uses a command that does only that.
printf '#!/bin/sh\necho "fatal error: runtime: out of memory" >&2\nexit 2\n' > "$work/stops"
chmod +x "$work/stops"
expect "exit code 2 with no report is an error, not \"not known\"" 3 'gave exit code 2 and no verdict' env AGENTAB="$work/stops" sh "$here/compare.sh" "$work/baseline" "$work/candidate"
# A report with a verdict that does not agree with the exit code.
printf '#!/bin/sh\nprintf "\\n  verdict      better\\n"\nexit 1\n' > "$work/disagrees"
chmod +x "$work/disagrees"
expect "a verdict that does not agree with the exit code is an error" 3 'gave exit code 1 and no verdict' env AGENTAB="$work/disagrees" sh "$here/compare.sh" "$work/baseline" "$work/candidate"

if [ "$failed" -ne 0 ]; then
  echo "FAILED: examples/ci/test.sh"
  exit 1
fi
echo "examples/ci/test.sh: all cases pass."
