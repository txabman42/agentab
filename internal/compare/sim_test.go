package compare

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"sync"
	"testing"

	"github.com/txabman42/agentab/internal/input"
	"github.com/txabman42/agentab/internal/stats"
)

// The simulation tests of the comparison: claims C1, C2, C3, C5, and C7 of
// docs/testing.md. The grid and the limits in this file are the grid and the
// limits of that document. Do not change a value here without a change there.
//
// Each simulated comparison goes through New, the function that the command uses.

// seedGrid is the constant of the seeds. The seed of a cell is this constant and
// the index of the cell. The method was selected with a scratch program and a
// different constant, so these tests are a new run.
const seedGrid = 20261229

// simMargin is the margin in all simulation tests.
const simMargin = 0.05

const (
	comparisons      = 10000
	rerunComparisons = 100000
)

// The limits of docs/testing.md.
const (
	limitAlarm     = 0.060 // C1, C2, C7
	limitAlarmRe   = 0.055 // the same, for the second run of a cell near the limit
	limitNotDiff   = 0.032 // C3
	limitNotDiffRe = 0.029
	costLow        = 0.70  // the cost of the method: a true difference of 0.10 with 100 tasks is found
	limitKnown     = 0.080 // C1 in the cells of the known shape above the limit (docs/adr/0019)
)

// cell is one shape of data of the grid.
type cell struct {
	index        uint64
	set          string // null, shifted, uneven, lost, continuous, control, review, known
	tasks        int
	runsA, runsB int     // runs for each task: baseline, candidate
	mean         float64 // mean score of the baseline
	kind         string  // equal, mixed, break5, break2, few, full, two
	differ       string  // same, swapped, shifted, uneven, breaks, breaks01, twosizes
	shift        float64 // the true difference of a shifted cell, without the sign
	continuous   bool
	lost         string  // "", both10, cand20
	environment  float64 // control cells: how much the environment changed
	lambda       float64 // review cells with breaks: the mean number of tasks that break
	spread       float64 // review cells with a continuous score: the standard deviation of the noise
}

func (c cell) String() string {
	out := fmt.Sprintf("%4d %-10s tasks %3d runs %2d/%-2d mean %.2f %-6s %-7s shift %.3f lost %-6s env %.2f",
		c.index, c.set, c.tasks, c.runsA, c.runsB, c.mean, c.kind, c.differ, c.shift, c.lost, c.environment)
	if c.lambda > 0 {
		out += fmt.Sprintf(" breaks %.2f spread %.2f", c.lambda, c.spread)
	}
	if c.set == "known" {
		out += fmt.Sprintf(" q %.3f", c.mean)
	}
	return out
}

