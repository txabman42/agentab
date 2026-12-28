package stats

import (
	"fmt"
	"math/rand/v2"
	"os"
	"testing"
)

// The simulation test for claim C10 of docs/testing.md: the size that the noise
// report gives for "95% of the differences between two single runs" holds for new runs.
//
// The grid, the limits, and the rules are those of docs/testing.md and of ADR 0007.
// Do not change a limit, the grid, or the seed to make the test pass.

// seedC10 is the constant for the seeds of this test. The seed of a cell is this
// constant and the index of the cell.
const seedC10 = 20261228

// comparisonsC10 is the number of simulated comparisons for each cell.
const comparisonsC10 = 10000

// The limits of claim C10, as shares of the comparisons where the report gives the size.
const (
	// A new pair of single runs has a difference larger than the size in not more than this share.
	maxAboveC10 = 0.07
	// A new pair of single runs has a difference smaller than the size in not more than this share.
	maxBelowC10 = 0.97
	// A cell with fewer comparisons with a size than this has no limit.
	minGivenC10 = 1000
)

// simCell is one cell of the grid: the shape of the data of one version.
type simCell struct {
	index uint64 // the place of the cell in the grid, for the seed
	tasks int
	runs  int
	mean  float64 // the mean score of the version
	kind  string  // the type of task: "equal" or "mixed"
}

func (c simCell) String() string {
	return fmt.Sprintf("tasks=%d runs=%d mean=%.2f %s", c.tasks, c.runs, c.mean, c.kind)
}

// cellsC10 returns the cells of claim C10 in a fixed order:
// 50 tasks or more, 2, 4, or 10 runs for each task, all values of the mean, the two types of task.
func cellsC10() []simCell {
	var cells []simCell
	var index uint64
	for _, tasks := range []int{50, 100, 400} {
		for _, runs := range []int{2, 4, 10} {
			for _, mean := range []float64{0.05, 0.30, 0.50, 0.90, 0.98} {
				for _, kind := range []string{"equal", "mixed"} {
					cells = append(cells, simCell{index: index, tasks: tasks, runs: runs, mean: mean, kind: kind})
					index++
				}
			}
		}
	}
	return cells
}

// drawTasks draws, for each task, the probability that a run passes.
//
//	equal: each task passes with probability mean.
//	mixed: a share c = min(mean, 1 - mean) of the tasks passes with probability 0.5,
//	       a share mean - c/2 always passes, and the others always fail.
func drawTasks(rng *rand.Rand, c simCell) []float64 {
	p := make([]float64, c.tasks)
	share := min(c.mean, 1-c.mean)
	for i := range p {
		if c.kind == "equal" {
			p[i] = c.mean
			continue
		}
		u := rng.Float64()
		switch {
		case u < share:
			p[i] = 0.5
		case u < share+c.mean-share/2:
			p[i] = 1
		}
	}
	return p
}

// drawRun draws the score of one run of a task that passes with probability p.
func drawRun(rng *rand.Rand, p float64) float64 {
	if rng.Float64() < p {
		return 1
	}
	return 0
}

// resultC10 counts the simulated comparisons of one cell.
type resultC10 struct {
	given int // the report gives the size
	above int // of these: the difference of a new pair of single runs is larger than the size
	below int // of these: the difference of a new pair of single runs is smaller than the size

	// For claim C11, of the comparisons where the report gives the numbers:
	share3 float64 // the sum of the shares "3 points or more" of the reports
	true3  int     // the difference of a new pair of single runs is 3 points or more
}

