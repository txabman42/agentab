package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"testing"
)

// compareCase is one golden case of the compare command: a folder in
// testdata/compare with the input files and the expected outputs.
type compareCase struct {
	name string   // the folder
	logs []string // logs of Inspect AI from internal/input/testdata/inspect
	args []string // the arguments after "compare"
	code int      // the expected exit code
}

// TestCompareReport runs the compare command on the files of each folder in
// testdata/compare and compares the text, the JSON, and the exit code with the
// golden files.
//
// testdata/compare/make_cases.py has the tables that the input files come from.
// testdata/compare/check.py calculates the numbers of the files want.json again,
// from the formulas and with no code of agentab. Run it after each update of a
// golden file: python3 -I -B check.py
func TestCompareReport(t *testing.T) {
	two := []string{"--baseline", "base.jsonl", "--candidate", "cand.jsonl"}
	four := []string{"--baseline", "base1.jsonl", "base2.jsonl", "--candidate", "cand1.jsonl", "cand2.jsonl"}
	with := func(args []string, more ...string) []string {
		return append(append([]string{}, args...), more...)
	}
	tests := []compareCase{
		// One case or more for each verdict.
		{name: "better", args: four, code: exitOK},
		{name: "worse", args: two, code: exitWorse},
		{name: "not-different", args: with(two, "--margin", "5"), code: exitOK},
		{name: "not-known", args: with(four, "--margin", "20"), code: exitNotKnown},
		{name: "not-known-no-margin", args: four, code: exitNotKnown},
		{name: "more-tasks", args: with(four, "--margin", "5"), code: exitNotKnown},
		{name: "more-runs", args: with(four, "--margin", "10"), code: exitNotKnown},
		{name: "one-run-task", args: with(four, "--margin", "10"), code: exitNotKnown},
		{name: "few-tasks", args: two, code: exitNotKnown},
		{name: "not-confirmed", args: two, code: exitNotKnown},
		{name: "no-difference", args: with(two, "--margin", "5"), code: exitNotKnown},
		{name: "same-file", args: []string{"--baseline", "runs.jsonl", "--candidate", "./runs.jsonl"}, code: exitNotKnown},
		// The control.
		{
			name: "control", code: exitNotKnown,
			args: []string{"--baseline", "old1.jsonl", "old2.jsonl", "--candidate", "cand1.jsonl", "cand2.jsonl", "--control", "new1.jsonl", "new2.jsonl"},
		},
		// The candidate is the old file of the baseline: the control does not make this a comparison.
		{name: "candidate-is-baseline", args: []string{"--baseline", "old.jsonl", "--candidate", "old.jsonl", "--control", "new.jsonl"}, code: exitNotKnown},
		// The control is the old file of the baseline: the comparison has no control.
		{name: "control-is-baseline", args: []string{"--baseline", "old.jsonl", "--candidate", "cand.jsonl", "--control", "old.jsonl"}, code: exitOK},
		// Lost runs.
		{name: "lost-runs", args: four, code: exitNotKnown},
		{name: "lost-runs-same-verdict", args: four, code: exitOK},
		// The shape of the input.
		{name: "scores", args: two, code: exitOK},
		{name: "not-shared", args: two, code: exitOK},
		{name: "same-version", args: two, code: exitNotKnown},
		{name: "two-agents", args: two, code: exitOK},
		{name: "many-runs", args: two, code: exitNotKnown},
		{name: "same-difference", args: with(two, "--margin", "5"), code: exitNotKnown},
		// Logs of Inspect AI. The tables in make_logs.py give the scores.
		{
			name: "inspect", logs: []string{"execution-1.json", "execution-2.json"}, code: exitNotKnown,
			args: []string{"--baseline", "execution-1.json", "--candidate", "execution-2.json"},
		},
		{
			name: "inspect-and-plain", logs: []string{"execution-1.json"}, code: exitNotKnown,
			args: []string{"--baseline", "execution-1.json", "--candidate", "cand.jsonl"},
		},
		// A log and its retry have runs that are the same run.
		{
			name: "inspect-same-runs", logs: []string{"retry-1.json", "retry-2.json"}, code: exitNotKnown,
			args: []string{"--baseline", "retry-1.json", "--candidate", "retry-2.json"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := enterCase(t, "compare", tt.name, tt.logs)

			var stdout, stderr bytes.Buffer
			code := run(append([]string{"compare"}, tt.args...), &stdout, &stderr)
			if code != tt.code || stderr.Len() != 0 {
				t.Fatalf("text: exit code = %d, stderr = %q, want %d and no error", code, stderr.String(), tt.code)
			}
			golden(t, filepath.Join(dir, "want.txt"), stdout.String())

			stdout.Reset()
			code = run(append([]string{"compare", "--format", "json"}, tt.args...), &stdout, &stderr)
			if code != tt.code || stderr.Len() != 0 {
				t.Fatalf("JSON: exit code = %d, stderr = %q, want %d and no error", code, stderr.String(), tt.code)
			}
			if !json.Valid(stdout.Bytes()) {
				t.Errorf("the JSON output is not valid JSON:\n%s", stdout.String())
			}
			golden(t, filepath.Join(dir, "want.json"), stdout.String())
		})
	}
}