func gridCells() []cell {
	allTasks := []int{10, 20, 50, 100, 400}
	allRuns := [][2]int{{1, 1}, {2, 2}, {4, 4}, {10, 10}, {4, 1}, {1, 4}, {4, 2}}
	allMeans := []float64{0.05, 0.30, 0.50, 0.90, 0.98}
	kinds := []string{"equal", "mixed"}
	var out []cell
	add := func(c cell) {
		c.index = uint64(len(out))
		out = append(out, c)
	}
	// Main, no difference: 700 cells.
	for _, differ := range []string{"same", "swapped"} {
		for _, n := range allTasks {
			for _, r := range allRuns {
				for _, m := range allMeans {
					for _, k := range kinds {
						add(cell{set: "null", tasks: n, runsA: r[0], runsB: r[1], mean: m, kind: k, differ: differ})
					}
				}
			}
		}
	}
	// Main, with a difference: 1,050 cells.
	for _, g := range []float64{0.025, 0.05, 0.10} {
		for _, n := range allTasks {
			for _, r := range allRuns {
				for _, m := range allMeans {
					for _, k := range kinds {
						add(cell{set: "shifted", tasks: n, runsA: r[0], runsB: r[1], mean: m, kind: k, differ: "shifted", shift: g})
					}
				}
			}
		}
	}
	// The differences cancel without symmetry: 70 cells.
	for _, population := range []string{"break5", "break2"} {
		for _, n := range allTasks {
			for _, r := range allRuns {
				add(cell{set: "uneven", tasks: n, runsA: r[0], runsB: r[1], kind: population, differ: "uneven"})
			}
		}
	}
	// Lost runs: 240 cells.
	for _, lost := range []string{"both10", "cand20"} {
		for _, differ := range []string{"same", "swapped"} {
			for _, n := range allTasks {
				for _, r := range [][2]int{{2, 2}, {4, 4}, {4, 2}} {
					for _, m := range []float64{0.30, 0.90} {
						for _, k := range kinds {
							add(cell{set: "lost", tasks: n, runsA: r[0], runsB: r[1], mean: m, kind: k, differ: differ, lost: lost})
						}
					}
				}
			}
		}
	}
	// Continuous score: 120 cells.
	for _, differ := range []string{"same", "swapped"} {
		for _, n := range allTasks {
			for _, r := range [][2]int{{1, 1}, {4, 4}, {4, 1}} {
				for _, m := range []float64{0.30, 0.90} {
					for _, k := range kinds {
						add(cell{set: "continuous", tasks: n, runsA: r[0], runsB: r[1], mean: m, kind: k, differ: differ, continuous: true})
					}
				}
			}
		}
	}
	// Change of the environment, with a control: 18 cells.
	for _, n := range []int{50, 100, 400} {
		for _, m := range []float64{0.30, 0.90} {
			for _, e := range []float64{0.03, 0.05, 0.08} {
				add(cell{set: "control", tasks: n, runsA: 4, runsB: 4, mean: m, kind: "equal", differ: "same", environment: e})
			}
		}
	}
	// The shapes that the review of M2 found (docs/adr/0018): 68 cells. The two
	// versions have no difference on average in each of them.
	// Few tasks break (1 to 0) and all others get a little better, with a score
	// between 0 and 1 and little noise: 24 cells.
	for _, n := range []int{100, 400, 2000} {
		for _, lambda := range []float64{2, 4, 6, 13} {
			add(cell{set: "review", tasks: n, runsA: 1, runsB: 1, kind: "few", differ: "breaks", lambda: lambda, continuous: true})
			add(cell{set: "review", tasks: n, runsA: 4, runsB: 4, kind: "few", differ: "breaks", lambda: lambda, continuous: true, spread: 0.02})
		}
	}
	// The same with pass or fail and 50 runs: 4 cells.
	for _, n := range []int{100, 400} {
		for _, lambda := range []float64{3.8, 4} {
			add(cell{set: "review", tasks: n, runsA: 50, runsB: 50, kind: "few", differ: "breaks01", lambda: lambda})
		}
	}
	// Each task changes fully, in a direction that has a probability of 1/2: 12 cells.
	for _, n := range []int{10, 11, 16, 19, 24, 31, 43, 66, 93} {
		add(cell{set: "review", tasks: n, runsA: 1, runsB: 1, kind: "full", differ: "swapped"})
	}
	for _, n := range []int{10, 11, 30} {
		add(cell{set: "review", tasks: n, runsA: 1, runsB: 10, kind: "full", differ: "swapped"})
	}
	// Equal versions with a pass rate near 0 or 1, and many more runs for one version: 18 cells.
	for _, shape := range []struct {
		mean  float64
		tasks int
	}{{0.99, 400}, {0.98, 200}, {0.02, 200}, {0.95, 50}, {0.90, 40}, {0.10, 40}} {
		for _, r := range [][2]int{{50, 1}, {1, 50}, {20, 1}} {
			add(cell{set: "review", tasks: shape.tasks, runsA: r[0], runsB: r[1], mean: shape.mean, kind: "equal", differ: "same"})
		}
	}
	// Each task changes almost fully, with scores that are not 0 or 1: 10 cells.
	for _, n := range []int{22, 24, 31, 36, 43, 50, 66, 93, 137, 204} {
		add(cell{set: "review", tasks: n, runsA: 1, runsB: 1, kind: "full", differ: "swapped", continuous: true})
	}
	// The known shape above the limit (docs/adr/0019): 11 cells, with their own limit.
	// A share q of the tasks goes from 1 to 0, and each other task goes from 0 to
	// q / (1 - q), with one run and no noise. q is the mean score of the baseline. Each
	// number of tasks has the q with the highest rate by the exact calculation of the
	// review that found the shape (docs/adr/0018).
	for _, shape := range []struct {
		tasks int
		q     float64
	}{{15, 0.455}, {19, 0.435}, {20, 0.470}, {24, 0.450}, {29, 0.460}, {36, 0.470}, {43, 0.475}, {50, 0.435}, {66, 0.420}, {93, 0.455}, {137, 0.470}} {
		add(cell{set: "known", tasks: shape.tasks, runsA: 1, runsB: 1, mean: shape.q, kind: "two", differ: "twosizes", continuous: true})
	}
	return out
}

// probabilities draws the pass probability of one task for the baseline and for the candidate.
func (c cell) probabilities(rng *rand.Rand) (base, candidate float64) {
	switch {
	case c.differ == "breaks":
		// A share q of the tasks goes from 1 to 0. The others go from 0.5 up by q / (1 - q).
		q := c.lambda / float64(c.tasks)
		if rng.Float64() < q {
			return 1, 0
		}
		return 0.5, 0.5 + q/(1-q)
	case c.differ == "breaks01":
		// A share q goes from 1 to 0, and 20 times that share goes from 0 to 0.05.
		q := c.lambda / float64(c.tasks)
		u := rng.Float64()
		switch {
		case u < q:
			return 1, 0
		case u < 21*q:
			return 0, 0.05
		case u < 0.6:
			return 1, 1
		}
		return 0, 0
	case c.differ == "twosizes":
		if rng.Float64() < c.mean {
			return 1, 0
		}
		return 0, c.mean / (1 - c.mean)
	case c.kind == "full" && c.continuous:
		// The two scores are in the last 0.001 before 0 and before 1.
		low, high := 0.001*rng.Float64(), 1-0.001*rng.Float64()
		if rng.Float64() < 0.5 {
			return low, high
		}
		return high, low
	case c.kind == "full":
		if rng.Float64() < 0.5 {
			return 0, 1
		}
		return 1, 0
	}
	if c.differ == "uneven" {
		// The shares of the tasks that go from 1 to 0, that go from 0 to 0.25, and that stay at 1.
		small, some, pass := 0.05, 0.20, 0.40
		if c.kind == "break2" {
			small, some, pass = 0.02, 0.08, 0.45
		}
		u := rng.Float64()
		switch {
		case u < small:
			return 1, 0
		case u < small+some:
			return 0, 0.25
		case u < small+some+pass:
			return 1, 1
		}
		return 0, 0
	}
	// The direction of a gap or a shift is up if the mean is 0.50 or less.
	up := c.mean <= 0.5
	gap := c.shift
	if c.differ == "swapped" {
		gap = 0.10
	}
	var second float64
	if c.kind == "equal" {
		base = c.mean
		second = base - gap
		if up {
			second = base + gap
		}
	} else {
		// mixed: a share of the tasks passes with probability 0.5, a share always passes,
		// and the others always fail. A share gap of all tasks changes from always fail to
		// always pass, or the reverse.
		share := min(c.mean, 1-c.mean)
		edge := share + c.mean - share/2
		u := rng.Float64()
		switch {
		case u < share:
			base = 0.5
		case u < edge:
			base = 1
		}
		second = base
		if up && u >= edge && u < edge+gap {
			second = 1
		}
		if !up && u >= edge-gap && u < edge {
			second = 0
		}
	}
	switch c.differ {
	case "same":
		return base, base
	case "swapped":
		if rng.Float64() < 0.5 {
			return second, base
		}
	}
	return base, second
}

