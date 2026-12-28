// Package report writes the results of agentab as text for a person and as JSON
// for a program. It has no statistics.
package report

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"

	"github.com/txabman42/agentab/internal/noise"
)

// label is the width of the column of labels in the text output.
const label = 13

// textWidth is the largest number of characters in a line of a note or a warning.
const textWidth = 72

// NoiseText writes the noise report as text for a person.
func NoiseText(w io.Writer, r noise.Report) error {
	var b strings.Builder
	line := func(name, text string) {
		fmt.Fprintf(&b, "  %-*s%s\n", label, name, Printable(text))
	}
	b.WriteString("\n")
	if r.Agent != "" {
		line("agent", r.Agent)
	}
	if r.Version != "" {
		line("version", r.Version)
	}
	line("tasks", fmt.Sprintf("%d, %s", r.Tasks, runsText(r)))
	if notUsed := r.NotUsed(); len(notUsed) > 0 {
		line("not used", strings.Join(notUsed, ", "))
	}
	if r.LostRuns > 0 {
		line("lost runs", lostText(r))
	}
	n := r.Numbers
	if n.PassFail {
		line("pass rate", fmt.Sprintf("%.1f%%", 100*n.MeanScore))
		line("noise", fmt.Sprintf("two runs differ on %s of the tasks", percent(n.RunDifference)))
		line("", fmt.Sprintf("%s of the tasks pass in some runs and fail in others", percent(mixedShare(r))))
	} else {
		line("mean score", fmt.Sprintf("%.3f", n.MeanScore))
		line("noise", fmt.Sprintf("two runs of a task differ by %s on average", points(n.RunDifference)))
		line("", fmt.Sprintf("%s of the tasks have different scores between their runs", percent(mixedShare(r))))
	}
	if n.Enough {
		method := ""
		if !n.Exact {
			method = " (normal approximation)"
		}
		fmt.Fprintf(&b, "  one run against one run, with no change at all%s\n", method)
		line("", fmt.Sprintf("a difference of 3 points or more in %s of the cases", percent(n.Share3)))
		line("", fmt.Sprintf("95%% of the differences are %s or less", points(n.Size95)))
		b.WriteString("  the smallest change that a comparison on these tasks could show, in the best case\n")
		line("", fmt.Sprintf("%s with the runs in these files", change(n.SmallestChange)))
		line("", fmt.Sprintf("%s with two times the runs", change(n.SmallestChange2x)))
	}
	paragraph := func(name, text string) {
		for _, part := range wrap(text, textWidth) {
			line(name, part)
			name = ""
		}
	}
	if notes := notes(r); len(notes) > 0 {
		paragraph("note", strings.Join(notes, " "))
	}
	for _, warning := range r.Warnings {
		paragraph("warning", warning)
	}
	b.WriteString("\n")
	_, err := io.WriteString(w, b.String())
	return err
}

// runsText says how many runs with a score the tasks have.
func runsText(r noise.Report) string {
	what := "runs for each task"
	if r.LostRuns > 0 {
		what = "runs with a score for each task"
	}
	if r.MinRuns == r.MaxRuns {
		return fmt.Sprintf("%d %s", r.MinRuns, what)
	}
	return fmt.Sprintf("%d to %d %s", r.MinRuns, r.MaxRuns, what)
}

// lostText says how many runs have no score.
func lostText(r noise.Report) string {
	text := fmt.Sprintf("%d runs have no score and are not used", r.LostRuns)
	if r.LostRuns == 1 {
		text = "1 run has no score and is not used"
	}
	switch {
	case r.AbsentRuns == 1 && r.LostRuns == 1:
		text += " (it is not in its file)"
	case r.AbsentRuns == 1:
		text += " (1 of them is not in its file)"
	case r.AbsentRuns > 1:
		text += fmt.Sprintf(" (%d of them are not in their file)", r.AbsentRuns)
	}
	return text
}

