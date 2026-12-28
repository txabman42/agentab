package input

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// The files in testdata/inspect come from the real runner (inspect-ai 0.3.298).
// The script make_logs.py in that folder made them, and it wrote expected.json
// from its own tables, not from the logs.

// expectedInspect is the content of testdata/inspect/expected.json.
type expectedInspect struct {
	Files map[string]struct {
		Runs []struct {
			Task  string   `json:"task"`
			Run   int      `json:"run"`
			Score *float64 `json:"score"`
			Lost  bool     `json:"lost"`
		} `json:"runs"`
		Error string `json:"error"`
	} `json:"files"`
}

// simpleRun is a run with only the fields that the script knows.
type simpleRun struct {
	Task   string
	Number int
	Score  float64
	Lost   bool
}

func sortRuns(runs []simpleRun) {
	sort.Slice(runs, func(i, j int) bool {
		if runs[i].Task != runs[j].Task {
			return runs[i].Task < runs[j].Task
		}
		return runs[i].Number < runs[j].Number
	})
}

// TestInspectReaderGivesTheRunsOfTheRunner is the test for claim C8: the reader
// gives the same runs that the script made with the runner. For a log that the
// reader must refuse, the script gives a text that the error must contain.
func TestInspectReaderGivesTheRunsOfTheRunner(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "inspect", "expected.json"))
	if err != nil {
		t.Fatal(err)
	}
	var expected expectedInspect
	if err := json.Unmarshal(raw, &expected); err != nil {
		t.Fatal(err)
	}
	if len(expected.Files) != 23 {
		t.Fatalf("expected.json has %d files, want 23", len(expected.Files))
	}
	for name, want := range expected.Files {
		t.Run(name, func(t *testing.T) {
			got, err := ReadFile(filepath.Join("testdata", "inspect", name))
			if want.Error != "" {
				if err == nil || !strings.Contains(err.Error(), want.Error) || !strings.Contains(err.Error(), name) {
					t.Fatalf("error = %v, want an error that names %s and contains %q", err, name, want.Error)
				}
				return
			}
			if err != nil {
				t.Fatalf("ReadFile: %v", err)
			}
			if got.Format != FormatInspect {
				t.Errorf("Format = %q, want %q", got.Format, FormatInspect)
			}
			var gotRuns, wantRuns []simpleRun
			for _, run := range got.Runs {
				if run.Absent && !run.Lost {
					t.Errorf("run %d of task %q is absent and not lost", run.Number, run.Task)
				}
				gotRuns = append(gotRuns, simpleRun{Task: run.Task, Number: run.Number, Score: run.Score, Lost: run.Lost})
			}
			for _, run := range want.Runs {
				simple := simpleRun{Task: run.Task, Number: run.Run, Lost: run.Lost}
				if run.Score != nil {
					simple.Score = *run.Score
				}
				wantRuns = append(wantRuns, simple)
			}
			sortRuns(gotRuns)
			sortRuns(wantRuns)
			if !reflect.DeepEqual(gotRuns, wantRuns) {
				t.Errorf("runs =\n  %+v\nwant\n  %+v", gotRuns, wantRuns)
			}
		})
	}
}

