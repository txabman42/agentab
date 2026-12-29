package report

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strings"

	"github.com/txabman42/agentab/internal/compare"
)

// CompareText writes the comparison as text for a person.
func CompareText(w io.Writer, r compare.Report) error {
	var b strings.Builder
	line := func(name, text string) {
		fmt.Fprintf(&b, "  %-*s%s\n", label, name, Printable(text))
	}
	paragraph := func(name, text string) {
		for _, part := range wrap(text, textWidth) {
			line(name, part)
			name = ""
		}
	}
	other := otherName(r)
	d := r.Difference

	b.WriteString("\n")
	verdict := string(r.Verdict)
	switch {
	case r.Verdict == compare.NotDifferent:
		verdict += fmt.Sprintf(" (any difference is smaller than the margin of %s)", points(r.Margin))
	case r.Control != nil && r.Verdict != compare.NotKnown:
		verdict += " (the candidate against the control)"
	}
	line("verdict", verdict)
	if r.Verdict == compare.NotKnown {
		paragraph("cause", causeText(r))
	}
	line("difference", fmt.Sprintf("%s   (95%% interval: %s to %s)", signedPoints(d.Mean), signed(d.Low), signed(d.High)))
	score, format := "mean score", func(x float64) string { return fmt.Sprintf("%.3f", x) }
	if r.PassFail {
		score, format = "pass rate", func(x float64) string { return fmt.Sprintf("%.1f%%", 100*x) }
	}
	otherSide := r.Baseline
	if r.Control != nil {
		otherSide = *r.Control
		line(score, fmt.Sprintf("%s -> %s (the control -> the candidate)", format(d.BaselineMean), format(d.CandidateMean)))
		line("", fmt.Sprintf("%s for the baseline in its own runs", format(r.Baseline.MeanScore)))
	} else {
		line(score, fmt.Sprintf("%s -> %s", format(d.BaselineMean), format(d.CandidateMean)))
	}
	if r.Margin > 0 {
		line("margin", points(r.Margin))
	}
	sideLine := func(name string, s compare.Side) {
		switch {
		case s.Version != "" && s.Agent != "":
			line(name, fmt.Sprintf("version %s of the agent %s", s.Version, s.Agent))
		case s.Version != "":
			line(name, "version "+s.Version)
		case s.Agent != "":
			line(name, "the agent "+s.Agent)
		}
	}
	sideLine("baseline", r.Baseline)
	sideLine("candidate", r.Candidate)
	if r.Control != nil {
		sideLine("control", *r.Control)
	}
	paragraph("tasks", fmt.Sprintf("%d shared by the %s and the candidate, %s", d.Tasks, other, compareRuns(otherSide, r.Candidate, other)))
	if notUsed := r.NotUsed(); len(notUsed) > 0 {
		paragraph("not used", strings.Join(notUsed, ", "))
	}
	if lost := lostLines(r, other); len(lost) > 0 {
		name := "lost runs"
		for _, text := range lost {
			line(name, text)
			name = ""
		}
	}
	if noise := noiseLine(r, otherSide, other); noise != "" {
		paragraph("noise", noise)
	}
	if r.Drift != nil {
		line("drift", fmt.Sprintf("%s   (95%% interval: %s to %s)", signedPoints(r.Drift.Mean), signed(r.Drift.Low), signed(r.Drift.High)))
		paragraph("", fmt.Sprintf("the control against the baseline on %d tasks: the same version at two different times", r.Drift.Tasks))
	}
	paragraph("quality", qualityText(r.Quality, otherSide.NoiseTasks > 0 && r.Candidate.NoiseTasks > 0))
	if r.Next != nil {
		name := "missing"
		for _, text := range nextLines(r) {
			for _, part := range wrap(text, textWidth) {
				line(name, part)
				name = ""
			}
		}
	}
	paragraph("note", "The verdict and the interval are for the kind of work that the tasks are a sample of, not only for the tasks in the files.")
	for _, warning := range r.Warnings {
		paragraph("warning", warning)
	}
	b.WriteString("\n")
	_, err := io.WriteString(w, b.String())
	return err
}