// truth is the true difference of the cell.
func (c cell) truth() float64 {
	if c.differ != "shifted" {
		return 0
	}
	if c.mean <= 0.5 {
		return c.shift
	}
	return -c.shift
}

func (c cell) score(rng *rand.Rand, p float64) float64 {
	if c.continuous && (c.set == "review" || c.set == "known") {
		// A task that breaks has the scores 1 and 0 with no noise.
		if p == 0 || p == 1 || c.spread == 0 {
			return p
		}
		return min(1, max(0, p+c.spread*rng.NormFloat64()))
	}
	if c.continuous {
		return min(1, max(0, p+0.15*rng.NormFloat64()))
	}
	if p >= 1 || (p > 0 && rng.Float64() < p) {
		return 1
	}
	return 0
}

// simIDs are the identifiers of the simulated tasks, in their order.
var simIDs = func() []string {
	out := make([]string, 4000)
	for i := range out {
		out[i] = fmt.Sprintf("t%04d", i)
	}
	return out
}()

// data has the results of one simulated comparison. Its memory is used again for
// the next comparison of the cell.
type data struct {
	baseline, candidate, control input.Results
	scores                       []float64
}

// draw makes the results of one comparison in d: the baseline, the candidate,
// and for a cell with a control also the control.
func (c cell) draw(rng *rand.Rand, d *data) {
	lostA, lostB := 0.0, 0.0
	switch c.lost {
	case "both10":
		lostA, lostB = 0.10, 0.10
	case "cand20":
		lostB = 0.20
	}
	if d.baseline.Tasks == nil {
		d.baseline.Tasks = make([]input.Task, c.tasks)
		d.candidate.Tasks = make([]input.Task, c.tasks)
		d.control.Tasks = make([]input.Task, c.tasks)
		d.scores = make([]float64, c.tasks*(c.runsA+2*c.runsB))
	}
	buf := d.scores
	runs := func(task *input.Task, id string, n int, p, lost float64) {
		*task = input.Task{ID: id, Files: 1, Scores: buf[:0:n]}
		buf = buf[n:]
		for range n {
			s := c.score(rng, p)
			if lost > 0 && rng.Float64() < lost {
				task.Lost++
				continue
			}
			task.Scores = append(task.Scores, s)
		}
	}
	for i := range c.tasks {
		pa, pb := c.probabilities(rng)
		runs(&d.baseline.Tasks[i], simIDs[i], c.runsA, pa, lostA)
		runs(&d.candidate.Tasks[i], simIDs[i], c.runsB, pb+c.environment, lostB)
		if c.set == "control" {
			// The control: the baseline in the environment of the candidate, with the runs of the candidate.
			runs(&d.control.Tasks[i], simIDs[i], c.runsB, pa+c.environment, 0)
		}
	}
}

// compare makes one simulated comparison of the cell.
func (c cell) compare(rng *rand.Rand, d *data) (Report, error) {
	c.draw(rng, d)
	var control *input.Results
	if c.set == "control" {
		control = &d.control
	}
	return New(d.baseline, d.candidate, control, Options{Margin: simMargin})
}

// rates are the counts of one cell.
type rates struct {
	n            int
	not0         int // the verdict with no margin is better or worse, before the rule for lost runs
	miss         int // the interval does not hold the true difference
	notDifferent int // the verdict is "not different"
	verdict      int // the verdict is "better" or "worse"
	found        int // the verdict is in the direction of the true difference
	notKnown     int // the verdict is "not known"
	byRule       int // "not known" by a rule on the data: too few tasks, or no task has a difference
	noInterval   int // New gave an error: no task has a score in the two versions
}

func (r rates) share(count int) float64 { return float64(count) / float64(r.n) }