func TestInspectReaderDetails(t *testing.T) {
	read := func(t *testing.T, name string) File {
		t.Helper()
		file, err := ReadFile(filepath.Join("testdata", "inspect", name))
		if err != nil {
			t.Fatalf("ReadFile: %v", err)
		}
		return file
	}
	count := func(file File) (lost, absent int) {
		for _, run := range file.Runs {
			if run.Lost {
				lost++
			}
			if run.Absent {
				absent++
			}
		}
		return lost, absent
	}

	t.Run("a log of a complete eval has no notes and names the eval and the model", func(t *testing.T) {
		file := read(t, "epochs.json")
		if len(file.Notes) != 0 {
			t.Errorf("Notes = %q, want none", file.Notes)
		}
		if file.Eval != "probe" || file.Model != "mockllm/model" || file.Scorer != "match" {
			t.Errorf("Eval, Model, Scorer = %q, %q, %q, want probe, mockllm/model, match", file.Eval, file.Model, file.Scorer)
		}
	})
	t.Run("a run with an error of the runner and a score is used, and a note says it", func(t *testing.T) {
		file := read(t, "error-with-score.json")
		if lost, absent := count(file); lost != 0 || absent != 0 {
			t.Errorf("lost, absent = %d, %d, want 0, 0", lost, absent)
		}
		if len(file.Notes) != 1 || !strings.Contains(file.Notes[0], "1 run has an error of the runner and also a score") {
			t.Errorf("Notes = %q, want one note about the 1 run with an error and a score", file.Notes)
		}
	})
	t.Run("the error for a score that is not a number says what the cause can be", func(t *testing.T) {
		for _, name := range []string{"value-nan.json", "value-infinity.json", "excluded.json"} {
			_, err := ReadFile(filepath.Join("testdata", "inspect", name))
			if err == nil || !strings.Contains(err.Error(), "not a number") || !strings.Contains(err.Error(), "inspect log exclude") {
				t.Errorf("%s: error = %v, want an error about a score that is not a number", name, err)
			}
		}
	})
	t.Run("a run with an error of the runner is a lost run that is in the file", func(t *testing.T) {
		file := read(t, "sample-errors.json")
		if lost, absent := count(file); lost != 2 || absent != 0 {
			t.Errorf("lost, absent = %d, %d, want 2, 0", lost, absent)
		}
		if len(file.Notes) != 0 {
			t.Errorf("Notes = %q, want none", file.Notes)
		}
	})
	t.Run("an eval that stopped: the runs that are not in the log are lost runs, and a note says it", func(t *testing.T) {
		file := read(t, "stopped.json")
		if lost, absent := count(file); lost != 5 || absent != 3 {
			t.Errorf("lost, absent = %d, %d, want 5, 3", lost, absent)
		}
		if len(file.Notes) != 1 || !strings.Contains(file.Notes[0], `status "error"`) || !strings.Contains(file.Notes[0], "3 runs") {
			t.Errorf("Notes = %q, want one note with the status and the 3 runs that are not in the log", file.Notes)
		}
	})
	t.Run("with a limit, the samples that the eval did not use are not lost runs", func(t *testing.T) {
		file := read(t, "limit.json")
		if lost, _ := count(file); len(file.Runs) != 3 || lost != 0 {
			t.Errorf("runs, lost = %d, %d, want 3, 0", len(file.Runs), lost)
		}
	})
	t.Run("the error for two scorers names them", func(t *testing.T) {
		_, err := ReadFile(filepath.Join("testdata", "inspect", "two-scorers.json"))
		if err == nil || !strings.Contains(err.Error(), `"includes", "match"`) {
			t.Errorf("error = %v, want an error that names the scorers", err)
		}
	})
	t.Run("the error for a value names the task and the run", func(t *testing.T) {
		_, err := ReadFile(filepath.Join("testdata", "inspect", "value-text.json"))
		if err == nil || !strings.Contains(err.Error(), `task "t01"`) || !strings.Contains(err.Error(), "run 1") {
			t.Errorf("error = %v, want an error that names the task and the run", err)
		}
	})
}

