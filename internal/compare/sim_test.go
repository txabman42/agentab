package compare

import (
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"sync"
	"testing"

	"github.com/txabman42/agentab/internal/input"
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
	carefulLow     = 0.040 // the rule "not too careful"
)

// cell is one shape of data of the grid.
type cell struct {
	index        uint64
	set          string // null, shifted, uneven, lost, continuous, control
	tasks        int
	runsA, runsB int     // runs for each task: baseline, candidate
	mean         float64 // mean score of the baseline
	kind         string  // equal, mixed, break5, break2
	differ       string  // same, swapped, shifted, uneven
	shift        float64 // the true difference of a shifted cell, without the sign
	continuous   bool
	lost         string  // "", both10, cand20
	environment  float64 // control cells: how much the environment changed
}

func (c cell) String() string {
	return fmt.Sprintf("%4d %-10s tasks %3d runs %2d/%-2d mean %.2f %-6s %-7s shift %.3f lost %-6s env %.2f",
		c.index, c.set, c.tasks, c.runsA, c.runsB, c.mean, c.kind, c.differ, c.shift, c.lost, c.environment)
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
	return out
}

// probabilities draws the pass probability of one task for the baseline and for the candidate.
func (c cell) probabilities(rng *rand.Rand) (base, candidate float64) {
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
	not0         int // the interval does not hold 0
	miss         int // the interval does not hold the true difference
	notDifferent int // the verdict is "not different"
	verdict      int // the verdict is "better" or "worse"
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
		if d.Low > 0 || d.High < 0 {
			out.not0++
		}
		if truth < d.Low || truth > d.High {
			out.miss++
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
// tasks, a mean of 0.30 or 0.50, equal numbers of runs, and no lost runs.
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
	want := map[string]int{"null": 700, "shifted": 1050, "uneven": 70, "lost": 240, "continuous": 120, "control": 18}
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
		// counts each run as a unit.
		cells = nil
		for _, c := range all {
			unit := c.differ == "swapped" && c.kind == "mixed" && c.runsA == 4 && c.runsB == 4 && c.mean == 0.50 && c.set == "null"
			if c.index%100 == 0 || c.index == 2180 || unit {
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
		t.Logf("%s | interval not 0 %5.2f%% miss %5.2f%% not different %5.2f%% | better or worse %5.2f%% not known %6.2f%% by a rule %6.2f%%",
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
		default:
			name := "C1 (the interval does not hold 0)"
			if c.set == "control" {
				name = "C7 (the interval does not hold 0, with a control)"
			}
			if r.share(r.not0) > limitAlarm {
				rerun(c, name, func(r rates) int { return r.not0 }, limitAlarmRe)
			}
			// The verdict is never more frequent than the count of C1: the rules after the
			// interval only take verdicts away.
			if r.verdict > r.not0 {
				t.Errorf("%s: %d verdicts of better or worse, and the interval does not hold 0 in %d", c, r.verdict, r.not0)
			}
		}
		if c.careful() {
			lowest, highest = min(lowest, r.share(r.not0)), max(highest, r.share(r.not0))
			// The rule "not too careful" has all its cells in make prove only.
			if prove() && r.share(r.not0) < carefulLow {
				t.Errorf("%s: not too careful: the interval does not hold 0 in %.2f%%, want %.1f%% or more",
					c, 100*r.share(r.not0), 100*carefulLow)
			}
			if r.byRule > 0 {
				t.Errorf("%s: not too careful: %d comparisons are not known by a rule on the data, want 0", c, r.byRule)
			}
		}
	}
	if prove() {
		t.Logf("not too careful: the rate of C1 is %.2f%% to %.2f%% in the cells of the rule", 100*lowest, 100*highest)
	}
}

// C5: the number of tasks that agentab gives as necessary is correct. With that
// number of tasks, a shift of the size of the margin is found in 70% to 90% of the comparisons.
func TestTasksNecessary(t *testing.T) {
	var cells []cell
	for _, c := range gridCells() {
		if c.set == "shifted" && c.tasks == 100 && c.runsA == 4 && c.runsB == 4 && (c.mean == 0.30 || c.mean == 0.50) && c.shift == 0.05 {
			cells = append(cells, c)
		}
	}
	if len(cells) != 4 {
		t.Fatalf("%d cells, want 4", len(cells))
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
			larger := c
			larger.tasks = median
			better := 0
			d = data{}
			for range comparisons {
				r, err := larger.compare(rng, &d)
				if err != nil {
					results[i].err = err
					return
				}
				if r.Verdict == Better {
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
		t.Logf("%s | median of the tasks necessary %d, better with that number %.2f%%", c, r.median, 100*r.rate)
		if r.rate < 0.70 || r.rate > 0.90 {
			t.Errorf("%s: with %d tasks the verdict is better in %.2f%%, want 70%% to 90%%", c, r.median, 100*r.rate)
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