func (c cell) run(n int) rates {
	rng := rand.New(rand.NewPCG(seedGrid, c.index)) //nolint:gosec // A simulation needs a fixed seed, not a secret.
	truth := c.truth()
	out := rates{n: n}
	var d data
	for range n {
		r, err := c.compare(rng, &d)
		if err != nil {
			out.noInterval++
			continue
		}
		d := r.Difference
		if v, _ := Decide(d, 0); v == Better || v == Worse {
			out.not0++
		}
		if truth < d.Low || truth > d.High {
			out.miss++
		}
		if truth > 0 && r.Verdict == Better || truth < 0 && r.Verdict == Worse {
			out.found++
		}
		switch r.Verdict {
		case NotDifferent:
			out.notDifferent++
		case Better, Worse:
			out.verdict++
		case NotKnown:
			out.notKnown++
			if r.Cause == CauseFewTasks || r.Cause == CauseNoDifference {
				out.byRule++
			}
		}
	}
	return out
}

// runCells runs the cells on all processors and returns the rates in the order of the cells.
func runCells(cells []cell, n int) []rates {
	out := make([]rates, len(cells))
	next := make(chan int)
	var wg sync.WaitGroup
	for range runtime.NumCPU() {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				out[i] = cells[i].run(n)
			}
		}()
	}
	for i := range cells {
		next <- i
	}
	close(next)
	wg.Wait()
	return out
}

// prove reports if all cells run (make prove). If not, a small fixed part runs.
func prove() bool { return os.Getenv("AGENTAB_PROVE") != "" }

// careful reports if the rule "not too careful" applies to the cell: 100 or more
// tasks, a mean of 0.30 or 0.50, equal numbers of runs, and no lost runs. In these
// cells, no comparison is "not known" by a rule on the data. The rule had a floor
// for the rate of C1 (4.0%). TestCost is in its place (docs/adr/0019).
func (c cell) careful() bool {
	return (c.set == "null" || c.set == "continuous") && c.tasks >= 100 && (c.mean == 0.30 || c.mean == 0.50) && c.runsA == c.runsB
}

func TestGrid(t *testing.T) {
	all := gridCells()
	// The numbers of cells of docs/testing.md.
	counts := map[string]int{}
	for _, c := range all {
		counts[c.set]++
	}
	want := map[string]int{"null": 700, "shifted": 1050, "uneven": 70, "lost": 240, "continuous": 120, "control": 18, "review": 68, "known": 11}
	for set, n := range want {
		if counts[set] != n {
			t.Fatalf("the set %s has %d cells, want %d", set, counts[set], n)
		}
	}
	cells := all
	if !prove() {
		// A small fixed part for make check: each 100th cell, the first cell with a control,
		// and 5 cells of case 2 of the invariant where the versions differ much on single
		// tasks (swapped, mixed, 4 runs, a mean of 0.50). These 5 cells find a method that
		// counts each run as a unit. Also 21 cells of the review of M2: those with 40
		// tasks or fewer, and those with 100 tasks where 2 tasks break on average. And
		// 2 cells of the known shape above the limit: 15 and 20 tasks.
		cells = nil
		for _, c := range all {
			unit := c.differ == "swapped" && c.kind == "mixed" && c.runsA == 4 && c.runsB == 4 && c.mean == 0.50 && c.set == "null"
			review := c.set == "review" && (c.tasks <= 40 || c.tasks == 100 && c.lambda == 2)
			known := c.set == "known" && (c.tasks == 15 || c.tasks == 20)
			if c.index%100 == 0 || c.index == 2180 || unit || review || known {
				cells = append(cells, c)
			}
		}
	}
	results := runCells(cells, comparisons)

	// A cell above a limit runs again with more comparisons and the same seed.
	rerun := func(c cell, name string, count func(rates) int, limit float64) {
		again := c.run(rerunComparisons)
		rate := again.share(count(again))
		if rate > limit {
			t.Errorf("%s: %s is above the limit also in the second run: %.2f%% of %d comparisons (limit %.1f%%)",
				c, name, 100*rate, again.n, 100*limit)
			return
		}
		t.Logf("%s: %s was above the limit, and the second run passes: %.2f%% of %d comparisons", c, name, 100*rate, again.n)
	}
	lowest, highest := 1.0, 0.0
	for i, c := range cells {
		r := results[i]
		t.Logf("%s | better or worse with no margin %5.2f%% miss %5.2f%% not different %5.2f%% | better or worse %5.2f%% not known %6.2f%% by a rule %6.2f%%",
			c, 100*r.share(r.not0), 100*r.share(r.miss), 100*r.share(r.notDifferent),
			100*r.share(r.verdict), 100*r.share(r.notKnown), 100*r.share(r.byRule))
		if r.noInterval > 0 {
			t.Logf("%s: %d comparisons had no task with a score in the two versions", c, r.noInterval)
		}
		switch c.set {
		case "shifted":
			if r.share(r.miss) > limitAlarm {
				rerun(c, "C2 (the interval does not hold the true difference)", func(r rates) int { return r.miss }, limitAlarmRe)
			}
			if c.shift >= simMargin && r.share(r.notDifferent) > limitNotDiff {
				rerun(c, "C3 (not different)", func(r rates) int { return r.notDifferent }, limitNotDiffRe)
			}
		case "known":
			// The known shape has its own limit, and no second run (docs/adr/0019).
			if r.share(r.not0) > limitKnown {
				t.Errorf("%s: the known shape: better or worse with no margin in %.2f%% of %d comparisons (limit %.1f%%)",
					c, 100*r.share(r.not0), r.n, 100*limitKnown)
			}
		default:
			name := "C1 (better or worse with no margin)"
			if c.set == "control" {
				name = "C7 (better or worse with no margin, with a control)"
			}
			if r.share(r.not0) > limitAlarm {
				rerun(c, name, func(r rates) int { return r.not0 }, limitAlarmRe)
			}
			// The verdict is never more frequent than the count of C1: the margin and the
			// rule for lost runs only take verdicts away.
			if r.verdict > r.not0 {
				t.Errorf("%s: %d verdicts of better or worse, and %d with no margin", c, r.verdict, r.not0)
			}
		}
		if c.careful() {
			lowest, highest = min(lowest, r.share(r.not0)), max(highest, r.share(r.not0))
			if r.byRule > 0 {
				t.Errorf("%s: not too careful: %d comparisons are not known by a rule on the data, want 0", c, r.byRule)
			}
		}
	}
	if prove() {
		t.Logf("not too careful: the rate of C1 is %.2f%% to %.2f%% in the cells of the rule (information: the rule has no limit for it)", 100*lowest, 100*highest)
	}
}

