package compare

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/txabman42/agentab/internal/input"
)

// The shapes of real results as cells of the simulation: claims C1, C2, and C5 of
// docs/testing.md on draws from real pairs of versions (layer 3 of that document).
//
// The test runs only when AGENTAB_REAL has the path of a file that
// validation/checks/cells_input.py made from public results. The repository does
// not hold such data, so `make check` and `make prove` do not run this test.
//
// A real pair is a population of tasks: each task has the real runs of the two
// versions. A simulated comparison draws tasks from it with replacement. So the
// test shows what more tasks of the same kind give. It does not show new tasks.
// Each simulated comparison goes through New, the function that the command uses.

// seedReal is the constant of the seeds. The seed of a cell is this constant and
// the index of the cell.
const seedReal = 20261230

// The numbers of tasks of the cells.
var (
	realShapeTasks = []int{20, 50, 100, 400}
	realDrawTasks  = []int{50, 100, 400}
)

const (
	// realMinChange is the smallest difference of a pair for the check of C5. A
	// smaller difference needs more tasks than the test can simulate.
	realMinChange = 0.05
	// realMaxTasks is the largest number of tasks that the test simulates.
	realMaxTasks = 20000
)

// realPair is one pair of versions of the input file. Tasks has, for each task
// with a score in the two versions, the scores of the baseline and the scores of
// the candidate.
type realPair struct {
	Baseline  string         `json:"baseline"`
	Candidate string         `json:"candidate"`
	Tasks     [][2][]float64 `json:"tasks"`

	mean  float64      // the mean of the task differences
	moved [][2]float64 // one score for each version, see newRealPair
}

// newRealPair calculates the mean difference of the pair and its moved form.
//
// The moved form has no difference on average and no symmetry. The difference d of
// each task becomes (d - mean) / (1 + |mean|). The division keeps each difference
// in the range from -1 to 1. A task is then one run with a score for each version:
// 0 and the difference, or the difference without its sign and 0.
func newRealPair(p realPair) realPair {
	diffs := make([]float64, len(p.Tasks))
	for i, task := range p.Tasks {
		diffs[i] = mean(task[1]) - mean(task[0])
		p.mean += diffs[i] / float64(len(p.Tasks))
	}
	p.moved = make([][2]float64, len(diffs))
	for i, d := range diffs {
		m := (d - p.mean) / (1 + math.Abs(p.mean))
		p.moved[i] = [2]float64{max(-m, 0), max(m, 0)}
	}
	return p
}

func mean(xs []float64) float64 {
	sum := 0.0
	for _, x := range xs {
		sum += x
	}
	return sum / float64(len(xs))
}

// realCell is one cell: a pair, the way to draw a comparison from it, and the
// number of tasks.
//
//	exchanged  the real runs, and the two versions are exchanged on each task with probability 1/2
//	moved      the moved form of the pair (see newRealPair)
//	drawn      the real runs as they are: the true difference is the mean difference of the pair
type realCell struct {
	pair  *realPair
	way   string
	tasks int
	index uint64
}

func (c realCell) truth() float64 {
	if c.way == "drawn" {
		return c.pair.mean
	}
	return 0
}

var realIDs = func() []string {
	out := make([]string, realMaxTasks)
	for i := range out {
		out[i] = fmt.Sprintf("r%05d", i)
	}
	return out
}()

// draw makes the results of one comparison in d.
func (c realCell) draw(rng *rand.Rand, d *data) {
	if d.baseline.Tasks == nil {
		d.baseline.Tasks = make([]input.Task, c.tasks)
		d.candidate.Tasks = make([]input.Task, c.tasks)
	}
	for i := range c.tasks {
		t := rng.IntN(len(c.pair.Tasks))
		a, b := c.pair.Tasks[t][0], c.pair.Tasks[t][1]
		switch c.way {
		case "exchanged":
			if rng.IntN(2) == 0 {
				a, b = b, a
			}
		case "moved":
			a, b = c.pair.moved[t][:1], c.pair.moved[t][1:]
		}
		d.baseline.Tasks[i] = input.Task{ID: realIDs[i], Files: 1, Scores: a}
		d.candidate.Tasks[i] = input.Task{ID: realIDs[i], Files: 1, Scores: b}
	}
}

