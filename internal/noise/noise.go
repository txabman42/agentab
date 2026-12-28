// Package noise makes the noise report of one version: which tasks it uses,
// what it does not use, and the noise numbers.
package noise

import (
	"fmt"
	"strings"

	"github.com/txabman42/agentab/internal/input"
	"github.com/txabman42/agentab/internal/stats"
)

// Report is the noise report of one version.
type Report struct {
	// Files, Agent, Version, and Warnings come from the input.
	Files    []input.FileInfo
	Agent    string
	Version  string
	Warnings []string

	// Tasks is the number of tasks that the numbers use: the tasks that are in
	// all files and have two runs or more with a score.
	Tasks int
	// MinRuns and MaxRuns are the smallest and the largest number of runs with a
	// score of one of these tasks.
	MinRuns, MaxRuns int

	// The tasks that the numbers do not use. Each task is in one count only.
	NotInAllFiles int // the task is not in all files
	NoScore       int // the task is in all files and has no run with a score
	OneRun        int // the task is in all files and has one run with a score

	// LostRuns is the number of runs with no score, of all tasks.
	// AbsentRuns is the number of these that are not in their file.
	LostRuns, AbsentRuns int

	// Numbers are the noise numbers of the tasks that are used.
	Numbers stats.Noise
}

// New makes the noise report from the results of one version.
// It gives an error when no task has two runs with a score.
func New(results input.Results) (Report, error) {
	report := Report{
		Files:    results.Files,
		Agent:    results.Agent,
		Version:  results.Version,
		Warnings: results.Warnings,
	}
	scores := make([][]float64, 0, len(results.Tasks))
	for _, task := range results.Tasks {
		report.LostRuns += task.Lost
		report.AbsentRuns += task.Absent
		switch {
		case task.Files < len(results.Files):
			report.NotInAllFiles++
		case len(task.Scores) == 0:
			report.NoScore++
		case len(task.Scores) == 1:
			report.OneRun++
		default:
			scores = append(scores, task.Scores)
			if report.Tasks == 0 || len(task.Scores) < report.MinRuns {
				report.MinRuns = len(task.Scores)
			}
			report.MaxRuns = max(report.MaxRuns, len(task.Scores))
			report.Tasks++
		}
	}
	if report.Tasks == 0 {
		return Report{}, fmt.Errorf("no task has two runs with a score (%s). "+
			"The noise needs two runs or more for each task. Give the files of two executions or more "+
			"of the same tasks, or one file with two runs or more for each task", strings.Join(report.NotUsed(), ", "))
	}
	report.Numbers = stats.NewNoise(scores)
	return report, nil
}

// NotUsed says in words which tasks the numbers do not use and why.
// It has one entry for each reason that applies.
func (r Report) NotUsed() []string {
	var out []string
	add := func(n int, one, many string) {
		switch {
		case n == 1:
			out = append(out, "1 task "+one)
		case n > 1:
			out = append(out, fmt.Sprintf("%d tasks %s", n, many))
		}
	}
	add(r.OneRun, "has one run with a score", "have one run with a score")
	add(r.NoScore, "has no run with a score", "have no run with a score")
	add(r.NotInAllFiles, "is not in all files", "are not in all files")
	return out
}
