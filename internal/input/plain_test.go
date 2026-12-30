package input

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// writeFile writes content to a new file with the given name in a temporary folder
// and returns the path.
func writeFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestReadFilePlain(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    []Run
	}{
		{
			name: "the example of the design",
			content: `{"task": "refund-017", "score": 1}
{"task": "refund-017", "score": 0}
{"task": "refund-018", "score": 1}
{"task": "refund-019", "lost": true}
`,
			want: []Run{
				{Task: "refund-017", Score: 1, Number: NoNumber},
				{Task: "refund-017", Score: 0, Number: NoNumber},
				{Task: "refund-018", Score: 1, Number: NoNumber},
				{Task: "refund-019", Lost: true, Number: NoNumber},
			},
		},
		{
			name:    "a score between 0 and 1, no line end at the end of the file",
			content: `{"task": "a", "score": 0.25}`,
			want:    []Run{{Task: "a", Score: 0.25, Number: NoNumber}},
		},
		{
			name: "empty lines and Windows line ends are accepted",
			content: "\r\n" + `{"task": "a", "score": 1}` + "\r\n\r\n" +
				`{"task": "b", "score": 0}` + "\r\n   \r\n",
			want: []Run{{Task: "a", Score: 1, Number: NoNumber}, {Task: "b", Score: 0, Number: NoNumber}},
		},
		{
			name:    "the agent and the version",
			content: `{"agent": "spiffe://example.org/refund-agent", "version": "2026-12-01", "task": "a", "score": 1}`,
			want: []Run{{
				Task: "a", Score: 1, Number: NoNumber,
				Agent: "spiffe://example.org/refund-agent", Version: "2026-12-01",
			}},
		},
		{
			name: "a field that agentab does not know is ignored",
			content: `{"task": "a", "score": 1, "cost": 0.12, "notes": {"x": [1, 2]}}
`,
			want: []Run{{Task: "a", Score: 1, Number: NoNumber}},
		},
		{
			name: "lost false and a score that is null with lost true",
			content: `{"task": "a", "score": 1, "lost": false}
{"task": "b", "score": null, "lost": true}
`,
			want: []Run{{Task: "a", Score: 1, Number: NoNumber}, {Task: "b", Lost: true, Number: NoNumber}},
		},
		{
			name: "run numbers",
			content: `{"task": "a", "run": 0, "score": 1}
{"task": "a", "run": 1, "score": 0}
{"task": "b", "run": 1, "score": 1}
{"task": "b", "run": 0, "lost": true}
`,
			want: []Run{
				{Task: "a", Score: 1, Number: 0},
				{Task: "a", Score: 0, Number: 1},
				{Task: "b", Score: 1, Number: 1},
				{Task: "b", Lost: true, Number: 0},
			},
		},
		{
			name: "a run number that one task has and one more task does not have is a lost run",
			content: `{"task": "a", "run": 1, "score": 1}
{"task": "a", "run": 2, "score": 0}
{"task": "b", "run": 2, "score": 1}
`,
			want: []Run{
				{Task: "a", Score: 1, Number: 1},
				{Task: "a", Score: 0, Number: 2},
				{Task: "b", Score: 1, Number: 2},
				{Task: "b", Lost: true, Absent: true, Number: 1},
			},
		},
		{
			name:    "a key two times in a value that agentab does not read is not a key of the line",
			content: `{"task": "a", "score": 1, "notes": {"score": 0, "score": 1}}` + "\n",
			want:    []Run{{Task: "a", Score: 1, Number: NoNumber}},
		},
		{
			name:    "a file that starts with the mark for UTF-8",
			content: "\xef\xbb\xbf" + `{"task": "a", "score": 1}` + "\n",
			want:    []Run{{Task: "a", Score: 1, Number: NoNumber}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeFile(t, "runs.jsonl", tt.content)
			got, err := ReadFile(path)
			if err != nil {
				t.Fatalf("ReadFile: %v", err)
			}
			if got.Name != path || got.Format != FormatPlain {
				t.Errorf("Name, Format = %q, %q, want %q, %q", got.Name, got.Format, path, FormatPlain)
			}
			if !reflect.DeepEqual(got.Runs, tt.want) {
				t.Errorf("Runs =\n  %+v\nwant\n  %+v", got.Runs, tt.want)
			}
		})
	}
}