// simulateC10 makes the data of one version many times. Each time it takes the
// size from the noise numbers, then draws one new pair of single runs of the same
// tasks and compares the difference of their mean scores with the size.
func simulateC10(c simCell) resultC10 {
	rng := rand.New(rand.NewPCG(seedC10, c.index))
	var res resultC10
	for range comparisonsC10 {
		p := drawTasks(rng, c)
		tasks := make([][]float64, c.tasks)
		for i := range tasks {
			tasks[i] = make([]float64, c.runs)
			for j := range tasks[i] {
				tasks[i][j] = drawRun(rng, p[i])
			}
		}
		noise := NewNoise(tasks)

		sum := 0.0
		for i := range p {
			sum += drawRun(rng, p[i]) - drawRun(rng, p[i])
		}
		if !noise.Enough {
			continue
		}
		res.given++
		// The two numbers are whole numbers divided by the number of tasks.
		// Compare them as whole numbers, so that rounding cannot change the result.
		diff := int(max(sum, -sum))
		res.share3 += noise.Share3
		if 100*diff >= 3*c.tasks {
			res.true3++
		}
		size := int(noise.Size95*float64(c.tasks) + 0.5)
		switch {
		case diff > size:
			res.above++
		case diff < size:
			res.below++
		}
	}
	return res
}

func TestNoiseSizeHoldsForNewRuns(t *testing.T) {
	all := os.Getenv("AGENTAB_PROVE") != ""
	for _, c := range cellsC10() {
		// make check runs a small fixed part of the grid: the cells with 50 tasks and 2 runs.
		// make prove runs all cells.
		if !all && (c.tasks != 50 || c.runs != 2) {
			continue
		}
		t.Run(c.String(), func(t *testing.T) {
			t.Parallel()
			res := simulateC10(c)
			given := float64(res.given)
			above, below := 0.0, 0.0
			if res.given > 0 {
				above, below = float64(res.above)/given, float64(res.below)/given
			}
			t.Logf("cell %d: size given in %.1f%% of the comparisons, new difference larger in %.2f%%, smaller in %.2f%%",
				c.index, 100*given/comparisonsC10, 100*above, 100*below)

			main := c.tasks >= 100 && (c.mean == 0.30 || c.mean == 0.50)
			if main && res.given != comparisonsC10 {
				t.Errorf("the size is given in %d of %d comparisons, want all", res.given, comparisonsC10)
			}
			if res.given < minGivenC10 {
				return
			}
			if above > maxAboveC10 {
				t.Errorf("a new difference is larger than the size in %.2f%% of the comparisons, limit %.1f%%", 100*above, 100*maxAboveC10)
			}
			if below > maxBelowC10 {
				t.Errorf("a new difference is smaller than the size in %.2f%% of the comparisons, limit %.1f%%", 100*below, 100*maxBelowC10)
			}
		})
	}
}

// The limits of claim C11 (docs/testing.md, ADR 0010), in the unit of a share: 0.03 is 3 points.
const (
	// The reported share "3 points or more" is not more than this below the true share.
	maxBelowC11 = 0.03
	// In the cells with 100 tasks or more and a mean of 0.30 or 0.50, it is also not more than this above.
	maxAboveC11 = 0.03
)

// The simulation test for claim C11: the share "3 points or more" of the noise
// report is not too low, and it is correct where the data show the noise well.
// It uses the cells and the data of C10.
func TestNoiseShareOf3PointsOrMore(t *testing.T) {
	all := os.Getenv("AGENTAB_PROVE") != ""
	for _, c := range cellsC10() {
		if !all && (c.tasks != 50 || c.runs != 2) {
			continue
		}
		t.Run(c.String(), func(t *testing.T) {
			t.Parallel()
			res := simulateC10(c)
			if res.given == 0 {
				t.Logf("cell %d: the share is given in no comparison", c.index)
				return
			}
			reported := res.share3 / float64(res.given)
			truth := float64(res.true3) / float64(res.given)
			t.Logf("cell %d: share given in %.1f%% of the comparisons, reported %.2f%%, true %.2f%%, reported minus true %+.2f points",
				c.index, 100*float64(res.given)/comparisonsC10, 100*reported, 100*truth, 100*(reported-truth))
			if res.given < minGivenC10 {
				return
			}
			if truth-reported > maxBelowC11 {
				t.Errorf("the reported share is %.2f points below the true share, limit %.1f", 100*(truth-reported), 100*maxBelowC11)
			}
			if c.tasks >= 100 && (c.mean == 0.30 || c.mean == 0.50) && reported-truth > maxAboveC11 {
				t.Errorf("the reported share is %.2f points above the true share, limit %.1f", 100*(reported-truth), 100*maxAboveC11)
			}
		})
	}
}
