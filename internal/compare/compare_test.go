package compare

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/txabman42/agentab/internal/input"
)

// version makes the results of one version. Each entry is one task: its scores,
// and the number of lost runs after "lost".
type task struct {
	scores []float64
	lost   int
}

// sortTasks puts the tasks in the order of their identifiers, as input.ReadFiles gives them.
func sortTasks(tasks []input.Task) {
	slices.SortFunc(tasks, func(a, b input.Task) int { return strings.Compare(a.ID, b.ID) })
}

func version(tasks map[string]task) input.Results {
	var res input.Results
	for id, t := range tasks {
		res.Tasks = append(res.Tasks, input.Task{ID: id, Scores: t.scores, Lost: t.lost, Files: 1})
	}
	sortTasks(res.Tasks)
	return res
}

// same makes n tasks with the names t000, t001, ... and the same scores.
func same(n int, scores ...float64) map[string]task {
	out := make(map[string]task, n)
	for i := range n {
		out[fmt.Sprintf("t%03d", i)] = task{scores: scores}
	}
	return out
}

// with returns a copy of tasks where the named tasks have new scores.
func with(tasks map[string]task, scores []float64, ids ...int) map[string]task {
	out := make(map[string]task, len(tasks))
	for id, t := range tasks {
		out[id] = t
	}
	for _, i := range ids {
		out[fmt.Sprintf("t%03d", i)] = task{scores: scores}
	}
	return out
}

func mustNew(t *testing.T, baseline, candidate input.Results, control *input.Results, opts Options) Report {
	t.Helper()
	r, err := New(baseline, candidate, control, opts)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return r
}

