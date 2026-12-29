// Package compare makes the comparison of two versions: which tasks it uses,
// the difference with its interval, the verdict, and what is missing.
package compare

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/txabman42/agentab/internal/input"
	"github.com/txabman42/agentab/internal/stats"
)

// MinTasks is the smallest number of tasks for which agentab gives a verdict
// other than "not known". It is the smallest number of tasks in the test grid
// of docs/testing.md: the claims have no test for fewer tasks.
const MinTasks = 10

// lostWarning is the difference between the shares of lost runs of the two
// versions from which the report has a warning: 5 points.
const lostWarning = 0.05

// Verdict is the answer of agentab.
type Verdict string

// The four verdicts.
const (
	Better       Verdict = "better"
	Worse        Verdict = "worse"
	NotDifferent Verdict = "not different"
	NotKnown     Verdict = "not known"
)

// Cause says why the verdict is "not known".
type Cause string

// The causes of "not known". The value is the text of the field in the JSON output.
const (
	// CauseNone is the cause of a verdict that is not "not known".
	CauseNone Cause = ""
	// CauseSameRuns: the candidate has the same file or the same runs as the version
	// that it is compared with, or as the baseline when a control is given.
	CauseSameRuns Cause = "same_runs"
	// CauseFewTasks: fewer than MinTasks tasks.
	CauseFewTasks Cause = "few_tasks"
	// CauseNoDifference: no task has a difference between the two versions.
	CauseNoDifference Cause = "no_task_differs"
	// CauseInterval: the interval holds 0, and it is not inside the margin.
	CauseInterval Cause = "interval_holds_0"
	// CauseNotConfirmed: the interval does not hold 0, but the exact test that
	// exchanges the two versions on each task does not confirm the difference.
	CauseNotConfirmed Cause = "not_confirmed"
	// CauseLostRuns: the verdict is not the same when each lost run is counted
	// against the candidate and when it is counted for the candidate.
	CauseLostRuns Cause = "lost_runs"
)

// Quality says how strong the evidence can be, from the shape of the data.
type Quality int

// The three levels of the comparison quality, from the weakest to the strongest.
const (
	// QualityOneRun: some version has one run for half of the tasks or more. The
	// noise is not measured separately.
	QualityOneRun Quality = iota
	// QualityRepeated: each version has two runs or more for more than half of the
	// tasks. The noise is measured.
	QualityRepeated
	// QualityControl: repeated runs and a control that is not the old runs of the baseline.
	QualityControl
)

// Options are the settings of a comparison.
type Options struct {
	// Margin is the smallest difference that is important to the user, in the
	// unit of the score (0.05 is 5 points). 0 means that no margin is set.
	Margin float64
}

// Side has the facts of one side of the comparison: the baseline, the candidate, or the control.
type Side struct {
	// Files, Agent, and Version come from the input.
	Files   []input.FileInfo
	Agent   string
	Version string
	// Runs is the number of runs in the files, and LostRuns the number of these
	// with no score. AbsentRuns is the number of lost runs that are not in their file.
	Runs, LostRuns, AbsentRuns int
	// MeanScore is the mean of the mean scores of the tasks that are used.
	MeanScore float64
	// MinRuns and MaxRuns are the smallest and the largest number of runs with a
	// score of one task that is used.
	MinRuns, MaxRuns int
	// NoiseTasks is the number of the tasks that are used and have two runs or
	// more with a score. RunDifference is, for these tasks, the mean difference
	// between two runs of one task, without the sign. With scores of 0 and 1, it
	// is the share of the tasks where two runs give a different score.
	NoiseTasks    int
	RunDifference float64
}

// Bound is the result of the comparison with each lost run counted in one direction.
type Bound struct {
	Difference, Low, High float64
	Verdict               Verdict
}

// LostRuns shows what the lost runs could change.
type LostRuns struct {
	// Against has each lost run counted against the candidate: a lost run of the
	// candidate is a score of 0, and a lost run of the other version is a score of 1.
	Against Bound
	// For has each lost run counted for the candidate.
	For Bound
}