// TestCompareErrors runs the compare command on wrong input and wrong
// arguments. The command must give exit code 3, write nothing to the standard
// output, and write the error of the golden file.
func TestCompareErrors(t *testing.T) {
	two := []string{"--baseline", "base.jsonl", "--candidate", "cand.jsonl"}
	with := func(more ...string) []string {
		return append(append([]string{}, two...), more...)
	}
	tests := []compareCase{
		// Wrong usage.
		{name: "error-no-baseline", args: []string{"--candidate", "cand.jsonl"}},
		{name: "error-no-candidate", args: []string{"--baseline", "base.jsonl", "--margin", "3"}},
		{name: "error-unknown-option", args: with("--verbose")},
		{name: "error-margin-value", args: with("--margin", "large")},
		{name: "error-margin-zero", args: with("--margin=0")},
		{name: "error-margin-no-value", args: with("--margin")},
		// The number forms that only a program writes: a hexadecimal number is 8 here.
		{name: "error-margin-not-decimal", args: with("--margin", "0x1p3")},
		// A margin that the report cannot show: it would print as 0.0 points.
		{name: "error-margin-too-small", args: with("--margin", "0.0001")},
		// A list of control files that is empty must not give a comparison with the baseline.
		{name: "error-control-no-file", args: with("--control")},
		{name: "error-format-value", args: with("--format", "xml")},
		{name: "error-file-with-no-option", args: []string{"base.jsonl", "--candidate", "cand.jsonl"}},
		// Input that cannot be read.
		{name: "error-no-such-file", args: []string{"--baseline", "base.jsonl", "--candidate", "nothing.jsonl"}},
		{name: "error-empty-file", args: two},
		{name: "error-not-json", args: two},
		{name: "error-missing-field", args: two},
		{name: "error-score-out-of-range", args: two},
		{name: "error-two-versions", args: []string{"--baseline", "base1.jsonl", "base2.jsonl", "--candidate", "cand.jsonl"}},
		// Input that is not a comparison.
		{name: "error-no-shared-task", args: two},
		{name: "error-no-score", args: two},
		{name: "error-control-version", args: with("--control", "control.jsonl")},
		{name: "error-no-shared-task-control", args: with("--control", "control.jsonl")},
		{
			name: "error-inspect-evals", logs: []string{"execution-1.json", "other-eval.json"},
			args: []string{"--baseline", "execution-1.json", "--candidate", "other-eval.json"},
		},
		{
			name: "error-inspect-scorers", logs: []string{"some-fail.json", "value-types.json"},
			args: []string{"--baseline", "some-fail.json", "--candidate", "value-types.json"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := enterCase(t, "compare", tt.name, tt.logs)

			var stdout, stderr bytes.Buffer
			code := run(append([]string{"compare"}, tt.args...), &stdout, &stderr)
			if code != exitError {
				t.Errorf("exit code = %d, want %d", code, exitError)
			}
			if stdout.Len() != 0 {
				t.Errorf("stdout = %q, want it empty", stdout.String())
			}
			golden(t, filepath.Join(dir, "want.stderr"), stderr.String())
		})
	}
}