// The cost of the method (docs/adr/0019): a method can keep C1 and be of no use,
// because it almost never gives a verdict. In the 70 cells with a true difference
// of 0.10 and 100 tasks, the verdict is in the direction of the true difference in
// 70% or more of the comparisons, as the mean of the cells.
func TestCost(t *testing.T) {
	if !prove() {
		t.Skip("the test for the cost runs all its 70 cells, in make prove only")
	}
	var cells []cell
	for _, c := range gridCells() {
		if c.set == "shifted" && c.tasks == 100 && c.shift == 0.10 {
			cells = append(cells, c)
		}
	}
	if len(cells) != 70 {
		t.Fatalf("%d cells, want 70", len(cells))
	}
	found, verdict := 0.0, 0.0
	for i, r := range runCells(cells, comparisons) {
		t.Logf("%s | the verdict is in the direction of the true difference %5.2f%%, better or worse %5.2f%%",
			cells[i], 100*r.share(r.found), 100*r.share(r.verdict))
		found += r.share(r.found) / float64(len(cells))
		verdict += r.share(r.verdict) / float64(len(cells))
	}
	t.Logf("a true difference of 0.10 with 100 tasks: found in %.2f%% of the comparisons, better or worse in %.2f%% (the mean of %d cells)",
		100*found, 100*verdict, len(cells))
	if found < costLow {
		t.Errorf("a true difference of 0.10 with 100 tasks is found in %.2f%% of the comparisons (the mean of %d cells), want %.0f%% or more",
			100*found, len(cells), 100*costLow)
	}
}

// C5: the number of tasks that agentab gives as necessary is correct. With that
// number of tasks, a shift of the size of the margin is found in 70% to 90% of the comparisons.
func TestTasksNecessary(t *testing.T) {
	// The 4 cells of the claim.
	claim := func(c cell) bool {
		return c.runsA == 4 && c.runsB == 4 && (c.mean == 0.30 || c.mean == 0.50)
	}
	var cells []cell
	for _, c := range gridCells() {
		// make prove also runs the other 66 cells with 100 tasks and a shift of 0.05,
		// for the lower limit (the review of M2).
		if c.set == "shifted" && c.tasks == 100 && c.shift == 0.05 && (claim(c) || prove()) {
			cells = append(cells, c)
		}
	}
	if want := map[bool]int{false: 4, true: 70}[prove()]; len(cells) != want {
		t.Fatalf("%d cells, want %d", len(cells), want)
	}
	type result struct {
		median int
		rate   float64
		err    error
	}
	results := make([]result, len(cells))
	var wg sync.WaitGroup
	for i, c := range cells {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// The number of tasks that each comparison gives as necessary for the margin.
			rng := rand.New(rand.NewPCG(seedGrid, c.index)) //nolint:gosec // A simulation needs a fixed seed, not a secret.
			necessary := make([]int, 0, comparisons)
			var d data
			for range comparisons {
				r, err := c.compare(rng, &d)
				if err != nil {
					results[i].err = err
					return
				}
				necessary = append(necessary, r.Difference.TasksFor(simMargin))
			}
			slices.Sort(necessary)
			median := necessary[len(necessary)/2]
			// The same cell with that number of tasks.
			if median > len(simIDs) {
				results[i].err = fmt.Errorf("%s: the median of the tasks necessary is %d, more than the test can simulate", c, median)
				return
			}
			larger := c
			larger.tasks = median
			found := Better
			if c.truth() < 0 {
				found = Worse
			}
			better := 0
			d = data{}
			for range comparisons {
				r, err := larger.compare(rng, &d)
				if err != nil {
					results[i].err = err
					return
				}
				if r.Verdict == found {
					better++
				}
			}
			results[i] = result{median: median, rate: float64(better) / comparisons}
		}()
	}
	wg.Wait()
	for i, c := range cells {
		r := results[i]
		if r.err != nil {
			t.Fatal(r.err)
		}
		t.Logf("%s | median of the tasks necessary %d, found with that number %.2f%%", c, r.median, 100*r.rate)
		if r.rate < 0.70 {
			t.Errorf("%s: with %d tasks the change is found in %.2f%%, want 70%% or more", c, r.median, 100*r.rate)
		}
		if claim(c) && r.rate > 0.90 {
			t.Errorf("%s: with %d tasks the change is found in %.2f%%, want 70%% to 90%%", c, r.median, 100*r.rate)
		}
	}
}