// otherName is the name of the version that the candidate is compared with.
func otherName(r compare.Report) string {
	if r.Control != nil {
		return "control"
	}
	return "baseline"
}

// causeText says in words why the verdict is "not known".
func causeText(r compare.Report) string {
	switch r.Cause {
	case compare.CauseSameRuns:
		return fmt.Sprintf("The %s and the candidate have the same runs. This is not a comparison of two versions.", r.SameRunsAs)
	case compare.CauseFewTasks:
		tasks := "1 task is"
		if r.Difference.Tasks != 1 {
			tasks = fmt.Sprintf("%d tasks are", r.Difference.Tasks)
		}
		return fmt.Sprintf("%s too few. agentab gives a verdict from %d tasks.", tasks, compare.MinTasks)
	case compare.CauseNoDifference:
		return "No task has a different score in the two versions. These data cannot show how large a difference can be."
	case compare.CauseLostRuns:
		return "The verdict is not the same when each lost run is counted against the candidate and when it is counted for the candidate."
	case compare.CauseNotConfirmed:
		return "The interval does not hold 0, but the exact test does not confirm the difference. " +
			"When few tasks carry the difference, the interval alone is not sufficient."
	}
	if r.Margin > 0 {
		return "The interval holds 0 and it is not inside the margin. With these data, the candidate can be better, worse, or not different."
	}
	return "The interval holds 0. With these data, the candidate can be better or worse."
}

// compareRuns says how many runs with a score the tasks of the two versions have.
func compareRuns(a, b compare.Side, other string) string {
	count := func(s compare.Side) string {
		if s.MinRuns == s.MaxRuns {
			return fmt.Sprintf("%d", s.MinRuns)
		}
		return fmt.Sprintf("%d to %d", s.MinRuns, s.MaxRuns)
	}
	what := "runs for each task"
	if a.LostRuns+b.LostRuns > 0 {
		what = "runs with a score for each task"
	}
	if count(a) == count(b) {
		if count(a) == "1" {
			return "1 run for each task"
		}
		return count(a) + " " + what
	}
	return fmt.Sprintf("%s (%s) and %s (candidate) %s", count(a), other, count(b), what)
}

// lostLines says how many runs are lost and what they could change.
func lostLines(r compare.Report, other string) []string {
	a := r.Baseline
	if r.Control != nil {
		a = *r.Control
	}
	if a.LostRuns+r.Candidate.LostRuns == 0 {
		return nil
	}
	count := func(s compare.Side) string {
		if s.LostRuns == 0 {
			return fmt.Sprintf("0 of %d runs", s.Runs)
		}
		return fmt.Sprintf("%d of %d runs (%.1f%%)", s.LostRuns, s.Runs, 100*float64(s.LostRuns)/float64(s.Runs))
	}
	out := []string{fmt.Sprintf("%s: %s, candidate: %s", other, count(a), count(r.Candidate))}
	if r.Lost != nil {
		bound := func(b compare.Bound) string {
			return fmt.Sprintf("%s (%s to %s), %s", signedPoints(b.Difference), signed(b.Low), signed(b.High), b.Verdict)
		}
		out = append(out,
			"the difference with each lost run counted",
			"against the candidate: "+bound(r.Lost.Against),
			"for the candidate:     "+bound(r.Lost.For))
	}
	return out
}