func upTo(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

// The four verdicts and the order of the rules. The intervals are calculated by
// hand in the comments, with the formulas of internal/stats/difference.go.
func TestVerdict(t *testing.T) {
	fail := same(100, 0)
	tests := []struct {
		name      string
		baseline  map[string]task
		candidate map[string]task
		margin    float64
		verdict   Verdict
		cause     Cause
	}{
		{
			// 30 of 100 tasks go from fail to pass. The interval: 30/103.84 -+ 1.96 x root((33.84/103.84 - 0.0835)/103.84)
			// = 0.2889 -+ 0.0947. Above 0.
			name: "30 of 100 tasks get better", baseline: fail, candidate: with(fail, []float64{1}, upTo(30)...),
			verdict: Better,
		},
		{
			name: "30 of 100 tasks get worse", baseline: with(fail, []float64{1}, upTo(30)...), candidate: fail,
			verdict: Worse,
		},
		{
			// 2 of 100: the interval is 2/103.84 -+ 1.96 x root((5.84/103.84 - 0.00037)/103.84) = 0.0193 -+ 0.0455,
			// so it holds 0.
			name: "2 of 100 tasks get better", baseline: fail, candidate: with(fail, []float64{1}, 0, 1),
			verdict: NotKnown, cause: CauseInterval,
		},
		{
			name: "2 of 100 tasks get better, with a margin of 5 points", baseline: fail, candidate: with(fail, []float64{1}, 0, 1),
			margin: 0.05, verdict: NotKnown, cause: CauseInterval,
		},
		{
			// 400 tasks, 4 get better and 4 get worse: sum 0, squares 8.
			// The interval: 1.96 x root((8 + 3.84)/403.84) / root(403.84) = 0.0167.
			// With the ends moved out by 0.0048: 0.0215, inside 0.05.
			name:     "400 tasks, the differences cancel, margin of 5 points",
			baseline: with(same(400, 0), []float64{1}, 0, 1, 2, 3), candidate: with(same(400, 0), []float64{1}, 4, 5, 6, 7),
			margin: 0.05, verdict: NotDifferent,
		},
		{
			name:     "400 tasks, the differences cancel, no margin",
			baseline: with(same(400, 0), []float64{1}, 0, 1, 2, 3), candidate: with(same(400, 0), []float64{1}, 4, 5, 6, 7),
			verdict: NotKnown, cause: CauseInterval,
		},
		{
			// The margin comes before the direction: 7 of 400 get better, 0 get worse.
			// The interval: 7/403.84 -+ 1.96 x root((10.84/403.84 - 0.0003)/403.84) = 0.0173 -+ 0.0159:
			// 0.0014 to 0.0332. It is above 0 and, with the ends moved out by 0.0048 (0.0380), inside 0.05.
			name:     "a small difference that is sure, with a margin",
			baseline: same(400, 0), candidate: with(same(400, 0), []float64{1}, upTo(7)...),
			margin: 0.05, verdict: NotDifferent,
		},
		{
			// The exact test: 7 of 7 in one direction, 2/128 = 0.016. Confirmed.
			name:     "the same small difference, no margin",
			baseline: same(400, 0), candidate: with(same(400, 0), []float64{1}, upTo(7)...),
			verdict: Better,
		},
		{
			// 6 of 400: 6/403.84 -+ 1.96 x root((9.84/403.84 - 0.0002)/403.84) = 0.0149 -+ 0.0152. It holds 0.
			name:     "6 of 400 tasks get better",
			baseline: same(400, 0), candidate: with(same(400, 0), []float64{1}, upTo(6)...),
			verdict: NotKnown, cause: CauseInterval,
		},
		{
			// 16 tasks, 12 get better and 4 get worse. The interval is 0.0005 to 0.8059, above 0.
			// The exact test that exchanges the two versions on each task gives 0.077: above 0.05.
			// The numbers by hand are in the test of the exact test in internal/stats.
			name:     "the exact test does not confirm the interval",
			baseline: with(same(16, 0), []float64{1}, 12, 13, 14, 15), candidate: with(same(16, 0), []float64{1}, upTo(12)...),
			verdict: NotKnown, cause: CauseNotConfirmed,
		},
		{
			name:     "the exact test does not confirm the interval, on the other side",
			baseline: with(same(16, 0), []float64{1}, upTo(12)...), candidate: with(same(16, 0), []float64{1}, 12, 13, 14, 15),
			verdict: NotKnown, cause: CauseNotConfirmed,
		},
		{
			// 9 tasks that all get better: fewer tasks than the rule permits.
			name: "9 tasks", baseline: same(9, 0), candidate: same(9, 1),
			verdict: NotKnown, cause: CauseFewTasks,
		},
		{
			// 10 tasks that all get better: 10/13.84 - 1.96 x root((1 - 0.522)/13.84) = 0.7225 - 0.3642 = 0.358.
			// The exact test: 2/1024.
			name: "10 tasks", baseline: same(10, 0), candidate: same(10, 1),
			verdict: Better,
		},
		{
			name: "all tasks pass in the two versions", baseline: same(400, 1), candidate: same(400, 1),
			margin: 0.05, verdict: NotKnown, cause: CauseNoDifference,
		},
		{
			name: "all tasks pass in the two versions, no margin", baseline: same(50, 1, 1), candidate: same(50, 1, 1),
			verdict: NotKnown, cause: CauseNoDifference,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := mustNew(t, version(tt.baseline), version(tt.candidate), nil, Options{Margin: tt.margin})
			if r.Verdict != tt.verdict || r.Cause != tt.cause {
				t.Errorf("verdict = %q (cause %q), want %q (cause %q). Difference %.4f, interval %.4f to %.4f",
					r.Verdict, r.Cause, tt.verdict, tt.cause, r.Difference.Mean, r.Difference.Low, r.Difference.High)
			}
			if r.Difference.High-r.Difference.Low <= 0 {
				t.Errorf("the interval %v to %v has no width", r.Difference.Low, r.Difference.High)
			}
			if (r.Next != nil) != (r.Verdict == NotKnown) {
				t.Errorf("Next = %+v with the verdict %q: it is given for not known only", r.Next, r.Verdict)
			}
		})
	}
}