// run makes n comparisons of the cell and counts them as the cells of the grid are counted.
func (c realCell) run(n int) rates {
	rng := rand.New(rand.NewPCG(seedReal, c.index)) //nolint:gosec // A simulation needs a fixed seed, not a secret.
	truth := c.truth()
	out := rates{n: n}
	var d data
	for range n {
		c.draw(rng, &d)
		r, err := New(d.baseline, d.candidate, nil, Options{})
		if err != nil {
			out.noInterval++
			continue
		}
		if v, _ := Decide(r.Difference, 0); v == Better || v == Worse {
			out.not0++
		}
		if truth < r.Difference.Low || truth > r.Difference.High {
			out.miss++
		}
		if truth > 0 && r.Verdict == Better || truth < 0 && r.Verdict == Worse {
			out.found++
		}
	}
	return out
}

// necessary is the check of claim C5 for one pair: the median of the number of
// tasks that agentab gives as necessary to show a change of the size of the true
// difference, in draws with the number of tasks of the pair, and how frequently the
// verdict is then in the direction of the true difference with that number of tasks.
func (c realCell) necessary(n int) (median int, found float64, ok bool) {
	rng := rand.New(rand.NewPCG(seedReal, c.index)) //nolint:gosec // A simulation needs a fixed seed, not a secret.
	numbers := make([]int, 0, n)
	var d data
	for range n {
		c.draw(rng, &d)
		r, err := New(d.baseline, d.candidate, nil, Options{})
		if err != nil {
			continue
		}
		numbers = append(numbers, r.Difference.TasksFor(math.Abs(c.pair.mean)))
	}
	slices.Sort(numbers)
	median = numbers[len(numbers)/2]
	if median > realMaxTasks {
		return median, 0, false
	}
	larger := c
	larger.tasks = median
	larger.index += 1 << 32 // its own seed
	r := larger.run(n)
	return median, r.share(r.found), true
}

// each runs f for each index from 0 to n-1 on all processors.
func each(n int, f func(i int)) {
	next := make(chan int)
	var wg sync.WaitGroup
	for range runtime.NumCPU() {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				f(i)
			}
		}()
	}
	for i := range n {
		next <- i
	}
	close(next)
	wg.Wait()
}