// knownRate returns the rate of better plus worse in the known shape
// (docs/adr/0019) with n tasks, by an exact calculation with no random numbers.
// k of the n tasks go from 1 to 0, and the others go from 0 to q / (1 - q), with
// one run. The mean difference is 0 on average. The number k has a binomial
// distribution, and the verdict for each k comes from the code of the comparison.
func knownRate(n int, q float64) float64 {
	logFactorial := func(x int) float64 {
		v, _ := math.Lgamma(float64(x + 1))
		return v
	}
	gain := q / (1 - q)
	pairs := make([]stats.Pair, n)
	rate := 0.0
	for k := 0; k <= n; k++ {
		for i := range pairs {
			pairs[i] = stats.Pair{Baseline: []float64{0}, Candidate: []float64{gain}}
			if i < k {
				pairs[i] = stats.Pair{Baseline: []float64{1}, Candidate: []float64{0}}
			}
		}
		if v, _ := Decide(stats.NewDifference(pairs), 0); v == Better || v == Worse {
			rate += math.Exp(logFactorial(n) - logFactorial(k) - logFactorial(n-k) +
				float64(k)*math.Log(q) + float64(n-k)*math.Log(1-q))
		}
	}
	return rate
}

// C1 in the known shape for each number of tasks, not only for the 11 cells of the
// grid: the highest exact rate over the share q of the tasks that break, from 0.250
// to 0.499 in steps of 0.001. The limit is the limit of the known shape. The test
// also prints which numbers of tasks are above the limit of the other shapes.
func TestKnownShapeExact(t *testing.T) {
	// make check runs 20 tasks, the number with the highest rate. make prove runs 10 to 110 tasks.
	first, last := 20, 20
	if prove() {
		first, last = 10, 110
	}
	type result struct{ rate, q float64 }
	// The 250 values of q of one number of tasks are divided into 10 parts, so that
	// one number of tasks also uses all processors.
	const parts, size = 10, 25
	found := make([]result, (last-first+1)*parts)
	var wg sync.WaitGroup
	limit := make(chan struct{}, runtime.GOMAXPROCS(0))
	for p := range found {
		wg.Add(1)
		go func() {
			defer wg.Done()
			limit <- struct{}{}
			defer func() { <-limit }()
			n := first + p/parts
			for i := p % parts * size; i < (p%parts+1)*size; i++ {
				q := 0.250 + 0.001*float64(i)
				if rate := knownRate(n, q); rate > found[p].rate {
					found[p] = result{rate, q}
				}
			}
		}()
	}
	wg.Wait()
	// The parts are in the order of q, so the first of two equal rates is kept.
	results := make([]result, last-first+1)
	for p, r := range found {
		if r.rate > results[p/parts].rate {
			results[p/parts] = r
		}
	}
	var above []int
	highest, highestTasks := result{}, 0
	for n := first; n <= last; n++ {
		r := results[n-first]
		t.Logf("known shape, exact: tasks %3d | highest rate %.2f%% at q %.3f", n, 100*r.rate, r.q)
		if r.rate > limitKnown {
			t.Errorf("the known shape with %d tasks and q %.3f: better or worse in %.2f%% by an exact calculation (limit %.1f%%)",
				n, r.q, 100*r.rate, 100*limitKnown)
		}
		if r.rate > limitAlarm {
			above = append(above, n)
		}
		if r.rate > highest.rate {
			highest, highestTasks = r, n
		}
	}
	t.Logf("known shape, exact: %d of the %d numbers of tasks from %d to %d are above %.1f%%: %v",
		len(above), last-first+1, first, last, 100*limitAlarm, above)
	t.Logf("known shape, exact: the highest rate is %.2f%%, with %d tasks and q %.3f", 100*highest.rate, highestTasks, highest.q)
}

// The points of the normal distribution in the condition of docs/adr/0015.
const (
	simZ   = 1.959964 // 97.5% is below this point
	simZ80 = 0.841621 // 80% is below this point
)

// runsShape is one shape of data for the test of the number of runs. The true
// difference has the size of the margin.
type runsShape struct {
	index       uint64
	tasks, runs int
	margin      float64
	kind        string // spread, carry, half, rare, single, few
}

func (s runsShape) String() string {
	return fmt.Sprintf("%-6s tasks %3d runs %d margin %.2f", s.kind, s.tasks, s.runs, s.margin)
}