func TestPairing(t *testing.T) {
	baseline := version(map[string]task{
		"a": {scores: []float64{1, 0}}, "b": {scores: []float64{1}}, "c": {scores: []float64{0}},
		"only-baseline": {scores: []float64{1}}, "lost-in-candidate": {scores: []float64{1}},
	})
	candidate := version(map[string]task{
		"a": {scores: []float64{1, 1}}, "b": {scores: []float64{0.25}}, "c": {scores: []float64{0}, lost: 1},
		"only-candidate-1": {scores: []float64{1}}, "only-candidate-2": {scores: []float64{1}},
		"lost-in-candidate": {lost: 2},
	})
	r := mustNew(t, baseline, candidate, nil, Options{})
	// Used: a, b, c. Differences: 1 - 0.5 = 0.5, 0.25 - 1 = -0.75, 0. Mean -0.25/3 = -0.083333.
	if r.Difference.Tasks != 3 || math.Abs(r.Difference.Mean+0.25/3) > 1e-12 {
		t.Errorf("Tasks = %d, Mean = %v, want 3 and %v", r.Difference.Tasks, r.Difference.Mean, -0.25/3)
	}
	if r.OnlyBaseline != 1 || r.OnlyCandidate != 2 || r.NoScore != 1 {
		t.Errorf("only baseline %d, only candidate %d, no score %d, want 1, 2, 1", r.OnlyBaseline, r.OnlyCandidate, r.NoScore)
	}
	// Mean scores on the tasks that are used: (0.5 + 1 + 0)/3 and (1 + 0.25 + 0)/3.
	if math.Abs(r.Baseline.MeanScore-0.5) > 1e-12 || math.Abs(r.Candidate.MeanScore-1.25/3) > 1e-12 {
		t.Errorf("mean scores = %v and %v, want 0.5 and %v", r.Baseline.MeanScore, r.Candidate.MeanScore, 1.25/3)
	}
	if r.PassFail {
		t.Errorf("PassFail = true with a score of 0.25")
	}
	if r.Verdict != NotKnown || r.Cause != CauseFewTasks {
		t.Errorf("verdict = %q (%q), want not known (few tasks)", r.Verdict, r.Cause)
	}
	if r.Baseline.MinRuns != 1 || r.Baseline.MaxRuns != 2 || r.Candidate.LostRuns != 3 {
		t.Errorf("runs of the baseline %d to %d, lost runs of the candidate %d, want 1 to 2 and 3",
			r.Baseline.MinRuns, r.Baseline.MaxRuns, r.Candidate.LostRuns)
	}
}

func TestNoSharedTaskIsAnError(t *testing.T) {
	a := version(map[string]task{"a": {scores: []float64{1}}})
	b := version(map[string]task{"b": {scores: []float64{1}}})
	if _, err := New(a, b, nil, Options{}); err == nil || !strings.Contains(err.Error(), "no task") {
		t.Errorf("err = %v, want an error about no shared task", err)
	}
	lost := version(map[string]task{"a": {lost: 1}})
	if _, err := New(a, lost, nil, Options{}); err == nil || !strings.Contains(err.Error(), "score") {
		t.Errorf("err = %v, want an error about no task with a score in the two versions", err)
	}
}

// One task with 50 runs and 30 tasks with 1 run: the one task is one task of 31.
func TestOneTaskWithManyRuns(t *testing.T) {
	baseline := same(31, 1)
	candidate := same(31, 1)
	many := make([]float64, 50)
	baseline["t030"] = task{scores: append([]float64(nil), many...)}
	for i := range many {
		many[i] = 1
	}
	candidate["t030"] = task{scores: many}
	r := mustNew(t, version(baseline), version(candidate), nil, Options{})
	if math.Abs(r.Difference.Mean-1.0/31) > 1e-12 {
		t.Errorf("Mean = %v, want %v", r.Difference.Mean, 1.0/31)
	}
	if r.Verdict != NotKnown {
		t.Errorf("verdict = %q, want not known: one task of 31 changed", r.Verdict)
	}
	found := false
	for _, w := range r.Warnings {
		found = found || strings.Contains(w, "same number of runs")
	}
	if !found {
		t.Errorf("Warnings = %q, want a warning that the tasks do not have the same number of runs", r.Warnings)
	}
}