// Action is the next step when the verdict is "not known". The value is the text
// of the field in the JSON output.
type Action string

// The next steps.
const (
	// ActionDifferentRuns: give result files of different runs for the two versions.
	ActionDifferentRuns Action = "give_different_runs"
	// ActionRepeatLostRuns: run the lost runs again.
	ActionRepeatLostRuns Action = "repeat_lost_runs"
	// ActionSetMargin: set a margin. Without one, agentab cannot say how many tasks are necessary.
	ActionSetMargin Action = "set_margin"
	// ActionTasks: use more tasks. More runs for each task cannot make the data sufficient, or agentab cannot tell.
	ActionTasks Action = "add_tasks"
	// ActionTasksOrRuns: use more tasks, or more runs for each task.
	ActionTasksOrRuns Action = "add_tasks_or_runs"
)

// Next says what is missing when the verdict is "not known".
type Next struct {
	// Action is the next step.
	Action Action
	// SmallestChange is the smallest true difference that a comparison with these
	// tasks and runs finds in 80% of the cases. It is 0 when the data do not show it.
	SmallestChange float64
	// Tasks is the number of tasks that is necessary. With a margin: the number
	// with which a comparison finds a true difference of the size of the margin
	// in 80% of the cases, with the runs of these files. When the cause is too few
	// tasks, it is MinTasks. It is 0 when agentab cannot give a number.
	Tasks int
	// RunsCanHelp is true when more runs for each task, with the same tasks, can
	// make the data sufficient for the margin. RunsFactor is then the number to
	// multiply the runs for each task by.
	RunsCanHelp bool
	RunsFactor  float64
}

// Report is the result of a comparison.
type Report struct {
	Verdict Verdict
	// Cause says why the verdict is "not known". It is CauseNone for the other verdicts.
	Cause Cause
	// SameRunsAs is the name of the side that has the same runs as the candidate, when
	// the cause is CauseSameRuns: "baseline" or "control".
	SameRunsAs string
	// Margin is the margin of the options. 0 means that no margin is set.
	Margin float64

	// Difference has the numbers of the candidate against the version that it is
	// compared with: the control if there is one, and the baseline if not.
	Difference stats.Difference
	// PassFail is true when all scores of the tasks that are used are 0 or 1.
	PassFail bool

	Baseline, Candidate Side
	// Control is nil when no control is given.
	Control *Side
	// Drift has the numbers of the control against the baseline, when a control is
	// given: the same version at two different times.
	Drift *stats.Difference

	// The tasks that the difference does not use. OnlyBaseline counts the tasks
	// that only the version has that the candidate is compared with.
	OnlyBaseline  int // the task is not in the files of the candidate
	OnlyCandidate int // the task is only in the files of the candidate
	NoScore       int // the task is in the two, and one of them has no run with a score

	Quality Quality
	// Lost is nil when the shared tasks have no lost run.
	Lost *LostRuns
	// Next is nil unless the verdict is "not known".
	Next *Next
	// Warnings are facts that can make the result wrong and that the user must see.
	Warnings []string
}

// Decide gives the verdict from the numbers of a comparison and the margin.
// A margin of 0 means that no margin is set. The rules are in the order of
// docs/design.md, and docs/adr/0012-the-verdict-rule.md has the numbers.
func Decide(d stats.Difference, margin float64) (Verdict, Cause) {
	switch {
	case d.Tasks < MinTasks:
		return NotKnown, CauseFewTasks
	case d.Different == 0:
		return NotKnown, CauseNoDifference
	case margin > 0 && d.Inside(margin):
		return NotDifferent, CauseNone
	case d.NotConfirmed:
		return NotKnown, CauseNotConfirmed
	case d.Low > 0:
		return Better, CauseNone
	case d.High < 0:
		return Worse, CauseNone
	}
	return NotKnown, CauseInterval
}