func TestReadFilesInspect(t *testing.T) {
	dir := filepath.Join("testdata", "inspect")
	t.Run("two executions of the same eval give two runs for each task", func(t *testing.T) {
		got, err := ReadFiles([]string{filepath.Join(dir, "execution-1.json"), filepath.Join(dir, "execution-2.json")})
		if err != nil {
			t.Fatalf("ReadFiles: %v", err)
		}
		// The tables of make_logs.py: execution 1 is yes yes no yes, execution 2 is yes no no no.
		want := []Task{
			{ID: "t01", Scores: []float64{1, 1}, Files: 2},
			{ID: "t02", Scores: []float64{1, 0}, Files: 2},
			{ID: "t03", Scores: []float64{0, 0}, Files: 2},
			{ID: "t04", Scores: []float64{1, 0}, Files: 2},
		}
		if !reflect.DeepEqual(got.Tasks, want) {
			t.Errorf("Tasks = %+v, want %+v", got.Tasks, want)
		}
		if len(got.Warnings) != 0 {
			t.Errorf("Warnings = %q, want none", got.Warnings)
		}
	})
	t.Run("a log and a plain file together", func(t *testing.T) {
		plain := writeFile(t, "run2.jsonl", `{"task": "t01", "score": 0}`+"\n"+`{"task": "t02", "score": 1}`+"\n"+
			`{"task": "t03", "score": 1}`+"\n"+`{"task": "t04", "score": 1}`+"\n")
		got, err := ReadFiles([]string{filepath.Join(dir, "execution-1.json"), plain})
		if err != nil {
			t.Fatalf("ReadFiles: %v", err)
		}
		want := []Task{
			{ID: "t01", Scores: []float64{1, 0}, Files: 2},
			{ID: "t02", Scores: []float64{1, 1}, Files: 2},
			{ID: "t03", Scores: []float64{0, 1}, Files: 2},
			{ID: "t04", Scores: []float64{1, 1}, Files: 2},
		}
		if !reflect.DeepEqual(got.Tasks, want) {
			t.Errorf("Tasks = %+v, want %+v", got.Tasks, want)
		}
		if got.Files[0].Format != FormatInspect || got.Files[1].Format != FormatPlain {
			t.Errorf("formats = %q, %q, want inspect, plain", got.Files[0].Format, got.Files[1].Format)
		}
	})
	t.Run("the note of a log that stopped is a warning", func(t *testing.T) {
		got, err := ReadFiles([]string{filepath.Join(dir, "stopped.json")})
		if err != nil {
			t.Fatalf("ReadFiles: %v", err)
		}
		if len(got.Warnings) != 1 || !strings.Contains(got.Warnings[0], "stopped.json") {
			t.Errorf("Warnings = %q, want one warning that names the file", got.Warnings)
		}
	})
	t.Run("the log of an eval that stopped and the log of its retry are an error", func(t *testing.T) {
		// The log of the retry has again the 5 runs that ended in the first log (make_logs.py).
		_, err := ReadFiles([]string{filepath.Join(dir, "retry-1.json"), filepath.Join(dir, "retry-2.json")})
		if err == nil {
			t.Fatal("ReadFiles gave no error")
		}
		for _, want := range []string{"retry-1.json", "retry-2.json", "5 runs", "retry"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error = %q, want it to contain %q", err, want)
			}
		}
	})
	t.Run("the log of the retry alone has no warning", func(t *testing.T) {
		got, err := ReadFiles([]string{filepath.Join(dir, "retry-2.json")})
		if err != nil {
			t.Fatalf("ReadFiles: %v", err)
		}
		if len(got.Warnings) != 0 {
			t.Errorf("Warnings = %q, want none", got.Warnings)
		}
	})
	t.Run("a copy of a log is an error", func(t *testing.T) {
		log, err := os.ReadFile(filepath.Join(dir, "execution-1.json"))
		if err != nil {
			t.Fatal(err)
		}
		// A different tool wrote the copy again, so the bytes are not the same.
		copyOfLog := writeFile(t, "copy.json", string(log)+"\n")
		_, err = ReadFiles([]string{filepath.Join(dir, "execution-1.json"), copyOfLog})
		if err == nil || !strings.Contains(err.Error(), "copy.json") || !strings.Contains(err.Error(), "4 runs") {
			t.Errorf("error = %v, want an error that names copy.json and the 4 runs", err)
		}
	})
	t.Run("logs with different scorers are an error", func(t *testing.T) {
		_, err := ReadFiles([]string{filepath.Join(dir, "some-fail.json"), filepath.Join(dir, "value-types.json")})
		if err == nil || !strings.Contains(err.Error(), "more than one scorer") ||
			!strings.Contains(err.Error(), `"match"`) || !strings.Contains(err.Error(), `"given"`) {
			t.Errorf("error = %v, want an error that names the two scorers", err)
		}
	})
	t.Run("logs of evals with different names are an error", func(t *testing.T) {
		_, err := ReadFiles([]string{filepath.Join(dir, "execution-1.json"), filepath.Join(dir, "other-eval.json")})
		if err == nil || !strings.Contains(err.Error(), "more than one eval") ||
			!strings.Contains(err.Error(), `"probe"`) || !strings.Contains(err.Error(), `"probe-b"`) {
			t.Errorf("error = %v, want an error that names the two evals", err)
		}
	})
	t.Run("logs with different models are an error", func(t *testing.T) {
		_, err := ReadFiles([]string{filepath.Join(dir, "execution-1.json"), filepath.Join(dir, "other-model.json")})
		if err == nil || !strings.Contains(err.Error(), "more than one model") ||
			!strings.Contains(err.Error(), `"mockllm/model"`) || !strings.Contains(err.Error(), `"mockllm/other"`) {
			t.Errorf("error = %v, want an error that names the two models", err)
		}
	})
}

