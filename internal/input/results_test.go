package input

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// writeFiles writes the files to one temporary folder and returns their paths in the order of names.
func writeFiles(t *testing.T, names []string, contents map[string]string) []string {
	t.Helper()
	dir := t.TempDir()
	paths := make([]string, 0, len(names))
	for _, name := range names {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(contents[name]), 0o600); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, path)
	}
	return paths
}

func TestReadFiles(t *testing.T) {
	tests := []struct {
		name      string
		files     []string
		contents  map[string]string
		wantTasks []Task
		wantFiles []FileInfo // the names are compared without the folder
	}{
		{
			name:  "two files with the same tasks give two runs for each task",
			files: []string{"run1.jsonl", "run2.jsonl"},
			contents: map[string]string{
				"run1.jsonl": `{"task": "b", "score": 1}` + "\n" + `{"task": "a", "score": 0}` + "\n",
				"run2.jsonl": `{"task": "a", "score": 1}` + "\n" + `{"task": "b", "score": 1}` + "\n",
			},
			wantTasks: []Task{
				{ID: "a", Scores: []float64{0, 1}, Files: 2},
				{ID: "b", Scores: []float64{1, 1}, Files: 2},
			},
			wantFiles: []FileInfo{
				{Name: "run1.jsonl", Format: FormatPlain, Runs: 2},
				{Name: "run2.jsonl", Format: FormatPlain, Runs: 2},
			},
		},
		{
			name:  "repeated lines in one file and one more file",
			files: []string{"run1.jsonl", "run2.jsonl"},
			contents: map[string]string{
				"run1.jsonl": `{"task": "a", "score": 1}` + "\n" + `{"task": "a", "score": 0}` + "\n" + `{"task": "a", "score": 0.5}` + "\n",
				"run2.jsonl": `{"task": "a", "score": 1}` + "\n",
			},
			wantTasks: []Task{{ID: "a", Scores: []float64{1, 0, 0.5, 1}, Files: 2}},
			wantFiles: []FileInfo{
				{Name: "run1.jsonl", Format: FormatPlain, Runs: 3},
				{Name: "run2.jsonl", Format: FormatPlain, Runs: 1},
			},
		},
		{
			name:  "files with different sets of tasks",
			files: []string{"run1.jsonl", "run2.jsonl"},
			contents: map[string]string{
				"run1.jsonl": `{"task": "a", "score": 1}` + "\n" + `{"task": "b", "score": 1}` + "\n" + `{"task": "b", "score": 0}` + "\n",
				"run2.jsonl": `{"task": "a", "score": 1}` + "\n" + `{"task": "c", "score": 1}` + "\n",
			},
			wantTasks: []Task{
				{ID: "a", Scores: []float64{1, 1}, Files: 2},
				{ID: "b", Scores: []float64{1, 0}, Files: 1},
				{ID: "c", Scores: []float64{1}, Files: 1},
			},
			wantFiles: []FileInfo{
				{Name: "run1.jsonl", Format: FormatPlain, Runs: 3},
				{Name: "run2.jsonl", Format: FormatPlain, Runs: 2},
			},
		},
		{
			name:  "lost runs and runs that are not in the file",
			files: []string{"run1.jsonl"},
			contents: map[string]string{
				"run1.jsonl": `{"task": "a", "run": 1, "score": 1}` + "\n" + `{"task": "a", "run": 2, "lost": true}` + "\n" +
					`{"task": "b", "run": 2, "score": 0}` + "\n" + `{"task": "c", "run": 1, "lost": true}` + "\n",
			},
			wantTasks: []Task{
				{ID: "a", Scores: []float64{1}, Lost: 1, Files: 1},
				{ID: "b", Scores: []float64{0}, Lost: 1, Absent: 1, Files: 1},
				{ID: "c", Lost: 2, Absent: 1, Files: 1},
			},
			wantFiles: []FileInfo{{Name: "run1.jsonl", Format: FormatPlain, Runs: 6, Lost: 4, Absent: 2}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ReadFiles(writeFiles(t, tt.files, tt.contents))
			if err != nil {
				t.Fatalf("ReadFiles: %v", err)
			}
			if !reflect.DeepEqual(got.Tasks, tt.wantTasks) {
				t.Errorf("Tasks =\n  %+v\nwant\n  %+v", got.Tasks, tt.wantTasks)
			}
			for i := range got.Files {
				got.Files[i].Name = filepath.Base(got.Files[i].Name)
			}
			if !reflect.DeepEqual(got.Files, tt.wantFiles) {
				t.Errorf("Files =\n  %+v\nwant\n  %+v", got.Files, tt.wantFiles)
			}
			if len(got.Warnings) != 0 {
				t.Errorf("Warnings = %q, want none", got.Warnings)
			}
		})
	}
}