func TestRealData(t *testing.T) {
	path := os.Getenv("AGENTAB_REAL")
	if path == "" {
		t.Skip("AGENTAB_REAL is not set: this test needs a file of real results from validation/checks/cells_input.py")
	}
	raw, err := os.ReadFile(path) //nolint:gosec // The path comes from the person who runs the test.
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Name  string     `json:"name"`
		Pairs []realPair `json:"pairs"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	if len(file.Pairs) == 0 {
		t.Fatalf("%s: no pair", path)
	}

	// The cells, in a fixed order, so that the seed of a cell depends only on the file.
	pairs := make([]realPair, len(file.Pairs))
	var shapes, draws, changes []realCell
	index := uint64(0)
	cell := func(p *realPair, way string, tasks int) realCell {
		index++
		return realCell{pair: p, way: way, tasks: tasks, index: index}
	}
	for i, p := range file.Pairs {
		if len(p.Tasks) == 0 {
			t.Fatalf("%s: the pair %s and %s has no task", path, p.Baseline, p.Candidate)
		}
		pairs[i] = newRealPair(p)
		for _, way := range []string{"exchanged", "moved"} {
			for _, n := range realShapeTasks {
				shapes = append(shapes, cell(&pairs[i], way, n))
			}
		}
		for _, n := range realDrawTasks {
			draws = append(draws, cell(&pairs[i], "drawn", n))
		}
		changes = append(changes, cell(&pairs[i], "drawn", len(p.Tasks)))
	}

	// rate runs the cells and returns one rate for each. The rule for a cell near the
	// limit of docs/testing.md applies: a cell above the limit runs again with more
	// comparisons, and it passes only if the rate is then not above the second limit.
	rate := func(cells []realCell, count func(rates) int) (out []float64, again []bool) {
		out, again = make([]float64, len(cells)), make([]bool, len(cells))
		each(len(cells), func(i int) {
			r := cells[i].run(comparisons)
			out[i] = r.share(count(r))
			if out[i] > limitAlarm {
				again[i] = true
				r = cells[i].run(rerunComparisons)
				out[i] = r.share(count(r))
			}
		})
		return out, again
	}
	c1, c1Again := rate(shapes, func(r rates) int { return r.not0 })
	c2, c2Again := rate(draws, func(r rates) int { return r.miss })
	type necessary struct {
		median int
		found  float64
		ok     bool
	}
	c5 := make([]necessary, len(changes))
	each(len(changes), func(i int) {
		if math.Abs(changes[i].pair.mean) >= realMinChange {
			c5[i].median, c5[i].found, c5[i].ok = changes[i].necessary(comparisons)
		}
	})

	t.Logf("%s: %d pairs, %d comparisons in each cell. Rates in percent. A rate with * is from %d comparisons, after a first rate above the limit.",
		file.Name, len(pairs), comparisons, rerunComparisons)
	t.Logf("exchanged and moved: better or worse with no difference on average, with %v tasks (C1, limit %.1f%%)", realShapeTasks, 100*limitAlarm)
	t.Logf("misses: the interval does not hold the true difference, with %v tasks (C2, limit %.1f%%)", realDrawTasks, 100*limitAlarm)
	t.Logf("necessary: the tasks that agentab gives for a change of the size of the difference, and how frequently the change is found with them (C5, 70%% or more)")
	show := func(rate []float64, again []bool) string {
		var b strings.Builder
		for i, r := range rate {
			mark := " "
			if again[i] {
				mark = "*"
			}
			fmt.Fprintf(&b, " %5.2f%s", 100*r, mark)
		}
		return b.String()
	}
	type worst struct {
		rate float64
		cell realCell
	}
	highest := map[string]worst{}
	note := func(c realCell, r float64) {
		if w, ok := highest[c.way]; !ok || r > w.rate {
			highest[c.way] = worst{r, c}
		}
	}
	found := []float64{}
	above, below := 0, 0
	for i := range pairs {
		p := &pairs[i]
		s, d := shapes[8*i:8*i+8], draws[3*i:3*i+3]
		for j, c := range s {
			r := c1[8*i+j]
			note(c, r)
			if c1Again[8*i+j] && r > limitAlarmRe {
				t.Errorf("%s -> %s, %s, %d tasks: better or worse in %.2f%% with no difference on average", p.Baseline, p.Candidate, c.way, c.tasks, 100*r)
			}
		}
		for j, c := range d {
			r := c2[3*i+j]
			note(c, r)
			if c2Again[3*i+j] && r > limitAlarmRe {
				t.Errorf("%s -> %s, %d tasks: the interval does not hold the true difference in %.2f%%", p.Baseline, p.Candidate, c.tasks, 100*r)
			}
		}
		text := "not checked: the difference is below 5 points"
		switch n := c5[i]; {
		case n.ok:
			text = fmt.Sprintf("%5d tasks, found %6.2f", n.median, 100*n.found)
			found = append(found, n.found)
			if n.found < 0.70 {
				below++
				t.Errorf("%s -> %s: with %d tasks a change of %.1f points is found in %.2f%%, want 70%% or more", p.Baseline, p.Candidate, n.median, 100*math.Abs(p.mean), 100*n.found)
			}
			if n.found > 0.90 {
				above++
			}
		case n.median > 0:
			text = fmt.Sprintf("%d tasks, more than the test simulates", n.median)
		}
		t.Logf("%s -> %s | tasks %d difference %+5.1f | exchanged%s | moved%s | misses%s | necessary %s",
			p.Baseline, p.Candidate, len(p.Tasks), 100*p.mean, show(c1[8*i:8*i+4], c1Again[8*i:8*i+4]), show(c1[8*i+4:8*i+8], c1Again[8*i+4:8*i+8]),
			show(c2[3*i:3*i+3], c2Again[3*i:3*i+3]), text)
	}
	for _, line := range []struct{ way, text string }{
		{"exchanged", "C1, the versions exchanged"},
		{"moved", "C1, the differences moved"},
		{"drawn", "C2, draws of the real pair"},
	} {
		w := highest[line.way]
		t.Logf("%s: %d cells, highest rate %.2f%% (%s -> %s, %d tasks)", line.text, len(pairs)*map[string]int{"exchanged": 4, "moved": 4, "drawn": 3}[line.way],
			100*w.rate, w.cell.pair.Baseline, w.cell.pair.Candidate, w.cell.tasks)
	}
	if len(found) == 0 {
		t.Logf("C5: no pair has a difference of 5 points or more with a number of tasks that the test can simulate")
		return
	}
	t.Logf("C5: %d pairs with a difference of 5 points or more. The change is found in %.2f%% to %.2f%%. Below 70%%: %d pairs. Above 90%%: %d pairs (information: the number is careful).",
		len(found), 100*slices.Min(found), 100*slices.Max(found), below, above)
}