// noiseLine says how much two runs of the same version differ.
func noiseLine(r compare.Report, a compare.Side, other string) string {
	b := r.Candidate
	if a.NoiseTasks == 0 && b.NoiseTasks == 0 {
		return ""
	}
	one := func(s compare.Side) string {
		if r.PassFail {
			return percent(s.RunDifference)
		}
		return points(s.RunDifference)
	}
	what, unit := "two runs of one version differ by ", " on average"
	if r.PassFail {
		what, unit = "two runs of one version differ on ", " of the tasks"
	}
	var text string
	switch {
	case b.NoiseTasks == 0:
		text = fmt.Sprintf("%s%s%s (%s). The candidate has no task with two runs.", what, one(a), unit, other)
	case a.NoiseTasks == 0:
		text = fmt.Sprintf("%s%s%s (candidate). The %s has no task with two runs.", what, one(b), unit, other)
	default:
		text = fmt.Sprintf("%s%s (%s) and %s (candidate)%s.", what, one(a), other, one(b), unit)
	}
	if a.NoiseTasks < r.Difference.Tasks && a.NoiseTasks > 0 || b.NoiseTasks < r.Difference.Tasks && b.NoiseTasks > 0 {
		count := func(n int) string {
			if n == 1 {
				return "1 task"
			}
			return fmt.Sprintf("%d tasks", n)
		}
		switch {
		case b.NoiseTasks == 0:
			text += fmt.Sprintf(" This is for the %s with two runs or more with a score.", count(a.NoiseTasks))
		case a.NoiseTasks == 0:
			text += fmt.Sprintf(" This is for the %s with two runs or more with a score.", count(b.NoiseTasks))
		default:
			text += fmt.Sprintf(" This is for the tasks with two runs or more with a score: %s (%s) and %s (candidate) of %d.",
				count(a.NoiseTasks), other, count(b.NoiseTasks), r.Difference.Tasks)
		}
	}
	return strings.TrimSuffix(text, ".")
}

// qualityText is the statement of the comparison quality. someRepeated says that
// each version has a task with two runs or more.
func qualityText(q compare.Quality, someRepeated bool) string {
	switch q {
	case compare.QualityControl:
		return "same tasks, repeated runs, control. Strongest: the noise is measured, and the candidate and the control ran in the same environment."
	case compare.QualityRepeated:
		return "same tasks, repeated runs, no control. Strong: the noise is measured. agentab cannot see if the environment changed."
	}
	if someRepeated {
		return "same tasks, repeated runs for half of the tasks or fewer. Valid, but the interval is wide. The noise is measured on few tasks only."
	}
	return "same tasks, one run for each task. Valid, but the interval is wide. The noise is not measured separately."
}

// nextLines says what is missing for a verdict.
func nextLines(r compare.Report) []string {
	n := r.Next
	var out []string
	switch n.Action {
	case compare.ActionDifferentRuns:
		return []string{"Give the result files of different runs for the two versions."}
	case compare.ActionRepeatLostRuns:
		out = append(out, "Run the lost runs again, or find why they were lost.")
	}
	if n.SmallestChange > 0 {
		out = append(out, fmt.Sprintf("The smallest change that these data can show: %s.", change(n.SmallestChange)))
	}
	tasks := r.Difference.Tasks
	switch {
	case r.Cause == compare.CauseFewTasks:
		out = append(out, fmt.Sprintf("Use %d tasks or more.", n.Tasks))
	case r.Cause == compare.CauseNoDifference:
		out = append(out, "agentab cannot give a number of tasks: no task shows a difference. Use more tasks, or more runs for each task.")
	case n.Action == compare.ActionSetMargin:
		out = append(out, "Set a margin (--margin) to get the number of tasks that is necessary to show a change of that size.")
	case n.Tasks > tasks:
		text := fmt.Sprintf("To show a change of %s (the margin): about %d tasks with the runs of these files", points(r.Margin), n.Tasks)
		switch {
		case n.RunsCanHelp:
			text += fmt.Sprintf(", or these %d tasks with about %.1f times the runs for each task.", tasks, n.RunsFactor)
		case r.Difference.NoiseKnown:
			text += ". It is not sure that more runs for each task make these tasks sufficient: use more tasks."
		default:
			text += "."
		}
		out = append(out, text)
	case n.Tasks > 0 && r.Cause != compare.CauseLostRuns:
		// With lost runs as the cause, the difference in the data can be large and sure.
		out = append(out, fmt.Sprintf("These tasks can show a change of %s (the margin) in most cases. "+
			"The difference in these data is smaller than that, and it is not sure. More tasks or more runs make the interval narrower.", points(r.Margin)))
	}
	return out
}

