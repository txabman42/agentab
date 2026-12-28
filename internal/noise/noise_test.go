package noise

import (
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/txabman42/agentab/internal/input"
)

// task makes a task that is in all files.
func task(id string, files, lost int, scores ...float64) input.Task {
	return input.Task{ID: id, Scores: scores, Lost: lost, Files: files}
}

func TestNew(t *testing.T) {
	twoFiles := []input.FileInfo{{Name: "run1.jsonl"}, {Name: "run2.jsonl"}}
	tests := []struct {
		name    string
		results input.Results
		want    Report // Numbers are compared in a different test
	}{
		{
			name: "each task has the same number of runs",
			results: input.Results{Files: twoFiles, Tasks: []input.Task{
				task("a", 2, 0, 1, 0), task("b", 2, 0, 1, 1), task("c", 2, 0, 0, 0),
			}},
			want: Report{Tasks: 3, MinRuns: 2, MaxRuns: 2},
		},
		{
			name: "some tasks have one run and others have more",
			results: input.Results{Files: twoFiles[:1], Tasks: []input.Task{
				task("a", 1, 0, 1, 0, 1), task("b", 1, 0, 1), task("c", 1, 0, 0, 0), task("d", 1, 0, 0),
			}},
			want: Report{Tasks: 2, MinRuns: 2, MaxRuns: 3, OneRun: 2},
		},
		{
			name: "lost runs are counted and are not scores",
			results: input.Results{
				Files: []input.FileInfo{{Name: "run1.jsonl", Runs: 9, Lost: 5, Absent: 1}},
				Tasks: []input.Task{
					task("a", 1, 1, 1, 0),                   // 2 scores and 1 lost run: used
					task("b", 1, 2, 1),                      // 1 score: not used
					{ID: "c", Lost: 2, Absent: 1, Files: 1}, // no score: not used
				},
			},
			want: Report{Tasks: 1, MinRuns: 2, MaxRuns: 2, OneRun: 1, NoScore: 1, LostRuns: 5, AbsentRuns: 1},
		},
		{
			name: "a task that is not in all files is not used",
			results: input.Results{Files: twoFiles, Tasks: []input.Task{
				task("a", 2, 0, 1, 0), task("b", 1, 0, 1, 0), task("c", 1, 0, 1), task("d", 2, 0, 1, 1),
			}},
			want: Report{Tasks: 2, MinRuns: 2, MaxRuns: 2, NotInAllFiles: 2},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := New(tt.results)
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			got.Files, got.Numbers = nil, tt.want.Numbers
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Report =\n  %+v\nwant\n  %+v", got, tt.want)
			}
		})
	}
}

func TestNewNumbers(t *testing.T) {
	// The numbers come from the tasks that are used only: a, b, c, and e.
	// Task d has one run. Its score must not change the mean score.
	//   a: 1 0  b: 1 1  c: 0 0  e: 0 1    mean score (0.5 + 1 + 0 + 0.5) / 4 = 0.5
	//   two runs differ: (1 + 0 + 0 + 1) / 4 = 0.5
	got, err := New(input.Results{Files: []input.FileInfo{{Name: "runs.jsonl"}}, Tasks: []input.Task{
		task("a", 1, 0, 1, 0), task("b", 1, 0, 1, 1), task("c", 1, 0, 0, 0), task("d", 1, 0, 1), task("e", 1, 1, 0, 1),
	}})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if math.Abs(got.Numbers.MeanScore-0.5) > 1e-9 || math.Abs(got.Numbers.RunDifference-0.5) > 1e-9 || got.Numbers.MixedTasks != 2 {
		t.Errorf("MeanScore, RunDifference, MixedTasks = %v, %v, %d, want 0.5, 0.5, 2",
			got.Numbers.MeanScore, got.Numbers.RunDifference, got.Numbers.MixedTasks)
	}
}

func TestNewErrors(t *testing.T) {
	twoFiles := []input.FileInfo{{Name: "run1.jsonl"}, {Name: "run2.jsonl"}}
	tests := []struct {
		name    string
		results input.Results
		want    []string // each text must be in the error
	}{
		{
			name: "one run for each task only",
			results: input.Results{Files: twoFiles[:1], Tasks: []input.Task{
				task("a", 1, 0, 1), task("b", 1, 0, 0),
			}},
			want: []string{"two runs or more for each task", "2 tasks have one run"},
		},
		{
			name: "all runs are lost",
			results: input.Results{Files: twoFiles, Tasks: []input.Task{
				task("a", 2, 2), task("b", 2, 2),
			}},
			want: []string{"two runs or more for each task", "2 tasks have no run with a score"},
		},
		{
			name: "no task is in all files",
			results: input.Results{Files: twoFiles, Tasks: []input.Task{
				task("a", 1, 0, 1, 0), task("b", 1, 0, 1, 1),
			}},
			want: []string{"two runs or more for each task", "2 tasks are not in all files"},
		},
		{
			name: "one task with one run",
			results: input.Results{Files: twoFiles[:1], Tasks: []input.Task{
				task("a", 1, 0, 1),
			}},
			want: []string{"1 task has one run"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := New(tt.results)
			if err == nil {
				t.Fatal("New gave no error")
			}
			for _, want := range tt.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error = %q, want it to contain %q", err, want)
				}
			}
		})
	}
}