// Lost runs: the difference with each lost run counted against and for the candidate.
func TestLostRuns(t *testing.T) {
	// 100 tasks, 2 runs for each task. The baseline fails all. The candidate passes all runs
	// on 30 tasks. 10 other tasks of the candidate have one lost run and one failed run.
	baseline := same(100, 0, 0)
	candidate := with(baseline, []float64{1, 1}, upTo(30)...)
	for i := 30; i < 40; i++ {
		candidate[fmt.Sprintf("t%03d", i)] = task{scores: []float64{0}, lost: 1}
	}
	r := mustNew(t, version(baseline), version(candidate), nil, Options{})
	if r.Lost == nil {
		t.Fatal("Lost = nil, want the two cases")
	}
	// Against the candidate, a lost run of the candidate is a 0: the difference stays 0.30.
	// For the candidate it is a 1: 10 tasks have a mean of 0.5, so 0.30 + 10 x 0.5 / 100 = 0.35.
	if math.Abs(r.Lost.Against.Difference-0.30) > 1e-12 || math.Abs(r.Lost.For.Difference-0.35) > 1e-12 {
		t.Errorf("against %v, for %v, want 0.30 and 0.35", r.Lost.Against.Difference, r.Lost.For.Difference)
	}
	if r.Verdict != Better || r.Lost.Against.Verdict != Better || r.Lost.For.Verdict != Better {
		t.Errorf("verdicts = %q, %q, %q, want better in the three", r.Verdict, r.Lost.Against.Verdict, r.Lost.For.Verdict)
	}

	// The candidate passes 12 tasks, and 30 other tasks have a lost run in the baseline.
	// With the scores: 12 of 100, the interval is 0.0438 to 0.1873, better. Against the candidate, each
	// lost run of the baseline is a 1: 30 tasks have a difference of -0.5, so 0.12 - 0.15 = -0.03.
	baseline = same(100, 0, 0)
	candidate = with(baseline, []float64{1, 1}, upTo(12)...)
	for i := 12; i < 42; i++ {
		baseline[fmt.Sprintf("t%03d", i)] = task{scores: []float64{0}, lost: 1}
	}
	r = mustNew(t, version(baseline), version(candidate), nil, Options{})
	if math.Abs(r.Difference.Mean-0.12) > 1e-12 || math.Abs(r.Lost.Against.Difference+0.03) > 1e-12 {
		t.Errorf("difference %v, against %v, want 0.12 and -0.03", r.Difference.Mean, r.Lost.Against.Difference)
	}
	if r.Verdict != NotKnown || r.Cause != CauseLostRuns {
		t.Errorf("verdict = %q (%q), want not known (lost runs)", r.Verdict, r.Cause)
	}
	// 30 of 200 runs of the baseline are lost and none of the candidate: a warning.
	found := false
	for _, w := range r.Warnings {
		found = found || strings.Contains(w, "lost")
	}
	if !found {
		t.Errorf("Warnings = %q, want a warning about the difference in lost runs", r.Warnings)
	}
}

// A task with no score in one version is not used for the difference, but its lost
// runs are in the two cases: the candidate cannot hide a task by losing all its runs.
func TestLostRunsOfATaskWithNoScore(t *testing.T) {
	baseline := same(20, 1)
	candidate := same(20, 1)
	candidate["t000"] = task{lost: 1}
	r := mustNew(t, version(baseline), version(candidate), nil, Options{})
	if r.Difference.Tasks != 19 || r.NoScore != 1 {
		t.Errorf("Tasks = %d, NoScore = %d, want 19 and 1", r.Difference.Tasks, r.NoScore)
	}
	// Against the candidate: 20 tasks, one goes from 1 to 0: -1/20.
	if r.Lost == nil || math.Abs(r.Lost.Against.Difference+0.05) > 1e-12 || r.Lost.For.Difference != 0 {
		t.Errorf("Lost = %+v, want -0.05 against and 0 for", r.Lost)
	}
}