// New makes the comparison of the candidate with the baseline. When control is
// not nil, the verdict comes from the candidate against the control, and the
// control against the baseline is the drift.
//
// The results must come from input.ReadFiles: the tasks are in the order of their identifiers.
func New(baseline, candidate input.Results, control *input.Results, opts Options) (Report, error) {
	if err := checkSides(baseline, candidate, control); err != nil {
		return Report{}, err
	}
	other, otherName := baseline, "baseline"
	if control != nil {
		other, otherName = *control, "control"
	}
	j := join(other, candidate)
	if len(j.pairs) == 0 {
		if j.shared == 0 {
			return Report{}, fmt.Errorf("the %s and the candidate have no task with the same identifier (%d and %d tasks). "+
				"A comparison needs the results of the two versions on the same tasks", otherName, len(other.Tasks), len(candidate.Tasks))
		}
		return Report{}, fmt.Errorf("no task has a run with a score in the %s and in the candidate (%d shared tasks)", otherName, j.shared)
	}

	r := Report{
		Margin:        opts.Margin,
		Difference:    stats.NewDifference(j.pairs),
		PassFail:      passFail(j.pairs),
		Baseline:      newSide(baseline),
		Candidate:     newSide(candidate),
		OnlyBaseline:  j.onlyA,
		OnlyCandidate: j.onlyB,
		NoScore:       j.noScore,
	}
	r.Verdict, r.Cause = Decide(r.Difference, opts.Margin)
	otherSide := &r.Baseline
	if control != nil {
		side := newSide(*control)
		r.Control, otherSide = &side, &side
	}
	otherSide.use(j.pairs, false)
	r.Candidate.use(j.pairs, true)
	otherSide.MeanScore, r.Candidate.MeanScore = r.Difference.BaselineMean, r.Difference.CandidateMean

	// The same runs for the two versions are not a comparison.
	common := input.Common(other, candidate)
	if common.Same() {
		r.SameRunsAs = otherName
	}
	r.Warnings = append(r.Warnings, commonWarnings(common, otherName, "candidate")...)
	// The control must be new runs of the baseline, made together with the candidate. That
	// is not so when the old runs of the baseline are given again as one of the two.
	newControl := control != nil
	if control != nil {
		old := input.Common(baseline, candidate)
		if old.Same() {
			newControl = false
			if r.SameRunsAs == "" {
				r.SameRunsAs = "baseline"
			}
		}
		r.Warnings = append(r.Warnings, commonWarnings(old, "baseline", "candidate")...)
	}
	if r.SameRunsAs != "" {
		r.Verdict, r.Cause = NotKnown, CauseSameRuns
	}

	if j.lost > 0 {
		r.Lost = &LostRuns{Against: bound(j.bounds, 1, 0, opts.Margin), For: bound(j.bounds, 0, 1, opts.Margin)}
		if r.Verdict != NotKnown && (r.Lost.Against.Verdict != r.Verdict || r.Lost.For.Verdict != r.Verdict) {
			r.Verdict, r.Cause = NotKnown, CauseLostRuns
		}
	}

	if control != nil {
		drift := join(baseline, *control)
		if len(drift.pairs) == 0 {
			return Report{}, errors.New("no task has a run with a score in the baseline and in the control. " +
				"The control must be new runs of the baseline on the same tasks")
		}
		d := stats.NewDifference(drift.pairs)
		r.Drift = &d
		r.Baseline.use(drift.pairs, false)
		r.Baseline.MeanScore = d.BaselineMean
		old := input.Common(baseline, *control)
		if old.Same() {
			newControl = false
		}
		r.Warnings = append(r.Warnings, commonWarnings(old, "baseline", "control")...)
	}

	r.Quality = quality(*otherSide, r.Candidate, r.Difference.Tasks, newControl)
	if r.Verdict == NotKnown {
		r.Next = next(r)
	}
	r.Warnings = append(r.Warnings, sideWarnings(baseline, candidate, control, r, otherName)...)
	return r, nil
}