// probabilities draws the pass probability of one task for the baseline and for the candidate.
func (s runsShape) probabilities(rng *rand.Rand, task int) (base, candidate float64) {
	switch s.kind {
	case "carry":
		// A share of the tasks goes from 0.5 to 1. The others do not change.
		if rng.Float64() < s.margin/0.5 {
			return 0.5, 1
		}
		return 0.5, 0.5
	case "half":
		// Each second task always passes. The others go up by two times the margin.
		if task%2 == 0 {
			return 1, 1
		}
		return 0.4, 0.4 + 2*s.margin
	case "rare":
		// A share of the tasks goes from 0.9 to 0. The others do not change.
		if rng.Float64() < s.margin/0.9 {
			return 0.9, 0
		}
		return 0.9, 0.9
	case "few":
		// A quarter of the tasks goes from 0.45 up by 4 times the margin. The others
		// always fail.
		if rng.Float64() < 0.25 {
			return 0.45, 0.45 + 4*s.margin
		}
		return 0, 0
	case "single":
		// 0.7 of the tasks always fail, and they have one run (see compare). 0.2 go
		// from 0.3 to 0.8, and 0.1 go from 0.7 to 0.2. The mean difference is 0.05.
		switch x := rng.Float64(); {
		case x < 0.7:
			return 0, 0
		case x < 0.9:
			return 0.3, 0.8
		}
		return 0.7, 0.2
	}
	// spread: each task goes up by the margin.
	return 0.5, 0.5 + s.margin
}

// variances returns the two parts of the true variance of a task difference: the
// variation between the tasks, and the noise of the runs with one run for each task.
func (s runsShape) variances() (between, noise float64) {
	m := s.margin
	switch s.kind {
	case "carry":
		share := m / 0.5
		return share * (1 - share) * 0.25, 0.25 + (1-share)*0.25
	case "half":
		return m * m, (0.4*0.6 + (0.4+2*m)*(0.6-2*m)) / 2
	case "rare":
		share := m / 0.9
		return share * (1 - share) * 0.81, 0.09 + (1-share)*0.09
	case "few":
		// The differences are 4m for a quarter of the tasks and 0 for the others:
		// 0.25 x (4m)^2 - m^2. Only a quarter of the tasks has noise.
		p := 0.45 + 4*m
		return 3 * m * m, 0.25 * (0.45*0.55 + p*(1-p))
	case "single":
		// The differences are 0, +0.5, and -0.5 for 0.7, 0.2, and 0.1 of the tasks:
		// 0.3 x 0.25 - 0.05^2. Only 0.3 of the tasks have noise: 0.3 x 0.7 + 0.8 x 0.2
		// for each of them, so the number of runs of the other tasks has no effect.
		return 0.3*0.25 - 0.05*0.05, 0.3 * (0.3*0.7 + 0.8*0.2)
	}
	return 0, 0.25 + (0.5+m)*(0.5-m)
}

// sufficient reports if the tasks of the shape find the true difference in 80% of
// the cases with this number of runs for each task: the condition of
// docs/adr/0015 with the true variances. runs = 0 is a number of runs with no limit.
func (s runsShape) sufficient(runs float64) bool {
	between, noise := s.variances()
	squares := float64(s.tasks) * between
	if runs > 0 {
		squares += float64(s.tasks) * noise / runs
	}
	return s.margin*float64(s.tasks) >= simZ*math.Sqrt(squares+simZ*simZ)+simZ80*math.Sqrt(squares)
}

// compare makes one simulated comparison of the shape with this number of runs.
// In the kind single, the tasks that always fail have one run in the files of
// the shape. Their runs are multiplied by the same number as the runs of the
// other tasks.
func (s runsShape) compare(rng *rand.Rand, runs int) (Report, error) {
	baseline := input.Results{Tasks: make([]input.Task, s.tasks)}
	candidate := input.Results{Tasks: make([]input.Task, s.tasks)}
	scores := make([]float64, 2*s.tasks*runs)
	draw := func(p float64, n int) []float64 {
		out := scores[:n:n]
		scores = scores[n:]
		for i := range out {
			if rng.Float64() < p {
				out[i] = 1
			}
		}
		return out
	}
	for i := range s.tasks {
		pa, pb := s.probabilities(rng, i)
		n := runs
		if s.kind == "single" && pa == 0 {
			n = max(runs/s.runs, 1)
		}
		baseline.Tasks[i] = input.Task{ID: simIDs[i], Files: 1, Scores: draw(pa, n)}
		candidate.Tasks[i] = input.Task{ID: simIDs[i], Files: 1, Scores: draw(pb, n)}
	}
	return New(baseline, candidate, nil, Options{Margin: s.margin})
}