func TestControl(t *testing.T) {
	// The environment got better: the old runs of the baseline pass 20 of 100 tasks, and the new
	// runs of the baseline (the control) and the candidate pass the same 50 tasks.
	baseline := version(with(same(100, 0), []float64{1}, upTo(20)...))
	control := version(with(same(100, 0), []float64{1}, upTo(50)...))
	candidate := version(with(same(100, 0), []float64{1}, upTo(50)...))
	without := mustNew(t, baseline, candidate, nil, Options{})
	if without.Verdict != Better {
		t.Errorf("no control: verdict = %q, want better (this is the error that the control prevents)", without.Verdict)
	}
	r := mustNew(t, baseline, candidate, &control, Options{})
	if r.Verdict != NotKnown || r.Cause != CauseNoDifference {
		t.Errorf("with the control: verdict = %q (%q), want not known (no task has a difference)", r.Verdict, r.Cause)
	}
	if r.Drift == nil || math.Abs(r.Drift.Mean-0.30) > 1e-12 || r.Drift.Low <= 0 {
		t.Errorf("Drift = %+v, want a drift of 0.30 with an interval above 0", r.Drift)
	}
	if r.Quality != QualityOneRun || r.Control == nil {
		t.Errorf("Quality = %v, Control = %v, want one run and a control", r.Quality, r.Control)
	}
	// The mean score of the control is the one that the candidate is compared with.
	if math.Abs(r.Control.MeanScore-0.5) > 1e-12 || math.Abs(r.Baseline.MeanScore-0.2) > 1e-12 {
		t.Errorf("mean scores: control %v, baseline %v, want 0.5 and 0.2", r.Control.MeanScore, r.Baseline.MeanScore)
	}
}

func TestQuality(t *testing.T) {
	one := version(same(20, 1))
	two := version(same(20, 1, 0))
	if r := mustNew(t, one, two, nil, Options{}); r.Quality != QualityOneRun {
		t.Errorf("one run in the baseline: Quality = %v, want one run", r.Quality)
	}
	if r := mustNew(t, two, two, nil, Options{}); r.Quality != QualityRepeated {
		t.Errorf("two runs in the two versions: Quality = %v, want repeated runs", r.Quality)
	}
	if r := mustNew(t, two, two, &two, Options{}); r.Quality != QualityControl {
		t.Errorf("two runs and a control: Quality = %v, want control", r.Quality)
	}
	// 31 tasks, and only one of them has more than one run. The noise of one task is
	// not the noise of the comparison.
	few := version(with(same(31, 1), []float64{1, 1, 1, 0}, 0))
	if r := mustNew(t, few, few, nil, Options{}); r.Quality != QualityOneRun {
		t.Errorf("one task of 31 with repeated runs: Quality = %v, want one run", r.Quality)
	}
	// 20 tasks, 11 of them with two runs: more than half.
	most := version(with(same(20, 1), []float64{1, 0}, upTo(11)...))
	if r := mustNew(t, most, most, nil, Options{}); r.Quality != QualityRepeated {
		t.Errorf("11 tasks of 20 with repeated runs: Quality = %v, want repeated runs", r.Quality)
	}
	half := version(with(same(20, 1), []float64{1, 0}, upTo(10)...))
	if r := mustNew(t, half, half, nil, Options{}); r.Quality != QualityOneRun {
		t.Errorf("10 tasks of 20 with repeated runs: Quality = %v, want one run", r.Quality)
	}
}