// The exit code follows the verdict: 0, 1, 2, and 3 for an error.
func TestCompareExitCodes(t *testing.T) {
	tests := []struct {
		name string
		dir  string
		args []string
		want int
	}{
		{name: "better is 0", dir: "better", args: []string{"--baseline", "base1.jsonl", "base2.jsonl", "--candidate", "cand1.jsonl", "cand2.jsonl"}, want: 0},
		{name: "not different is 0", dir: "not-different", args: []string{"--baseline", "base.jsonl", "--candidate", "cand.jsonl", "--margin", "5"}, want: 0},
		{name: "worse is 1", dir: "worse", args: []string{"--baseline", "base.jsonl", "--candidate", "cand.jsonl"}, want: 1},
		{name: "not known is 2", dir: "few-tasks", args: []string{"--baseline", "base.jsonl", "--candidate", "cand.jsonl"}, want: 2},
		{name: "an error is 3", dir: "error-empty-file", args: []string{"--baseline", "base.jsonl", "--candidate", "cand.jsonl"}, want: 3},
		// The flag package of Go gives 2 for a wrong option. 2 is the code of "not known".
		{name: "a wrong option is 3", dir: "better", args: []string{"--baseline", "base1.jsonl", "--candidate", "cand1.jsonl", "--nothing"}, want: 3},
		{name: "a missing option is 3", dir: "better", args: []string{"--baseline", "base1.jsonl"}, want: 3},
		{name: "no argument is 3", dir: "better", args: nil, want: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(filepath.Join("testdata", "compare", tt.dir))
			var stdout, stderr bytes.Buffer
			if code := run(append([]string{"compare"}, tt.args...), &stdout, &stderr); code != tt.want {
				t.Errorf("exit code = %d, want %d. stderr: %s", code, tt.want, stderr.String())
			}
		})
	}
}

func TestCompareOptions(t *testing.T) {
	files := []string{"--baseline", "base1.jsonl", "base2.jsonl", "--candidate", "cand1.jsonl", "cand2.jsonl"}
	tests := []struct {
		name string
		args []string
		want string // the golden file of the case "not-known" with the expected output
	}{
		{name: "the options before the files", args: append([]string{"--margin", "20", "--format", "json"}, files...), want: "want.json"},
		{name: "the options with an equals sign", args: append([]string{"--margin=20", "--format=text"}, files...), want: "want.txt"},
		{name: "the candidate before the baseline", args: []string{"--candidate", "cand1.jsonl", "cand2.jsonl", "--margin", "20.0", "--baseline", "base1.jsonl", "base2.jsonl"}, want: "want.txt"},
		{name: "an option for each file", args: []string{"--baseline=base1.jsonl", "--baseline", "base2.jsonl", "--candidate", "cand1.jsonl", "--candidate=cand2.jsonl", "--margin", "20"}, want: "want.txt"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(filepath.Join("testdata", "compare", "not-known"))
			var stdout, stderr bytes.Buffer
			code := run(append([]string{"compare"}, tt.args...), &stdout, &stderr)
			if code != exitNotKnown || stderr.Len() != 0 {
				t.Fatalf("exit code = %d, stderr = %q, want %d and no error", code, stderr.String(), exitNotKnown)
			}
			golden(t, tt.want, stdout.String())
		})
	}
}