// C5 for the runs: the number by which agentab says to multiply the runs is not too
// small. A number is too small when the tasks of the shape, with that number of
// runs and the true variances, do not find the true difference in 80% of the cases.
// That is also so for each number in a shape where no number of runs is sufficient.
// The planned rate is 2.5%, and the limit is the limit of C3.
//
// The second check does not use the true variances of the test: each time agentab
// gives a number, one new comparison has that number of runs. In a shape where a
// number of runs is sufficient, the new comparison finds the difference in 70% or
// more. This check does not find the fault of the first form of the number
// (docs/adr/0015): the lowest rate with that form is 71.18%. The first check finds
// it. A shape where no number of runs is sufficient is not in the second check,
// because each number of such a shape is too small in the first check.
func TestRunsNecessary(t *testing.T) {
	var shapes []runsShape
	var index uint64
	for _, tasks := range []int{40, 60, 100, 200, 400} {
		for _, runs := range []int{2, 4} {
			for _, margin := range []float64{0.10, 0.15, 0.20} {
				for _, kind := range []string{"spread", "carry", "half", "rare"} {
					// make check runs the 8 shapes with 60 tasks and a margin of 0.10.
					if prove() || (tasks == 60 && margin == 0.10) {
						shapes = append(shapes, runsShape{index, tasks, runs, margin, kind})
					}
					index++
				}
			}
		}
	}
	// Shapes where the tasks that always fail have a single run (finding R5-01 of the
	// second review of M3). The noise is then measured on the tasks with noise only,
	// and it is not the noise of all tasks. No number of runs is sufficient in these
	// shapes. make check runs the shape with 100 tasks and 2 runs.
	for _, tasks := range []int{100, 200} {
		for _, runs := range []int{2, 4} {
			if prove() || (tasks == 100 && runs == 2) {
				shapes = append(shapes, runsShape{index, tasks, runs, 0.05, "single"})
			}
			index++
		}
	}
	// Shapes where few tasks have noise, and all tasks have the same runs (finding
	// R5-02 of the second review of M3). Most task differences are then exactly 0,
	// and the variance of the differences changes more between two comparisons than
	// with a normal distribution. make check runs the shape with 100 tasks and 2 runs.
	for _, size := range []struct {
		tasks  int
		margin float64
	}{{100, 0.05}, {200, 0.05}, {200, 0.03}, {400, 0.03}} {
		for _, runs := range []int{2, 4} {
			if prove() || (size.tasks == 100 && runs == 2) {
				shapes = append(shapes, runsShape{index, size.tasks, runs, size.margin, "few"})
			}
			index++
		}
	}
	if want := map[bool]int{false: 10, true: 132}[prove()]; len(shapes) != want {
		t.Fatalf("%d shapes, want %d", len(shapes), want)
	}
	// More runs than this change the noise by an amount that has no effect.
	const mostRuns = 2000
	// The second check needs this number of comparisons that give a number of runs.
	const leastNumbers = 200
	type result struct {
		gave, small, found int
		median             float64
		err                error
	}
	results := make([]result, len(shapes))
	var wg sync.WaitGroup
	limit := make(chan struct{}, runtime.GOMAXPROCS(0))
	for i, s := range shapes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			limit <- struct{}{}
			defer func() { <-limit }()
			// The seeds of the grid use the indexes below 100,000.
			rng := rand.New(rand.NewPCG(seedGrid, 100000+s.index)) //nolint:gosec // A simulation needs a fixed seed, not a secret.
			found := Better
			if s.kind == "rare" {
				found = Worse
			}
			var factors []float64
			res := &results[i]
			for range comparisons {
				r, err := s.compare(rng, s.runs)
				if err != nil {
					res.err = err
					return
				}
				if r.Verdict != NotKnown || r.Next == nil || !r.Next.RunsCanHelp {
					continue
				}
				res.gave++
				factors = append(factors, r.Next.RunsFactor)
				runs := r.Next.RunsFactor * float64(s.runs)
				if !s.sufficient(runs) {
					res.small++
				}
				again, err := s.compare(rng, int(min(math.Ceil(runs), mostRuns)))
				if err != nil {
					res.err = err
					return
				}
				if again.Verdict == found {
					res.found++
				}
			}
			if len(factors) > 0 {
				slices.Sort(factors)
				res.median = factors[len(factors)/2]
			}
		}()
	}
	wg.Wait()
	for i, s := range shapes {
		r := results[i]
		if r.err != nil {
			t.Fatal(r.err)
		}
		possible := "a number of runs is sufficient"
		if !s.sufficient(0) {
			possible = "no number of runs is sufficient"
		}
		small := float64(r.small) / comparisons
		line := fmt.Sprintf("%s | %s | a number in %5.2f%% of the comparisons, too small in %5.2f%%", s, possible, 100*float64(r.gave)/comparisons, 100*small)
		if r.gave > 0 {
			line += fmt.Sprintf(" | median %.1f, found with the number %.2f%% of %d", r.median, 100*float64(r.found)/float64(r.gave), r.gave)
		}
		t.Log(line)
		if small > limitNotDiff {
			t.Errorf("%s: the number of runs is too small in %.2f%% of the comparisons, want not more than %.1f%%", s, 100*small, 100*limitNotDiff)
		}
		if s.sufficient(0) && r.gave >= leastNumbers && float64(r.found) < costLow*float64(r.gave) {
			t.Errorf("%s: with the number of runs the change is found in %.2f%% of %d comparisons, want %.0f%% or more",
				s, 100*float64(r.found)/float64(r.gave), r.gave, 100*costLow)
		}
	}
}

// The time of one comparison of 400 tasks with 10 runs for each version:
// go test -bench New400 -run '^$' ./internal/compare/
func BenchmarkNew400(b *testing.B) {
	c := cell{tasks: 400, runsA: 10, runsB: 10, mean: 0.5, kind: "mixed", differ: "swapped"}
	rng := rand.New(rand.NewPCG(seedGrid, 0)) //nolint:gosec // A simulation needs a fixed seed, not a secret.
	var d data
	c.draw(rng, &d)
	for b.Loop() {
		if _, err := New(d.baseline, d.candidate, nil, Options{Margin: simMargin}); err != nil {
			b.Fatal(err)
		}
	}
}