// checkSides finds the inputs that are not a comparison of two versions on the
// same tasks with the same way to score.
func checkSides(baseline, candidate input.Results, control *input.Results) error {
	differ := func(a, b string) bool { return a != "" && b != "" && a != b }
	type side struct {
		name string
		res  input.Results
	}
	sides := []side{{"baseline", baseline}, {"candidate", candidate}}
	if control != nil {
		sides = append(sides, side{"control", *control})
	}
	for i, a := range sides {
		for _, b := range sides[i+1:] {
			if differ(a.res.Eval, b.res.Eval) {
				return fmt.Errorf("the %s and the %s are results of different evals (%q and %q). "+
					"A comparison needs the results of the two versions on the same tasks", a.name, b.name, a.res.Eval, b.res.Eval)
			}
			if differ(a.res.Scorer, b.res.Scorer) {
				return fmt.Errorf("the %s and the %s have a different scorer (%q and %q). "+
					"The scores of different scorers are not the same measurement", a.name, b.name, a.res.Scorer, b.res.Scorer)
			}
		}
	}
	if control == nil {
		return nil
	}
	for _, field := range []struct{ name, a, b string }{
		{"version", baseline.Version, control.Version},
		{"agent", baseline.Agent, control.Agent},
		{"model", baseline.Model, control.Model},
	} {
		if differ(field.a, field.b) {
			return fmt.Errorf("the control and the baseline have a different %s (%q and %q). "+
				"The control must be new runs of the baseline", field.name, field.b, field.a)
		}
	}
	return nil
}

// joined has the tasks of two versions, paired by their identifier.
type joined struct {
	// pairs are the tasks with a run with a score in the two versions.
	pairs []stats.Pair
	// bounds are all shared tasks, with their lost runs. lost is the number of these lost runs.
	bounds []boundTask
	lost   int
	// shared is the number of tasks that are in the two versions.
	shared, onlyA, onlyB, noScore int
}

// boundTask has the scores and the numbers of lost runs of one shared task.
type boundTask struct {
	a, b         []float64
	lostA, lostB int
}

// join pairs the tasks of a and b. The tasks of each must be in the order of their identifiers.
func join(a, b input.Results) joined {
	shared := min(len(a.Tasks), len(b.Tasks))
	j := joined{pairs: make([]stats.Pair, 0, shared), bounds: make([]boundTask, 0, shared)}
	i, k := 0, 0
	for i < len(a.Tasks) && k < len(b.Tasks) {
		ta, tb := a.Tasks[i], b.Tasks[k]
		switch strings.Compare(ta.ID, tb.ID) {
		case -1:
			j.onlyA++
			i++
		case 1:
			j.onlyB++
			k++
		default:
			j.shared++
			if len(ta.Scores) > 0 && len(tb.Scores) > 0 {
				j.pairs = append(j.pairs, stats.Pair{Baseline: ta.Scores, Candidate: tb.Scores})
			} else {
				j.noScore++
			}
			j.bounds = append(j.bounds, boundTask{a: ta.Scores, b: tb.Scores, lostA: ta.Lost, lostB: tb.Lost})
			j.lost += ta.Lost + tb.Lost
			i++
			k++
		}
	}
	j.onlyA += len(a.Tasks) - i
	j.onlyB += len(b.Tasks) - k
	return j
}

// bound makes the comparison with a score of fillA for each lost run of the
// first version and of fillB for each lost run of the candidate.
func bound(tasks []boundTask, fillA, fillB, margin float64) Bound {
	pairs := make([]stats.Pair, len(tasks))
	fill := func(scores []float64, lost int, value float64) []float64 {
		if lost == 0 {
			return scores
		}
		out := make([]float64, 0, len(scores)+lost)
		out = append(out, scores...)
		for range lost {
			out = append(out, value)
		}
		return out
	}
	for i, t := range tasks {
		pairs[i] = stats.Pair{Baseline: fill(t.a, t.lostA, fillA), Candidate: fill(t.b, t.lostB, fillB)}
	}
	d := stats.NewDifference(pairs)
	verdict, _ := Decide(d, margin)
	return Bound{Difference: d.Mean, Low: d.Low, High: d.High, Verdict: verdict}
}