// signed writes a difference in points with its sign and one decimal place, without the unit.
func signed(x float64) string {
	if x == 0 {
		return "0.0"
	}
	// A number that is not 0 keeps its sign. It gets more decimal places, up to
	// three, when it is too small for one: an end of the interval at 0.0004 must not
	// read as 0.0, because the verdict depends on its side of 0.
	text := ""
	for digits := 1; digits <= 3; digits++ {
		text = fmt.Sprintf("%+.*f", digits, 100*x)
		if strings.Trim(text, "+-0.") != "" {
			break
		}
	}
	return text
}

// signedPoints writes a difference in points with its sign.
func signedPoints(x float64) string {
	if text := signed(x); text != "+1.0" && text != "-1.0" {
		return text + " points"
	}
	return signed(x) + " point"
}

// The types below are the JSON output of the comparison. The names of the
// fields are part of the interface. All numbers are in the unit of the score
// (0.03 is 3 points), and are rounded to 6 decimal places.

type compareJSON struct {
	Report     string           `json:"report"`
	Verdict    string           `json:"verdict"`
	Cause      *string          `json:"cause"`
	Against    string           `json:"candidate_compared_with"`
	Difference float64          `json:"difference"`
	Interval   intervalJSON     `json:"interval"`
	StdError   float64          `json:"standard_error"`
	Margin     *float64         `json:"margin"`
	PassFail   bool             `json:"scores_are_pass_fail"`
	Baseline   sideJSON         `json:"baseline"`
	Candidate  sideJSON         `json:"candidate"`
	Control    *sideJSON        `json:"control"`
	Drift      *driftJSON       `json:"drift"`
	Tasks      compareTasksJSON `json:"tasks"`
	Quality    string           `json:"quality"`
	Lost       *lostJSON        `json:"lost_runs_counted"`
	Next       *nextJSON        `json:"next"`
	Warnings   []string         `json:"warnings"`
}

type intervalJSON struct {
	Level float64 `json:"level"`
	Low   float64 `json:"low"`
	High  float64 `json:"high"`
}

type sideJSON struct {
	Agent     string       `json:"agent"`
	Version   string       `json:"version"`
	Files     []fileJSON   `json:"files"`
	MeanScore float64      `json:"mean_score"`
	Runs      sideRunsJSON `json:"runs"`
	TwoRuns   *sideTwoRuns `json:"two_runs_of_a_task"`
}

type sideRunsJSON struct {
	Min    int `json:"min_for_each_task"`
	Max    int `json:"max_for_each_task"`
	All    int `json:"all"`
	Lost   int `json:"lost"`
	Absent int `json:"lost_not_in_file"`
}

type sideTwoRuns struct {
	Tasks          int     `json:"tasks"`
	MeanDifference float64 `json:"mean_difference"`
}

type driftJSON struct {
	Difference float64      `json:"difference"`
	Interval   intervalJSON `json:"interval"`
	Tasks      int          `json:"tasks"`
}

type compareTasksJSON struct {
	Used          int `json:"used"`
	Different     int `json:"with_a_difference"`
	OnlyOther     int `json:"not_used_not_in_candidate"`
	OnlyCandidate int `json:"not_used_only_in_candidate"`
	NoScore       int `json:"not_used_no_run_with_a_score"`
}

type lostJSON struct {
	Against boundJSON `json:"against_the_candidate"`
	For     boundJSON `json:"for_the_candidate"`
}

type boundJSON struct {
	Difference float64      `json:"difference"`
	Interval   intervalJSON `json:"interval"`
	Verdict    string       `json:"verdict"`
}