func TestChecksBetweenTheSides(t *testing.T) {
	named := func(agent, ver, eval, scorer, model string) input.Results {
		r := version(same(20, 1))
		r.Agent, r.Version, r.Eval, r.Scorer, r.Model = agent, ver, eval, scorer, model
		return r
	}
	hasWarning := func(r Report, text string) bool {
		for _, w := range r.Warnings {
			if strings.Contains(w, text) {
				return true
			}
		}
		return false
	}
	t.Run("the same version is a warning", func(t *testing.T) {
		r := mustNew(t, named("a", "v1", "", "", ""), named("a", "v1", "", "", ""), nil, Options{})
		if !hasWarning(r, "same version") {
			t.Errorf("Warnings = %q, want a warning about the same version", r.Warnings)
		}
	})
	t.Run("different agents are a warning", func(t *testing.T) {
		r := mustNew(t, named("a", "v1", "", "", ""), named("b", "v2", "", "", ""), nil, Options{})
		if !hasWarning(r, "two agents") {
			t.Errorf("Warnings = %q, want a warning about two agents", r.Warnings)
		}
	})
	// A task that is in one version only is not used. A version that has no line for
	// the tasks that it failed looks better. The limit is the limit for lost runs:
	// 5 points. 100 tasks in the baseline, 95 or 96 of them in the candidate.
	t.Run("many tasks that only the baseline has are a warning", func(t *testing.T) {
		r := mustNew(t, version(same(100, 1)), version(same(95, 1)), nil, Options{})
		if !hasWarning(r, "5 of the 100 tasks of the baseline are not in the candidate") {
			t.Errorf("Warnings = %q, want a warning about the tasks that are not in the candidate", r.Warnings)
		}
	})
	t.Run("many tasks that only the candidate has are a warning", func(t *testing.T) {
		r := mustNew(t, version(same(95, 1)), version(same(100, 1)), nil, Options{})
		if !hasWarning(r, "5 of the 100 tasks of the candidate are not in the baseline") {
			t.Errorf("Warnings = %q, want a warning about the tasks that are not in the baseline", r.Warnings)
		}
	})
	t.Run("few tasks that only one version has are not a warning", func(t *testing.T) {
		r := mustNew(t, version(same(100, 1)), version(same(96, 1)), nil, Options{})
		if len(r.Warnings) != 0 {
			t.Errorf("Warnings = %q, want none for 4 of 100 tasks", r.Warnings)
		}
	})
	t.Run("different versions and no other fact give no warning", func(t *testing.T) {
		r := mustNew(t, named("a", "v1", "e", "s", "m1"), named("a", "v2", "e", "s", "m2"), nil, Options{})
		if len(r.Warnings) != 0 {
			t.Errorf("Warnings = %q, want none", r.Warnings)
		}
	})
	errors := []struct {
		name                         string
		baseline, candidate, control input.Results
		hasControl                   bool
		want                         string
	}{
		{name: "different evals", baseline: named("", "", "e1", "", ""), candidate: named("", "", "e2", "", ""), want: "eval"},
		{name: "different scorers", baseline: named("", "", "e", "s1", ""), candidate: named("", "", "e", "s2", ""), want: "scorer"},
		{
			name: "the control is a different version", baseline: named("a", "v1", "", "", ""), candidate: named("a", "v2", "", "", ""),
			control: named("a", "v3", "", "", ""), hasControl: true, want: "control",
		},
		{
			name: "the control is a different model", baseline: named("", "", "", "", "m1"), candidate: named("", "", "", "", "m2"),
			control: named("", "", "", "", "m3"), hasControl: true, want: "control",
		},
		{
			name: "the control has a different scorer", baseline: named("", "", "", "s1", ""), candidate: named("", "", "", "s1", ""),
			control: named("", "", "", "s2", ""), hasControl: true, want: "scorer",
		},
	}
	for _, tt := range errors {
		t.Run(tt.name, func(t *testing.T) {
			var control *input.Results
			if tt.hasControl {
				control = &tt.control
			}
			_, err := New(tt.baseline, tt.candidate, control, Options{})
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %v, want an error with %q", err, tt.want)
			}
		})
	}
}