func passFail(pairs []stats.Pair) bool {
	binary := func(xs []float64) bool {
		for _, x := range xs {
			if x != 0 && x != 1 {
				return false
			}
		}
		return true
	}
	for _, p := range pairs {
		if !binary(p.Baseline) || !binary(p.Candidate) {
			return false
		}
	}
	return true
}

func newSide(res input.Results) Side {
	s := Side{Files: res.Files, Agent: res.Agent, Version: res.Version}
	for _, task := range res.Tasks {
		s.Runs += len(task.Scores) + task.Lost
		s.LostRuns += task.Lost
		s.AbsentRuns += task.Absent
	}
	return s
}

// use sets the numbers that come from the tasks that are used. candidate says
// which scores of the pairs are the scores of this side.
func (s *Side) use(pairs []stats.Pair, candidate bool) {
	s.MinRuns, s.MaxRuns, s.NoiseTasks, s.RunDifference = 0, 0, 0, 0
	sum := 0.0
	for i, p := range pairs {
		scores := p.Baseline
		if candidate {
			scores = p.Candidate
		}
		if i == 0 || len(scores) < s.MinRuns {
			s.MinRuns = len(scores)
		}
		s.MaxRuns = max(s.MaxRuns, len(scores))
		if len(scores) > 1 {
			s.NoiseTasks++
			sum += stats.PairDifference(scores)
		}
	}
	if s.NoiseTasks > 0 {
		s.RunDifference = sum / float64(s.NoiseTasks)
	}
}

// quality gives the comparison quality. The noise of few tasks is not the noise of
// the comparison, so "repeated runs" needs two runs or more with a score for more
// than half of the tasks that are used, in each version.
func quality(other, candidate Side, tasks int, control bool) Quality {
	switch {
	case 2*other.NoiseTasks <= tasks || 2*candidate.NoiseTasks <= tasks:
		return QualityOneRun
	case control:
		return QualityControl
	}
	return QualityRepeated
}

// next says what is missing for a verdict.
func next(r Report) *Next {
	if r.Cause == CauseSameRuns {
		return &Next{Action: ActionDifferentRuns}
	}
	d := r.Difference
	n := &Next{Action: ActionTasks}
	// Fewer than MinTasks tasks cannot show a change of any size: they give no verdict.
	if d.Different > 0 && r.Cause != CauseFewTasks {
		// SmallestChange is 0 when these tasks cannot show a change of any size.
		n.SmallestChange = d.SmallestChange()
		if r.Margin > 0 {
			n.Tasks = d.TasksFor(r.Margin)
			n.RunsFactor, n.RunsCanHelp = d.RunsFor(r.Margin)
			// Fewer runs than now are not an answer to "what is missing".
			if n.RunsCanHelp && n.RunsFactor <= 1 {
				n.RunsFactor, n.RunsCanHelp = 0, false
			}
		}
	}
	switch {
	case r.Cause == CauseFewTasks:
		// The variation of so few tasks is not a base for a larger number.
		n.Tasks = MinTasks
	case r.Cause == CauseLostRuns:
		n.Action = ActionRepeatLostRuns
	case (r.Cause == CauseInterval || r.Cause == CauseNotConfirmed) && r.Margin == 0:
		n.Action = ActionSetMargin
	case n.RunsCanHelp:
		n.Action = ActionTasksOrRuns
	}
	return n
}

func commonWarnings(c input.Overlap, a, b string) []string {
	var out []string
	for _, pair := range c.Files {
		out = append(out, fmt.Sprintf("%s is given for the %s and for the %s. The two must be different runs", pair[0], a, b))
	}
	if c.Runs > 0 {
		what := fmt.Sprintf("%d runs", c.Runs)
		if c.Runs == 1 {
			what = "1 run"
		}
		out = append(out, fmt.Sprintf("the %s and the %s have runs that are the same (%s with the same identifier of the runner). "+
			"The two must be different runs", a, b, what))
	}
	for _, pair := range c.Copies {
		out = append(out, fmt.Sprintf("%s (%s) and %s (%s) have the same runs with the same results, in the same order. "+
			"If one file is a copy of the other, this is not a comparison of two versions", pair[0], a, pair[1], b))
	}
	return out
}

