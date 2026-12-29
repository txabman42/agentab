package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// update writes the golden files again: go test ./cmd/agentab -update.
// Do this only on purpose, read the changes, and say why in the commit message.
var update = flag.Bool("update", false, "write the golden files again")

// golden compares got with the content of the golden file, or writes the file when -update is set.
func golden(t *testing.T, file, got string) {
	t.Helper()
	if *update {
		if err := os.WriteFile(file, []byte(got), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(file) //nolint:gosec // The test reads its own golden file.
	if err != nil {
		t.Fatalf("no golden file: %v", err)
	}
	if got != string(want) {
		t.Errorf("%s: the output is not the golden file.\ngot:\n%s\nwant:\n%s", file, got, want)
	}
}

// enter makes the folder of one case in testdata/noise the working folder, and
// returns its full path for the golden files.
//
// A case that reads logs of Inspect AI runs in a temporary folder. The files of
// the case and the named logs of internal/input/testdata/inspect (files from the
// real runner) are copied into it, so that the repository has each log one time.
func enter(t *testing.T, name string, logs []string) string {
	t.Helper()
	return enterCase(t, "noise", name, logs)
}

// enterCase does the work of enter for the cases of one command.
func enterCase(t *testing.T, command, name string, logs []string) string {
	t.Helper()
	dir, err := filepath.Abs(filepath.Join("testdata", command, name))
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) == 0 {
		t.Chdir(dir)
		return dir
	}
	work := t.TempDir()
	copyFile := func(from string) {
		data, err := os.ReadFile(from) //nolint:gosec // The test reads its own files.
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(work, filepath.Base(from)), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, log := range logs {
		copyFile(filepath.Join("..", "..", "internal", "input", "testdata", "inspect", log))
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), "want.") {
			copyFile(filepath.Join(dir, entry.Name()))
		}
	}
	t.Chdir(work)
	return dir
}