func TestReadFilePlainErrors(t *testing.T) {
	ok := `{"task": "a", "score": 1}` + "\n"
	tests := []struct {
		name    string
		content string
		want    []string // each text must be in the error
	}{
		{name: "an empty file", content: "", want: []string{"runs.jsonl", "has no runs"}},
		{name: "a file with empty lines only", content: "\n  \n", want: []string{"runs.jsonl", "has no runs"}},
		{name: "a line that is not JSON", content: ok + `{"task": "b", "score": }` + "\n", want: []string{"runs.jsonl, line 2", "not a JSON object"}},
		{name: "a line that is a JSON list", content: ok + ok + `[1, 2]` + "\n", want: []string{"runs.jsonl, line 3", "not a JSON object"}},
		{name: "two JSON objects on one line", content: ok + `{"task": "b", "score": 1} {"task": "c", "score": 1}` + "\n", want: []string{"line 2", "after the JSON object"}},
		{name: "text after the JSON object", content: `{"task": "a", "score": 1}} {"task": "b", "score": 0}` + "\n" + ok, want: []string{"line 1", "after the JSON object"}},
		{name: "a line that is not UTF-8 text", content: ok + "{\"task\": \"r\xe9sum\xe9\", \"score\": 1}\n", want: []string{"runs.jsonl, line 2", "not UTF-8"}},
		// A key two times: one JSON reader takes the first value and one more takes the last.
		{name: "a score two times", content: ok + `{"task": "b", "score": 1, "score": 0}` + "\n", want: []string{"runs.jsonl, line 2", `"score"`, "two times"}},
		{name: "a score two times with the same value", content: `{"task": "a", "score": 1, "score": 1}` + "\n", want: []string{"line 1", `"score"`, "two times"}},
		{name: "a task two times", content: `{"task": "a", "score": 1, "task": "b"}` + "\n", want: []string{"line 1", `"task"`, "two times"}},
		{name: "lost two times", content: `{"task": "a", "lost": true, "lost": false, "score": 1}` + "\n", want: []string{"line 1", `"lost"`, "two times"}},
		{name: "a run number two times", content: `{"task": "a", "run": 1, "run": 2, "score": 1}` + "\n", want: []string{"line 1", `"run"`, "two times"}},
		{name: "a field that agentab does not read, two times", content: `{"task": "a", "score": 1, "cost": 1, "cost": 2}` + "\n", want: []string{"line 1", `"cost"`, "two times"}},
		{name: "the same key with a different notation", content: `{"task": "a", "score": 1, "\u0073core": 0}` + "\n", want: []string{"line 1", `"score"`, "two times"}},
		{name: "a key three times", content: `{"task": "a", "score": 1, "score": 0, "score": 1}` + "\n", want: []string{"line 1", `"score"`, "two times"}},
		{name: "no task", content: ok + `{"score": 1}` + "\n", want: []string{"line 2", `"task"`, "missing"}},
		{name: "a task that is a number", content: `{"task": 17, "score": 1}` + "\n", want: []string{"line 1", `"task"`, "text"}},
		{name: "a task that is empty", content: `{"task": "", "score": 1}` + "\n", want: []string{"line 1", `"task"`, "empty"}},
		{name: "no score and not lost", content: ok + "\n" + `{"task": "b"}` + "\n", want: []string{"line 3", `"score"`, "missing"}},
		{name: "a score that is a text", content: `{"task": "a", "score": "1"}` + "\n", want: []string{"line 1", `"score"`, "number"}},
		{name: "a score that is true", content: `{"task": "a", "score": true}` + "\n", want: []string{"line 1", `"score"`, "number"}},
		{name: "a score above 1", content: `{"task": "a", "score": 37}` + "\n", want: []string{"line 1", `"score"`, "from 0 to 1"}},
		{name: "a score below 0", content: `{"task": "a", "score": -0.5}` + "\n", want: []string{"line 1", `"score"`, "from 0 to 1"}},
		{name: "a score that is too large for a number", content: `{"task": "a", "score": 1e999}` + "\n", want: []string{"line 1", `"score"`, "number"}},
		{name: "a score that is null and not lost", content: `{"task": "a", "score": null}` + "\n", want: []string{"line 1", `"score"`, "missing"}},
		{name: "lost that is not true or false", content: `{"task": "a", "lost": "yes"}` + "\n", want: []string{"line 1", `"lost"`, "true or false"}},
		{name: "a score and lost", content: `{"task": "a", "score": 0, "lost": true}` + "\n", want: []string{"line 1", `"score"`, `"lost"`}},
		{name: "a run number with a fraction", content: `{"task": "a", "run": 1.5, "score": 1}` + "\n", want: []string{"line 1", `"run"`, "whole number"}},
		{name: "a run number below 0", content: `{"task": "a", "run": -1, "score": 1}` + "\n", want: []string{"line 1", `"run"`, "whole number"}},
		{name: "a run number that is a text", content: `{"task": "a", "run": "1", "score": 1}` + "\n", want: []string{"line 1", `"run"`, "whole number"}},
		{name: "a run number on some lines only", content: `{"task": "a", "run": 1, "score": 1}` + "\n" + ok, want: []string{"line 2", `"run"`, "all lines"}},
		{name: "a run number after lines with none", content: ok + `{"task": "a", "run": 1, "score": 1}` + "\n", want: []string{"line 2", `"run"`, "all lines"}},
		{name: "the same run of a task two times", content: `{"task": "a", "run": 1, "score": 1}` + "\n" + `{"task": "b", "run": 1, "score": 1}` + "\n" + `{"task": "a", "run": 1, "score": 0}` + "\n", want: []string{"line 3", "run 1", `task "a"`, "line 1"}},
		{name: "an agent that is not a text", content: `{"task": "a", "score": 1, "agent": 5}` + "\n", want: []string{"line 1", `"agent"`, "text"}},
		{name: "a version that is not a text", content: `{"task": "a", "score": 1, "version": 2}` + "\n", want: []string{"line 1", `"version"`, "text"}},
		{name: "text that is not JSON", content: "task,score\na,1\n", want: []string{"runs.jsonl", "does not start with a JSON object"}},
		{name: "a JSON file of a different tool", content: "{\n  \"results\": [],\n  \"config\": {}\n}\n", want: []string{"runs.jsonl", "format", "not known"}},
		{name: "UTF-16 text", content: "\xff\xfe{\x00\"\x00", want: []string{"runs.jsonl", "UTF-16", "UTF-8"}},
		{name: "a file that starts as a zip archive", content: "PK\x03\x04rest of a zip archive", want: []string{"runs.jsonl", "zip archive"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeFile(t, "runs.jsonl", tt.content)
			_, err := ReadFile(path)
			if err == nil {
				t.Fatal("ReadFile gave no error")
			}
			for _, want := range tt.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error = %q, want it to contain %q", err, want)
				}
			}
		})
	}
}