// What is missing, for the verdict not known. By hand: 100 tasks, one run. The baseline fails
// all tasks. The candidate passes 2. Differences: 2 x 1 and 98 x 0. Mean 0.02.
// SD: root((2 x 0.98^2 + 98 x 0.02^2) / 99) = root(1.96/99) = 0.140705.
// Smallest change: 2.801585 x 0.140705 / 10 = 0.039420.
// Tasks for a margin of 0.03: 7.848879 x 0.019798 / 0.0009 = 172.66, so 173.
func TestNext(t *testing.T) {
	baseline := same(100, 0)
	candidate := with(baseline, []float64{1}, 0, 1)
	r := mustNew(t, version(baseline), version(candidate), nil, Options{Margin: 0.03})
	if r.Next == nil {
		t.Fatal("Next = nil for not known")
	}
	// By hand: 2 of 100 tasks go from fail to pass. Mean 0.02, SD^2 = (2 - 100 x 0.0004) / 99 = 0.019798.
	// Smallest change 0.095218: the part that is not in the data is 0.075218, variance
	// 0.019798 + 0.075218 x 0.924782 = 0.089358, n x variance 8.9358. Left side 9.5218. Right side
	// 1.959964 x root(8.9358 + 3.8415) + 0.841621 x root(8.9358) = 7.0060 + 2.5158 = 9.5218.
	// Tasks for 0.03: variance 0.019798 + 0.01 x 0.99 = 0.029698. 328 tasks: left 9.8400, right 9.8500.
	// 329 tasks: left 9.8700, right 9.8619. So 329.
	if math.Abs(r.Next.SmallestChange-0.095218) > 2e-6 || r.Next.Tasks != 329 {
		t.Errorf("SmallestChange = %.6f, Tasks = %d, want 0.095218 and 329", r.Next.SmallestChange, r.Next.Tasks)
	}
	if r.Next.RunsCanHelp {
		t.Errorf("RunsCanHelp = true with one run for each task: the noise is not measured")
	}
	// No margin: there is no size of change that the number of tasks can refer to.
	r = mustNew(t, version(baseline), version(candidate), nil, Options{})
	if r.Next == nil || r.Next.Tasks != 0 || math.Abs(r.Next.SmallestChange-0.095218) > 2e-6 {
		t.Errorf("Next = %+v, want the smallest change only", r.Next)
	}
	// Fewer tasks than the minimum. They give no verdict, so they cannot show a change of any size.
	r = mustNew(t, version(same(9, 0)), version(with(same(9, 1), []float64{0}, 0)), nil, Options{Margin: 0.5})
	if r.Next == nil || r.Next.Tasks != MinTasks || r.Next.SmallestChange != 0 {
		t.Errorf("Next = %+v, want the minimum number of tasks and no smallest change", r.Next)
	}
}

// All tasks have the same difference that is not 0, so the variation of the differences is
// 0. The report must still say what is missing. By hand: 10 tasks, 4 runs, 0 of 4 against
// 1 of 4. The sum is 2.5, which is below 3.84, so the interval holds 0.
// Tasks for a margin of 0.05: it is below the difference in the data, so the variance is 0,
// and the condition is 0.05 x n >= 1.959964 x 1.959964 = 3.841459: 76.8, so 77.
func TestNextWhenAllTasksHaveTheSameDifference(t *testing.T) {
	r := mustNew(t, version(same(10, 0, 0, 0, 0)), version(same(10, 1, 0, 0, 0)), nil, Options{Margin: 0.05})
	if r.Verdict != NotKnown || r.Cause != CauseInterval || r.Next == nil {
		t.Fatalf("verdict = %q (%q), Next = %v, want not known because of the interval", r.Verdict, r.Cause, r.Next)
	}
	if r.Next.Tasks != 77 || r.Next.SmallestChange <= 0 {
		t.Errorf("Next = %+v, want 77 tasks and a smallest change", r.Next)
	}
}