// TestNoiseReport runs the noise command on the files of each folder in
// testdata/noise and compares the text and the JSON with the golden files.
//
// The golden file of the case "normal" was written by hand before the code, from
// this calculation. Ten tasks, four files, one run of each task in each file.
// Four tasks do not have the same score in all runs:
//
//	t03: 1 1 1 0   t04: 1 0 1 0   t06: 0 0 0 1   t08: 0 1 1 0
//
// Pass rate: the task means are 0.75, 0.5, 0.25, 0.5, four tasks have 1 and two have 0.
// (4 + 2) / 10 = 60.0%.
// Two runs differ: of the 6 pairs of runs, 3 differ for t03 and t06 and 4 differ for t04 and t08.
// (0.5 + 0.667 + 0.5 + 0.667) / 10 = 23%. Tasks with pass and fail: 4 of 10 = 40%.
// One run against one run: the difference of a task is -1 or +1 with a probability of
// 0.25 each (t03, t06) or 1/3 each (t04, t08). The sum S of the four differences has
// P(S = 0) = 0.25, P(|S| = 1) = 0.416667, P(|S| = 2) = 0.236111, P(|S| = 3) = 0.083333,
// P(|S| = 4) = 0.013889. One task is 10 points, so 3 points or more is |S| of 1 or more: 75%.
// P(|S| <= 2) = 0.902778 and P(|S| <= 3) = 0.986111, so the 95% size is 3 tasks = 30.0 points.
// Smallest change: the variances are 0.25, 0.333333, 0.25, 0.333333. The sum S of
// 2 x variance / 4 is 0.583333. With the condition of the comparison (docs/adr/0021):
// (1.959964 x root(S + 3.841459) + 0.841621 x root(S)) / 10 = (4.122821 + 0.642799) / 10 = 47.7 points.
// With two times the runs, S is 0.291667: (3.984625 + 0.454528) / 10 = 44.4 points.
//
// The golden text of the case "inspect-and-plain" was also written by hand first.
// The tables of make_logs.py and the plain file give three runs for each task:
//
//	t01: 1 1 0   t02: 1 0 1   t03: 0 0 1   t04: 1 0 1
//
// Pass rate: (2/3 + 2/3 + 1/3 + 2/3) / 4 = 58.3%. Two runs differ: 2 of 3 pairs for each task = 67%.
// One run against one run: the difference of each task is -1, 0, or +1 with a probability of 1/3 each.
// Of the 81 cases for four tasks, the sum is 0 in 19, so 62 / 81 = 77% have 3 points or more.
// |S| is 3 or less in 79 of 81 cases (97.5%) and 2 or less in 71 (87.7%): the 95% size is 3 tasks = 75.0 points.
// Smallest change: each variance is 1/3. The sum S of 2 x variance / 3 is 8/9:
// (1.959964 x root(8/9 + 3.841459) + 0.841621 x root(8/9)) / 4 = (4.262796 + 0.793488) / 4 = 1.264. With two
// times the runs, S is 4/9: (4.057600 + 0.561081) / 4 = 1.155. The two are more than 100 points.
//
// The three other cases with logs of Inspect AI have too little variation for a size:
// "inspect" (t01: 1 1, t02: 1 0, t03: 0 0, t04: 1 0) has a pass rate of 50.0% and 2 of 4 tasks differ;
// "inspect-epochs" (t01: 1 1 1, t02: 1 0 1, t03: 0 0 0, t04: 0 1 0) has 50.0% and (2/3 + 2/3) / 4 = 33%;
// "inspect-lost-runs" uses only t01 (1 0 from the first log, 1 from the second): 66.7% and 67%.
// The same is true for "inspect-retry", the log of a retry alone (t01: 1 0, t02: 1 1, t03: 0 1, t04: 0 0):
// 50.0% and 2 of 4 tasks differ. And for "inspect-error-with-score" (t01: 1 0, t02: 0 1, where the 0 of
// t02 is the score of a run with an error of the runner): 50.0% and 2 of 2 tasks differ.
//
// The numbers of the other golden files come from the code. The script
// testdata/noise/check.py calculates them again in a different way (a list of
// all cases, with exact fractions) and compares them with the files want.json.
// Run it after each update of a golden file: python3 -I -B check.py
func TestNoiseReport(t *testing.T) {
	tests := []struct {
		name  string   // the folder in testdata/noise
		logs  []string // logs of Inspect AI from internal/input/testdata/inspect
		files []string
	}{
		{name: "normal", files: []string{"run1.jsonl", "run2.jsonl", "run3.jsonl", "run4.jsonl"}},
		{name: "lost-runs", files: []string{"runs.jsonl"}},
		{name: "one-run-tasks", files: []string{"runs.jsonl"}},
		{name: "no-variation", files: []string{"run1.jsonl", "run2.jsonl"}},
		{name: "little-variation", files: []string{"run1.jsonl", "run2.jsonl"}},
		{name: "scores-between-0-and-1", files: []string{"runs.jsonl"}},
		{name: "different-tasks", files: []string{"run1.jsonl", "run2.jsonl"}},
		{name: "same-content", files: []string{"run1.jsonl", "copy.jsonl", "run2.jsonl"}},
		{name: "agent-and-version", files: []string{"run1.jsonl", "run2.jsonl"}},
		// Logs of Inspect AI. The tables in make_logs.py give the scores.
		{name: "inspect", logs: []string{"execution-1.json", "execution-2.json"}, files: []string{"execution-1.json", "execution-2.json"}},
		{name: "inspect-epochs", logs: []string{"epochs.json"}, files: []string{"epochs.json"}},
		{name: "inspect-and-plain", logs: []string{"execution-1.json", "execution-2.json"}, files: []string{"execution-1.json", "execution-2.json", "run3.jsonl"}},
		{name: "inspect-lost-runs", logs: []string{"sample-errors.json", "stopped.json"}, files: []string{"sample-errors.json", "stopped.json"}},
		{name: "inspect-retry", logs: []string{"retry-2.json"}, files: []string{"retry-2.json"}},
		{name: "inspect-error-with-score", logs: []string{"error-with-score.json"}, files: []string{"error-with-score.json"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := enter(t, tt.name, tt.logs)

			var stdout, stderr bytes.Buffer
			code := run(append([]string{"noise"}, tt.files...), &stdout, &stderr)
			if code != exitOK || stderr.Len() != 0 {
				t.Fatalf("text: exit code = %d, stderr = %q, want %d and no error", code, stderr.String(), exitOK)
			}
			golden(t, filepath.Join(dir, "want.txt"), stdout.String())

			stdout.Reset()
			code = run(append([]string{"noise", "--format", "json"}, tt.files...), &stdout, &stderr)
			if code != exitOK || stderr.Len() != 0 {
				t.Fatalf("JSON: exit code = %d, stderr = %q, want %d and no error", code, stderr.String(), exitOK)
			}
			if !json.Valid(stdout.Bytes()) {
				t.Errorf("the JSON output is not valid JSON:\n%s", stdout.String())
			}
			golden(t, filepath.Join(dir, "want.json"), stdout.String())
		})
	}
}

