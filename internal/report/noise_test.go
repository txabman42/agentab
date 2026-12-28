package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"unicode"

	"github.com/txabman42/agentab/internal/input"
	"github.com/txabman42/agentab/internal/noise"
	"github.com/txabman42/agentab/internal/stats"
)

// The golden files in cmd/agentab/testdata/noise are the test of the full
// output. This test covers the words for cases that those files do not have.
func TestNoiseTextWords(t *testing.T) {
	enough := stats.Noise{PassFail: true, Enough: true, Exact: true, MixedTasks: 3}
	tests := []struct {
		name    string
		report  noise.Report
		want    []string
		wantNot []string
	}{
		{
			name: "a share that is small and not 0 is not written as 0%",
			report: noise.Report{Tasks: 1000, MinRuns: 2, MaxRuns: 2, Numbers: stats.Noise{
				PassFail: true, Enough: true, Exact: true, MixedTasks: 3, RunDifference: 0.003, Share3: 0.004,
			}},
			want:    []string{"two runs differ on less than 1% of the tasks", "less than 1% of the tasks pass in some runs", "3 points or more in less than 1% of the cases"},
			wantNot: []string{" 0%"},
		},
		{
			name: "a share that is large and not 1 is not written as 100%",
			report: noise.Report{Tasks: 3, MinRuns: 2, MaxRuns: 2, Numbers: stats.Noise{
				PassFail: true, Enough: true, Exact: true, MixedTasks: 3, RunDifference: 0.999, Share3: 0.9951,
			}},
			want:    []string{"two runs differ on more than 99% of the tasks", "3 points or more in more than 99% of the cases", "100% of the tasks pass in some runs"},
			wantNot: []string{"in 100% of the cases"},
		},
		{
			name:   "one lost run that is in its file",
			report: noise.Report{Tasks: 3, MinRuns: 2, MaxRuns: 2, LostRuns: 1, Numbers: enough},
			want:   []string{"lost runs    1 run has no score and is not used\n", "2 runs with a score for each task"},
		},
		{
			name:   "one lost run that is not in its file",
			report: noise.Report{Tasks: 3, MinRuns: 2, MaxRuns: 2, LostRuns: 1, AbsentRuns: 1, Numbers: enough},
			want:   []string{"1 run has no score and is not used (it is not in its file)\n"},
		},
		{
			name:   "lost runs that are not in their file",
			report: noise.Report{Tasks: 3, MinRuns: 2, MaxRuns: 2, LostRuns: 5, AbsentRuns: 2, Numbers: enough},
			want:   []string{"5 runs have no score and are not used (2 of them are not in their file)\n"},
		},
		{
			name:    "no lost runs",
			report:  noise.Report{Tasks: 3, MinRuns: 2, MaxRuns: 4, Numbers: enough},
			want:    []string{"tasks        3, 2 to 4 runs for each task\n"},
			wantNot: []string{"lost runs", "not used"},
		},
		{
			name:   "one task with different scores",
			report: noise.Report{Tasks: 5, MinRuns: 2, MaxRuns: 2, Numbers: stats.Noise{PassFail: true, MixedTasks: 1}},
			want:   []string{"Only 1 task has different scores between runs."},
		},
		{
			name:   "a size of one point",
			report: noise.Report{Tasks: 100, MinRuns: 2, MaxRuns: 2, Numbers: stats.Noise{PassFail: true, Enough: true, Exact: true, MixedTasks: 3, Size95: 0.01}},
			want:   []string{"95% of the differences are 1.0 point or less"},
		},
		{
			// With very few tasks, the formula gives more than 100 points. A mean score cannot change by more.
			name: "a smallest change above 100 points is not written as a number",
			report: noise.Report{Tasks: 3, MinRuns: 2, MaxRuns: 2, Numbers: stats.Noise{
				PassFail: true, Enough: true, Exact: true, MixedTasks: 3, SmallestChange: 1.144, SmallestChange2x: 0.809,
			}},
			want:    []string{"more than 100 points (no change is that large) with the runs in these files\n", "80.9 points with two times the runs\n"},
			wantNot: []string{"114.4"},
		},
		{
			name:   "a word that is longer than a line stays on one line",
			report: noise.Report{Tasks: 3, MinRuns: 2, MaxRuns: 2, Numbers: enough, Warnings: []string{"see " + strings.Repeat("x", 100) + " now"}},
			want:   []string{"  warning      see\n               " + strings.Repeat("x", 100) + "\n               now\n"},
		},
	}
	tests = append(tests, struct {
		name    string
		report  noise.Report
		want    []string
		wantNot []string
	}{
		// A result file can come from a different person. Its text must not control the terminal.
		name: "control characters from a file are written in their escaped form",
		report: noise.Report{
			Tasks: 3, MinRuns: 2, MaxRuns: 2, Numbers: enough,
			Agent: "refund\x1b[31m", Version: "v1\r\nfake line\x07", Warnings: []string{"file\x1b]0;title\x07.jsonl has a note\u202e"},
		},
		want:    []string{`agent        refund\x1b[31m`, `version      v1\r\nfake line\a`, `file\x1b]0;title\a.jsonl has a note\u202e`},
		wantNot: []string{"\x1b", "\r", "\x07", "\u202e", "\nfake"},
	})
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := NoiseText(&out, tt.report); err != nil {
				t.Fatal(err)
			}
			for _, want := range tt.want {
				if !strings.Contains(out.String(), want) {
					t.Errorf("the text does not contain %q:\n%s", want, out.String())
				}
			}
			for _, wantNot := range tt.wantNot {
				if strings.Contains(out.String(), wantNot) {
					t.Errorf("the text contains %q:\n%s", wantNot, out.String())
				}
			}
		})
	}
}

// The JSON output can go to a terminal. Text from a result file must not control
// the terminal there, and a program must still read the same text from the JSON.
func TestNoiseJSONHasNoControlCharacters(t *testing.T) {
	report := noise.Report{
		Tasks: 3, MinRuns: 2, MaxRuns: 2,
		Agent: "refund\x1b[31m", Version: "v1\u009b31m\\", Warnings: []string{"a note\u202e"},
		Files: []input.FileInfo{{Name: "runs\U000e0001.jsonl"}},
	}
	var out bytes.Buffer
	if err := NoiseJSON(&out, report); err != nil {
		t.Fatal(err)
	}
	for _, r := range out.String() {
		if r != '\n' && !unicode.IsPrint(r) {
			t.Errorf("the JSON output has the character %U, which is not printable:\n%q", r, out.String())
		}
	}
	var got struct {
		Agent    string   `json:"agent"`
		Version  string   `json:"version"`
		Warnings []string `json:"warnings"`
		Files    []struct {
			Name string `json:"name"`
		} `json:"files"`
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("the output is not JSON: %v\n%s", err, out.String())
	}
	if got.Agent != report.Agent || got.Version != report.Version || len(got.Warnings) != 1 || got.Warnings[0] != report.Warnings[0] ||
		len(got.Files) != 1 || got.Files[0].Name != report.Files[0].Name {
		t.Errorf("a program reads %+v from the JSON, want the text of the report", got)
	}
}