// Printable returns text with each character that is not printable in its
// escaped form. Text from a result file (the agent, the version, a name) can
// come from a different person, and it must not control the terminal.
func Printable(text string) string {
	if strings.IndexFunc(text, notPrintable) < 0 {
		return text
	}
	var b strings.Builder
	for _, r := range text {
		if notPrintable(r) {
			quoted := strconv.QuoteRune(r)
			b.WriteString(quoted[1 : len(quoted)-1])
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func notPrintable(r rune) bool {
	return !unicode.IsPrint(r)
}

// wrap divides text into lines of not more than width characters. It divides
// only at a space, so a word that is longer than width stays on one line.
func wrap(text string, width int) []string {
	var lines []string
	current := ""
	for _, word := range strings.Fields(text) {
		switch {
		case current == "":
			current = word
		case len(current)+1+len(word) <= width:
			current += " " + word
		default:
			lines = append(lines, current)
			current = word
		}
	}
	return append(lines, current)
}

// notes gives the sentences that say why a number is not in the report.
func notes(r noise.Report) []string {
	n := r.Numbers
	switch {
	case n.Enough:
		return nil
	case n.MixedTasks == 0:
		return []string{
			"No task has different scores between its runs, so these data show no noise.",
			"This does not mean that the agent has no noise: with few runs for each task, a task that changes its result in few runs can look stable.",
			"agentab cannot give the size of the noise from these data.",
			"Use more runs for each task, or more tasks.",
		}
	}
	tasks := "Only 1 task has"
	if n.MixedTasks > 1 {
		tasks = fmt.Sprintf("Only %d tasks have", n.MixedTasks)
	}
	return []string{
		tasks + " different scores between runs. That is too few to give the size of the noise.",
		"Use more runs for each task, or more tasks.",
	}
}

// mixedShare is the share of the tasks that do not have the same score in all runs.
func mixedShare(r noise.Report) float64 {
	return float64(r.Numbers.MixedTasks) / float64(r.Tasks)
}

// percent writes a share as a whole percentage. A share that is not 0 is not
// written as 0%, and a share that is not 1 is not written as 100%.
func percent(share float64) string {
	switch {
	case share > 0 && share < 0.005:
		return "less than 1%"
	case share < 1 && share >= 0.995:
		return "more than 99%"
	}
	return fmt.Sprintf("%.0f%%", 100*share)
}

// points writes a difference of scores in points, with one decimal place.
func points(x float64) string {
	if text := fmt.Sprintf("%.1f", 100*x); text != "1.0" {
		return text + " points"
	}
	return "1.0 point"
}

// change writes the smallest change that a comparison could show. With very few
// tasks, the calculation gives more than 100 points, and a mean score cannot
// change by more than 100 points.
func change(x float64) string {
	if x > 1 {
		return "more than 100 points (no change is that large)"
	}
	return points(x)
}

// The types below are the JSON output of the noise report. The names of the
// fields are part of the interface. All numbers are in the unit of the score
// (0.03 is 3 points), and are rounded to 6 decimal places.

type noiseJSON struct {
	Report         string        `json:"report"`
	Agent          string        `json:"agent"`
	Version        string        `json:"version"`
	Files          []fileJSON    `json:"files"`
	Tasks          tasksJSON     `json:"tasks"`
	Runs           runsJSON      `json:"runs"`
	PassFail       bool          `json:"scores_are_pass_fail"`
	MeanScore      float64       `json:"mean_score"`
	TwoRuns        twoRunsJSON   `json:"two_runs_of_a_task"`
	Enough         bool          `json:"enough_variation"`
	OneRun         *oneRunJSON   `json:"one_run_against_one_run"`
	SmallestChange *smallestJSON `json:"smallest_change"`
	Notes          []string      `json:"notes"`
	Warnings       []string      `json:"warnings"`
}

type fileJSON struct {
	Name   string `json:"name"`
	Format string `json:"format"`
	Runs   int    `json:"runs"`
	Lost   int    `json:"lost_runs"`
	Absent int    `json:"lost_runs_not_in_file"`
}

type tasksJSON struct {
	Used          int `json:"used"`
	OneRun        int `json:"not_used_one_run_with_a_score"`
	NoScore       int `json:"not_used_no_run_with_a_score"`
	NotInAllFiles int `json:"not_used_not_in_all_files"`
}

type runsJSON struct {
	Min    int `json:"min_for_each_task"`
	Max    int `json:"max_for_each_task"`
	Lost   int `json:"lost"`
	Absent int `json:"lost_not_in_file"`
}

type twoRunsJSON struct {
	MeanDifference float64 `json:"mean_difference"`
	MixedTasks     int     `json:"tasks_with_different_scores"`
}

type oneRunJSON struct {
	Method string  `json:"method"`
	Share3 float64 `json:"share_3_points_or_more"`
	Size95 float64 `json:"size_95"`
}

type smallestJSON struct {
	Runs    float64 `json:"runs_in_files"`
	TwoRuns float64 `json:"two_times_the_runs"`
}

// NoiseJSON writes the noise report as JSON for a program.
func NoiseJSON(w io.Writer, r noise.Report) error {
	n := r.Numbers
	out := noiseJSON{
		Report:  "noise",
		Agent:   r.Agent,
		Version: r.Version,
		Files:   make([]fileJSON, 0, len(r.Files)),
		Tasks:   tasksJSON{Used: r.Tasks, OneRun: r.OneRun, NoScore: r.NoScore, NotInAllFiles: r.NotInAllFiles},
		Runs:    runsJSON{Min: r.MinRuns, Max: r.MaxRuns, Lost: r.LostRuns, Absent: r.AbsentRuns},

		PassFail:  n.PassFail,
		MeanScore: round6(n.MeanScore),
		TwoRuns:   twoRunsJSON{MeanDifference: round6(n.RunDifference), MixedTasks: n.MixedTasks},
		Enough:    n.Enough,
		Notes:     append([]string{}, notes(r)...),
		Warnings:  append([]string{}, r.Warnings...),
	}
	for _, f := range r.Files {
		out.Files = append(out.Files, fileJSON{Name: f.Name, Format: f.Format, Runs: f.Runs, Lost: f.Lost, Absent: f.Absent})
	}
	if n.Enough {
		method := "exact"
		if !n.Exact {
			method = "normal approximation"
		}
		out.OneRun = &oneRunJSON{Method: method, Share3: round6(n.Share3), Size95: round6(n.Size95)}
		out.SmallestChange = &smallestJSON{Runs: round6(n.SmallestChange), TwoRuns: round6(n.SmallestChange2x)}
	}
	var text bytes.Buffer
	enc := json.NewEncoder(&text)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(out); err != nil {
		return err
	}
	_, err := io.WriteString(w, escapeJSON(text.String()))
	return err
}

// escapeJSON returns JSON text with each character that is not printable in the
// form \uXXXX. The encoder does this only for the characters below U+0020, and
// text from a result file must not control the terminal. A program reads the
// same text from the two forms. The line ends of the JSON text stay.
func escapeJSON(text string) string {
	escape := func(r rune) bool { return r != '\n' && notPrintable(r) }
	if strings.IndexFunc(text, escape) < 0 {
		return text
	}
	var b strings.Builder
	for _, r := range text {
		switch {
		case !escape(r):
			b.WriteRune(r)
		case r > 0xffff:
			high, low := utf16.EncodeRune(r)
			fmt.Fprintf(&b, `\u%04x\u%04x`, high, low)
		default:
			fmt.Fprintf(&b, `\u%04x`, r)
		}
	}
	return b.String()
}

// round6 rounds x to 6 decimal places.
func round6(x float64) float64 {
	return math.Round(x*1e6) / 1e6
}