// TestNoiseErrors runs the noise command on wrong input. The command must give
// exit code 3, write nothing to the standard output, and write the error of the
// golden file.
func TestNoiseErrors(t *testing.T) {
	tests := []struct {
		name string   // the folder in testdata/noise
		logs []string // logs of Inspect AI from internal/input/testdata/inspect
		args []string
	}{
		{name: "error-one-run", args: []string{"runs.jsonl"}},
		{name: "error-two-versions", args: []string{"run1.jsonl", "run2.jsonl"}},
		{name: "error-empty-file", args: []string{"run1.jsonl", "run2.jsonl"}},
		{name: "error-not-json", args: []string{"runs.jsonl"}},
		{name: "error-missing-field", args: []string{"runs.jsonl"}},
		{name: "error-no-score", args: []string{"runs.jsonl"}},
		{name: "error-score-and-lost", args: []string{"runs.jsonl"}},
		{name: "error-score-out-of-range", args: []string{"runs.jsonl"}},
		{name: "error-same-run-two-times", args: []string{"runs.jsonl"}},
		{name: "error-same-file", args: []string{"run1.jsonl", "./run1.jsonl"}},
		{name: "error-no-shared-task", args: []string{"run1.jsonl", "run2.jsonl"}},
		{name: "error-not-utf8", args: []string{"runs.jsonl"}},
		{name: "error-text-after-object", args: []string{"runs.jsonl"}},
		{name: "error-unknown-format", args: []string{"results.json"}},
		{name: "error-not-text", args: []string{"results.csv"}},
		{name: "error-no-such-file", args: []string{"nothing.jsonl"}},
		{name: "error-no-file", args: nil},
		{name: "error-format-value", args: []string{"--format", "xml", "runs.jsonl"}},
		{name: "error-format-no-value", args: []string{"runs.jsonl", "--format"}},
		{name: "error-unknown-option", args: []string{"--verbose", "runs.jsonl"}},
		{name: "error-inspect-two-scorers", logs: []string{"two-scorers.json"}, args: []string{"two-scorers.json"}},
		{name: "error-inspect-value", logs: []string{"value-text.json"}, args: []string{"value-text.json"}},
		{name: "error-inspect-evals", logs: []string{"execution-1.json", "other-eval.json"}, args: []string{"execution-1.json", "other-eval.json"}},
		{name: "error-inspect-models", logs: []string{"execution-1.json", "other-model.json"}, args: []string{"execution-1.json", "other-model.json"}},
		{name: "error-inspect-stopped", logs: []string{"stopped.json"}, args: []string{"stopped.json"}},
		{name: "error-inspect-eval-format", logs: []string{"default-format.eval"}, args: []string{"default-format.eval"}},
		// The log of an eval that stopped and the log of its retry: the second log has again the runs of the first.
		{name: "error-inspect-retry", logs: []string{"retry-1.json", "retry-2.json"}, args: []string{"retry-1.json", "retry-2.json"}},
		{name: "error-inspect-scorers", logs: []string{"some-fail.json", "value-types.json"}, args: []string{"some-fail.json", "value-types.json"}},
		{name: "error-inspect-not-a-number", logs: []string{"excluded.json"}, args: []string{"excluded.json"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := enter(t, tt.name, tt.logs)

			var stdout, stderr bytes.Buffer
			code := run(append([]string{"noise"}, tt.args...), &stdout, &stderr)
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

func TestNoiseOptions(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string // the golden file with the expected output
	}{
		{name: "the format after the files", args: []string{"run1.jsonl", "run2.jsonl", "run3.jsonl", "run4.jsonl", "--format", "json"}, want: "want.json"},
		{name: "the format with an equals sign", args: []string{"--format=json", "run1.jsonl", "run2.jsonl", "run3.jsonl", "run4.jsonl"}, want: "want.json"},
		{name: "the format text", args: []string{"--format", "text", "run1.jsonl", "run2.jsonl", "run3.jsonl", "run4.jsonl"}, want: "want.txt"},
		{name: "one hyphen", args: []string{"-format", "json", "run1.jsonl", "run2.jsonl", "run3.jsonl", "run4.jsonl"}, want: "want.json"},
		{name: "files after two hyphens", args: []string{"--", "run1.jsonl", "run2.jsonl", "run3.jsonl", "run4.jsonl"}, want: "want.txt"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(filepath.Join("testdata", "noise", "normal"))
			want, err := os.ReadFile(tt.want)
			if err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			code := run(append([]string{"noise"}, tt.args...), &stdout, &stderr)
			if code != exitOK || stderr.Len() != 0 {
				t.Fatalf("exit code = %d, stderr = %q, want %d and no error", code, stderr.String(), exitOK)
			}
			if stdout.String() != string(want) {
				t.Errorf("stdout =\n%s\nwant the content of %s", stdout.String(), tt.want)
			}
		})
	}
}

// A name of a file can come from a folder of a different person. The error
// message must not send its control characters to the terminal.
func TestNoiseErrorHasNoControlCharacters(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"noise", "no\x1b[31msuch\afile.jsonl"}, &stdout, &stderr)
	if code != exitError {
		t.Errorf("exit code = %d, want %d", code, exitError)
	}
	want := `agentab noise: no\x1b[31msuch\afile.jsonl: cannot open the file: no such file or directory` + "\n"
	if stderr.String() != want {
		t.Errorf("stderr = %q, want %q", stderr.String(), want)
	}
}