// A log can come from a different person, or it can be damaged. A number in it
// must not stop the program or use all memory. These logs are the real log
// all-pass.json with one changed number, which the test changes here.
func TestInspectReaderRefusesAWrongNumberOfEpochs(t *testing.T) {
	log, err := os.ReadFile(filepath.Join("testdata", "inspect", "all-pass.json"))
	if err != nil {
		t.Fatal(err)
	}
	const field = `"epochs": 1,`
	if strings.Count(string(log), field) != 1 {
		t.Fatalf("all-pass.json does not have the text %s one time", field)
	}
	tests := []struct {
		name   string
		epochs string
		want   string
	}{
		{name: "a negative number", epochs: "-5", want: `"epochs"`},
		{name: "a number that is too large for the memory", epochs: "4000000000", want: "epochs"},
		{name: "more planned runs than agentab accepts", epochs: "900000", want: "not in the file"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			changed := strings.Replace(string(log), field, `"epochs": `+tt.epochs+`,`, 1)
			_, err := ReadFile(writeFile(t, "log.json", changed))
			if err == nil || !strings.Contains(err.Error(), tt.want) || !strings.Contains(err.Error(), "log.json") {
				t.Errorf("error = %v, want an error that names the file and contains %q", err, tt.want)
			}
		})
	}
}

// A log can be damaged, or a different tool can change it. The reader must
// refuse a log that it cannot trust. These logs are the real log some-fail.json
// with one change, which the test makes here.
func TestInspectReaderRefusesAChangedLog(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "inspect", "some-fail.json"))
	if err != nil {
		t.Fatal(err)
	}
	// swap changes one text of the log, which must be in the log one time.
	swap := func(old, with string) func(*testing.T, string) string {
		return func(t *testing.T, log string) string {
			t.Helper()
			if strings.Count(log, old) != 1 {
				t.Fatalf("some-fail.json does not have the text %q one time", old)
			}
			return strings.Replace(log, old, with, 1)
		}
	}
	const (
		start = "{\n  \"version\": 2,\n"
		id    = "  \"samples\": [\n    {\n      \"id\": \"t01\",\n      \"epoch\": 1,\n"
	)
	sample := func(field, old, with string) func(*testing.T, string) string {
		return swap(id, strings.Replace(id, field+": "+old, field+": "+with, 1))
	}
	tests := []struct {
		name   string
		change func(*testing.T, string) string
		want   string
	}{
		{name: "a format version that the reader does not know", change: swap(start, "{\n  \"version\": 3,\n"), want: "format version 3"},
		{name: "a run number (epoch) of 0", change: sample(`"epoch"`, "1", "0"), want: `run 0 (epoch) of task "t01"`},
		{name: "a run number (epoch) below 0", change: sample(`"epoch"`, "1", "-1"), want: `run -1 (epoch) of task "t01"`},
		{name: "a run number (epoch) above the epochs of the eval", change: sample(`"epoch"`, "1", "2000000000"), want: "1 to 1"},
		{name: "an identifier that is true", change: sample(`"id"`, `"t01"`, "true"), want: "identifier"},
		{name: "an identifier that is a number with a fraction", change: sample(`"id"`, `"t01"`, "1.5"), want: "identifier"},
		{name: "an identifier that is a list", change: sample(`"id"`, `"t01"`, `["t01"]`), want: "identifier"},
		{name: "an identifier that is not UTF-8 text", change: sample(`"id"`, `"t01"`, "\"t\xe901\""), want: "not UTF-8"},
		{name: "text after the end of the log", change: func(_ *testing.T, log string) string { return log + "\n{}\n" }, want: "after the end of the log"},
		{name: "a log with no end", change: func(_ *testing.T, log string) string { return strings.TrimSuffix(log, "}") }, want: "cannot read"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ReadFile(writeFile(t, "log.json", tt.change(t, string(raw))))
			if err == nil || !strings.Contains(err.Error(), tt.want) || !strings.Contains(err.Error(), "log.json") {
				t.Errorf("error = %v, want an error that names the file and contains %q", err, tt.want)
			}
		})
	}
}