type nextJSON struct {
	Action         string   `json:"action"`
	SmallestChange *float64 `json:"smallest_change"`
	Change         *float64 `json:"change"`
	Tasks          *int     `json:"tasks"`
	RunsFactor     *float64 `json:"runs_factor"`
}

// level is the confidence of the interval.
const level = 0.95

// CompareJSON writes the comparison as JSON for a program.
func CompareJSON(w io.Writer, r compare.Report) error {
	d := r.Difference
	side := func(s compare.Side) sideJSON {
		out := sideJSON{
			Agent: s.Agent, Version: s.Version, Files: make([]fileJSON, 0, len(s.Files)), MeanScore: round6(s.MeanScore),
			Runs: sideRunsJSON{Min: s.MinRuns, Max: s.MaxRuns, All: s.Runs, Lost: s.LostRuns, Absent: s.AbsentRuns},
		}
		for _, f := range s.Files {
			out.Files = append(out.Files, fileJSON{Name: f.Name, Format: f.Format, Runs: f.Runs, Lost: f.Lost, Absent: f.Absent})
		}
		if s.NoiseTasks > 0 {
			out.TwoRuns = &sideTwoRuns{Tasks: s.NoiseTasks, MeanDifference: round6(s.RunDifference)}
		}
		return out
	}
	interval := func(low, high float64) intervalJSON {
		return intervalJSON{Level: level, Low: round6(low), High: round6(high)}
	}
	number := func(x float64) *float64 {
		// A number from very few tasks can be too large for JSON to be of use.
		x = round6(math.Min(x, 1e9))
		return &x
	}
	out := compareJSON{
		Report:     "compare",
		Verdict:    string(r.Verdict),
		Against:    otherName(r),
		Difference: round6(d.Mean),
		Interval:   interval(d.Low, d.High),
		StdError:   round6(d.StandardError()),
		PassFail:   r.PassFail,
		Baseline:   side(r.Baseline),
		Candidate:  side(r.Candidate),
		Tasks: compareTasksJSON{
			Used: d.Tasks, Different: d.Different,
			OnlyOther: r.OnlyBaseline, OnlyCandidate: r.OnlyCandidate, NoScore: r.NoScore,
		},
		Quality:  map[compare.Quality]string{compare.QualityOneRun: "one_run", compare.QualityRepeated: "repeated_runs", compare.QualityControl: "repeated_runs_and_control"}[r.Quality],
		Warnings: append([]string{}, r.Warnings...),
	}
	if r.Verdict == compare.NotKnown {
		cause := string(r.Cause)
		out.Cause = &cause
	}
	if r.Margin > 0 {
		out.Margin = number(r.Margin)
	}
	if r.Control != nil {
		control := side(*r.Control)
		out.Control = &control
	}
	if r.Drift != nil {
		out.Drift = &driftJSON{Difference: round6(r.Drift.Mean), Interval: interval(r.Drift.Low, r.Drift.High), Tasks: r.Drift.Tasks}
	}
	if r.Lost != nil {
		bound := func(b compare.Bound) boundJSON {
			return boundJSON{Difference: round6(b.Difference), Interval: interval(b.Low, b.High), Verdict: string(b.Verdict)}
		}
		out.Lost = &lostJSON{Against: bound(r.Lost.Against), For: bound(r.Lost.For)}
	}
	if n := r.Next; n != nil {
		next := nextJSON{Action: string(n.Action)}
		if n.SmallestChange > 0 {
			next.SmallestChange = number(n.SmallestChange)
		}
		if n.Tasks > 0 {
			next.Tasks = &n.Tasks
			if r.Margin > 0 && r.Cause != compare.CauseFewTasks {
				next.Change = number(r.Margin)
			}
		}
		if n.RunsCanHelp {
			next.RunsFactor = number(n.RunsFactor)
		}
		out.Next = &next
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