func TestReadFilesAgentAndVersion(t *testing.T) {
	line := func(fields string) string { return `{"task": "a", "score": 1` + fields + `}` + "\n" }
	tests := []struct {
		name        string
		run1, run2  string
		wantAgent   string
		wantVersion string
		wantErr     []string // each text must be in the error
	}{
		{name: "no agent and no version", run1: line(""), run2: line("")},
		{name: "the same version in the two files", run1: line(`, "version": "v1"`), run2: line(`, "version": "v1"`), wantVersion: "v1"},
		{name: "a version in one file only", run1: line(""), run2: line(`, "version": "v1", "agent": "refund"`), wantAgent: "refund", wantVersion: "v1"},
		{
			name: "two versions in two files", run1: line(`, "version": "v1"`), run2: line(`, "version": "v2"`),
			wantErr: []string{"more than one version", `"v1" (`, "run1.jsonl", `"v2" (`, "run2.jsonl"},
		},
		{
			name: "two versions in one file", run1: line(`, "version": "v1"`) + line(`, "version": "v2"`), run2: line(""),
			wantErr: []string{"more than one version", `"v1" (`, `"v2" (`, "run1.jsonl"},
		},
		{
			name: "two agents", run1: line(`, "agent": "refund"`), run2: line(`, "agent": "billing"`),
			wantErr: []string{"more than one agent", `"refund" (`, "run1.jsonl", `"billing" (`, "run2.jsonl"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			paths := writeFiles(t, []string{"run1.jsonl", "run2.jsonl"}, map[string]string{"run1.jsonl": tt.run1, "run2.jsonl": tt.run2})
			got, err := ReadFiles(paths)
			if len(tt.wantErr) > 0 {
				if err == nil {
					t.Fatal("ReadFiles gave no error")
				}
				for _, want := range tt.wantErr {
					if !strings.Contains(err.Error(), want) {
						t.Errorf("error = %q, want it to contain %q", err, want)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("ReadFiles: %v", err)
			}
			if got.Agent != tt.wantAgent || got.Version != tt.wantVersion {
				t.Errorf("Agent, Version = %q, %q, want %q, %q", got.Agent, got.Version, tt.wantAgent, tt.wantVersion)
			}
		})
	}
}

func TestReadFilesTheSameFileTwoTimes(t *testing.T) {
	content := `{"task": "a", "score": 1}` + "\n" + `{"task": "b", "score": 0}` + "\n"
	paths := writeFiles(t, []string{"run1.jsonl", "copy.jsonl", "run2.jsonl", "windows.jsonl"}, map[string]string{
		"run1.jsonl": content,
		"copy.jsonl": content,
		"run2.jsonl": `{"task": "a", "score": 0}` + "\n" + `{"task": "b", "score": 0}` + "\n",
		// The same runs as run1.jsonl, written by a different tool: a mark for UTF-8,
		// the line ends of Windows, and a different order of the fields.
		"windows.jsonl": "\xef\xbb\xbf" + `{"score": 1, "task": "a"}` + "\r\n" + `{"score": 0, "task": "b"}` + "\r\n",
	})
	run1, copyOfRun1, run2, windows := paths[0], paths[1], paths[2], paths[3]

	t.Run("the same path two times is an error", func(t *testing.T) {
		_, err := ReadFiles([]string{run1, run2, run1})
		if err == nil || !strings.Contains(err.Error(), "two times") || !strings.Contains(err.Error(), "run1.jsonl") {
			t.Errorf("error = %v, want an error that names run1.jsonl and says two times", err)
		}
	})
	t.Run("the same file with a different spelling of the path is an error", func(t *testing.T) {
		other := filepath.Join(filepath.Dir(run1), ".", "..", filepath.Base(filepath.Dir(run1)), "run1.jsonl")
		_, err := ReadFiles([]string{run1, filepath.Dir(other) + string(filepath.Separator) + "." + string(filepath.Separator) + "run1.jsonl"})
		if err == nil || !strings.Contains(err.Error(), "two times") {
			t.Errorf("error = %v, want an error that says two times", err)
		}
	})
	t.Run("a file with the same runs in a different form gives a warning", func(t *testing.T) {
		got, err := ReadFiles([]string{run1, run2, windows})
		if err != nil {
			t.Fatalf("ReadFiles: %v", err)
		}
		if len(got.Warnings) != 1 || !strings.Contains(got.Warnings[0], "run1.jsonl") ||
			!strings.Contains(got.Warnings[0], "windows.jsonl") || !strings.Contains(got.Warnings[0], "same runs") {
			t.Errorf("Warnings = %q, want one warning that names run1.jsonl and windows.jsonl", got.Warnings)
		}
	})
	t.Run("two files with the same content give a warning and count as runs", func(t *testing.T) {
		got, err := ReadFiles([]string{run1, copyOfRun1, run2})
		if err != nil {
			t.Fatalf("ReadFiles: %v", err)
		}
		if len(got.Warnings) != 1 || !strings.Contains(got.Warnings[0], "run1.jsonl") ||
			!strings.Contains(got.Warnings[0], "copy.jsonl") || !strings.Contains(got.Warnings[0], "same runs") {
			t.Errorf("Warnings = %q, want one warning that names run1.jsonl and copy.jsonl", got.Warnings)
		}
		want := []Task{{ID: "a", Scores: []float64{1, 1, 0}, Files: 3}, {ID: "b", Scores: []float64{0, 0, 0}, Files: 3}}
		if !reflect.DeepEqual(got.Tasks, want) {
			t.Errorf("Tasks = %+v, want %+v", got.Tasks, want)
		}
	})
}

func TestReadFilesErrors(t *testing.T) {
	t.Run("no files", func(t *testing.T) {
		if _, err := ReadFiles(nil); err == nil {
			t.Error("ReadFiles gave no error")
		}
	})
	t.Run("an error in the second file names that file and the line", func(t *testing.T) {
		paths := writeFiles(t, []string{"run1.jsonl", "run2.jsonl"}, map[string]string{
			"run1.jsonl": `{"task": "a", "score": 1}` + "\n",
			"run2.jsonl": `{"task": "a", "score": 1}` + "\n" + `{"task": "a"}` + "\n",
		})
		_, err := ReadFiles(paths)
		if err == nil || !strings.Contains(err.Error(), "run2.jsonl, line 2") {
			t.Errorf("error = %v, want an error that names run2.jsonl, line 2", err)
		}
	})
}