// sideWarnings gives the warnings of the input and the warnings that come from the two sides together.
func sideWarnings(baseline, candidate input.Results, control *input.Results, r Report, otherName string) []string {
	var out []string
	out = append(out, baseline.Warnings...)
	out = append(out, candidate.Warnings...)
	if control != nil {
		out = append(out, control.Warnings...)
	}
	if baseline.Version != "" && baseline.Version == candidate.Version {
		out = append(out, fmt.Sprintf("the baseline and the candidate have the same version (%q). This is a comparison of a version with itself", baseline.Version))
	}
	if baseline.Agent != "" && candidate.Agent != "" && baseline.Agent != candidate.Agent {
		out = append(out, fmt.Sprintf("the baseline and the candidate have a different agent (%q and %q). "+
			"This is a comparison of two agents, not of two versions of one agent", baseline.Agent, candidate.Agent))
	}
	other := r.Baseline
	if r.Control != nil {
		other = *r.Control
	}
	share := func(s Side) float64 {
		if s.Runs == 0 {
			return 0
		}
		return float64(s.LostRuns) / float64(s.Runs)
	}
	// The comparison has a small tolerance, because 3 of 60 and 0.05 are not the same number in a computer.
	if a, b := share(other), share(r.Candidate); math.Abs(a-b) >= lostWarning-1e-12 {
		out = append(out, fmt.Sprintf("the %s has %.1f%% lost runs and the candidate has %.1f%%. "+
			"When one version loses more runs, the versions can fail in different ways, and the difference can be wrong", otherName, 100*a, 100*b))
	}
	// A task that is in one version only is not used. If a version has no line for
	// the tasks that it failed, it looks better. agentab cannot see why a task is absent.
	absent := func(count int, has, hasNot string) {
		total := count + r.Difference.Tasks + r.NoScore
		if count == 0 || float64(count)/float64(total) < lostWarning-1e-12 {
			return
		}
		out = append(out, fmt.Sprintf("%d of the %d tasks of the %s are not in the %s (%.1f%%). They are not used. "+
			"If a version has no result for the tasks where it failed, the difference is wrong", count, total, has, hasNot, 100*float64(count)/float64(total)))
	}
	absent(r.OnlyBaseline, otherName, "candidate")
	absent(r.OnlyCandidate, "candidate", otherName)
	var uneven []string
	check := func(name string, res input.Results) {
		counts := make([]int, 0, len(res.Tasks))
		for _, task := range res.Tasks {
			counts = append(counts, len(task.Scores)+task.Lost)
		}
		if len(counts) > 0 && slices.Min(counts) != slices.Max(counts) {
			uneven = append(uneven, fmt.Sprintf("the %s (%d to %d)", name, slices.Min(counts), slices.Max(counts)))
		}
	}
	check("baseline", baseline)
	check("candidate", candidate)
	if control != nil {
		check("control", *control)
	}
	if len(uneven) > 0 {
		out = append(out, fmt.Sprintf("the tasks do not have the same number of runs in %s. "+
			"agentab cannot see a run that is not in a file. Make sure that no run is missing", strings.Join(uneven, " and in ")))
	}
	return out
}

// NotUsed says in words which tasks the difference does not use and why.
// other is the name of the version that the candidate is compared with.
func (r Report) NotUsed() []string {
	other := "baseline"
	if r.Control != nil {
		other = "control"
	}
	var out []string
	add := func(n int, one, many string) {
		switch {
		case n == 1:
			out = append(out, "1 task "+one)
		case n > 1:
			out = append(out, fmt.Sprintf("%d tasks %s", n, many))
		}
	}
	add(r.OnlyBaseline, "is only in the "+other, "are only in the "+other)
	add(r.OnlyCandidate, "is only in the candidate", "are only in the candidate")
	add(r.NoScore, "has no run with a score in one of the two", "have no run with a score in one of the two")
	return out
}