func TestReadFileThatDoesNotExist(t *testing.T) {
	_, err := ReadFile(filepath.Join(t.TempDir(), "nothing.jsonl"))
	if err == nil || !strings.Contains(err.Error(), "nothing.jsonl") {
		t.Errorf("error = %v, want an error that names the file", err)
	}
}

// A user can use "run" for the number of the line by mistake. Then each task
// lacks almost all run numbers, and the number of runs that are not in the file
// grows with the square of the number of lines. agentab must stop with an error
// and must not use all memory.
func TestReadFileRunNumbersThatAreNotRunNumbers(t *testing.T) {
	var content strings.Builder
	for i := range 2000 {
		fmt.Fprintf(&content, `{"task": "t%d", "run": %d, "score": 1}`+"\n", i, i)
	}
	_, err := ReadFile(writeFile(t, "runs.jsonl", content.String()))
	if err == nil {
		t.Fatal("ReadFile gave no error")
	}
	for _, want := range []string{"runs.jsonl", "2000 tasks", "2000 different run numbers", `"run"`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error = %q, want it to contain %q", err, want)
		}
	}
}

// A plain line is short. A line with no end must not use all memory.
func TestReadFileLineThatIsTooLong(t *testing.T) {
	content := `{"task": "a", "score": 1}` + "\n" + `{"task": "b", "notes": "` + strings.Repeat("x", 2<<20) + `", "score": 1}` + "\n"
	_, err := ReadFile(writeFile(t, "runs.jsonl", content))
	if err == nil || !strings.Contains(err.Error(), "runs.jsonl, line 2") || !strings.Contains(err.Error(), "longer than") {
		t.Errorf("error = %v, want an error that names runs.jsonl, line 2 and says that the line is too long", err)
	}
}
