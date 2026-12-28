package stats

import (
	"math"
	"testing"
)

// within reports if got and want differ by not more than tolerance.
func within(got, want, tolerance float64) bool {
	return math.Abs(got-want) <= tolerance
}

// pairs makes the tasks of a comparison from the scores of the baseline and of the candidate.
func pairs(baseline, candidate [][]float64) []Pair {
	out := make([]Pair, len(baseline))
	for i := range baseline {
		out[i] = Pair{Baseline: baseline[i], Candidate: candidate[i]}
	}
	return out
}

// The expected values of this test come from the Python package evalstats 0.3.4,
// function bonett_price_paired_ci_multirun_shrunk, with this program:
//
//	import numpy as np
//	from evalstats.core.resampling import bonett_price_paired_ci_multirun_shrunk as f
//	print('%.9f %.9f' % f(np.array(CANDIDATE), np.array(BASELINE), 0.05))
//
// The package compares run r of one version with run r of the other. agentab uses
// all pairs of one run of each version, because the runs of two versions have no
// order. In the cases below the two give the same result: one run for each task,
// or a baseline with the same score in all runs of a task.
func TestBonettPriceAgreesWithEvalstats(t *testing.T) {
	tests := []struct {
		name      string
		baseline  [][]float64
		candidate [][]float64
		low, high float64
	}{
		{
			// By hand: the differences are 0 1 0 0 1 0 0 0 -1 0. Sum 1, sum of squares 3,
			// 3 tasks with a different result. Size of the two added tasks: (3+2)/(3+2) = 1.
			// Centre 1/12. Variance (3+2)/12 - 1/144 = 0.409722. Root of 0.409722/12 = 0.184779.
			// 0.083333 -+ 1.959964 x 0.184779 = -0.278828 and 0.445495.
			name:      "one run for each task",
			baseline:  [][]float64{{1}, {0}, {1}, {0}, {0}, {0}, {1}, {1}, {1}, {1}},
			candidate: [][]float64{{1}, {1}, {1}, {0}, {1}, {0}, {1}, {1}, {0}, {1}},
			low:       -0.278828123, high: 0.445494790,
		},
		{
			name:      "four runs for each task",
			baseline:  [][]float64{{1, 1, 1, 1}, {0, 0, 0, 0}, {0, 0, 0, 0}, {0, 0, 0, 0}, {1, 1, 1, 1}, {1, 1, 1, 1}},
			candidate: [][]float64{{1, 1, 0, 1}, {0, 0, 0, 0}, {1, 1, 1, 1}, {0, 1, 0, 0}, {1, 1, 1, 1}, {0, 0, 1, 1}},
			low:       -0.364049053, high: 0.489049053,
		},
		{
			// By hand: 1.959964 x root(2/10) / root(10) = 0.277181.
			name:      "all scores equal",
			baseline:  [][]float64{{1, 1}, {1, 1}, {1, 1}, {1, 1}, {1, 1}, {1, 1}, {1, 1}, {1, 1}},
			candidate: [][]float64{{1, 1}, {1, 1}, {1, 1}, {1, 1}, {1, 1}, {1, 1}, {1, 1}, {1, 1}},
			low:       -0.277180765, high: 0.277180765,
		},
		{
			name:      "each task goes from fail to pass, the upper end is limited to 1",
			baseline:  [][]float64{{0, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0}},
			candidate: [][]float64{{1, 1}, {1, 1}, {1, 1}, {1, 1}, {1, 1}},
			low:       0.195835985, high: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := NewDifference(pairs(tt.baseline, tt.candidate))
			low, high := bonettPrice(d.sum, d.squares, d.differ, d.Tasks)
			if !within(low, tt.low, 2e-6) || !within(high, tt.high, 2e-6) {
				t.Errorf("bonettPrice = %.6f to %.6f, want %.6f to %.6f", low, high, tt.low, tt.high)
			}
		})
	}
}

// The Wilson interval for a share of k of n has a known form. By hand, with z = 1.959964:
//
//	centre = (k/n + z^2/(2n)) / (1 + z^2/n)
//	half   = z x root(k/n x (1 - k/n) / n + z^2/(4 n^2)) / (1 + z^2/n)
//
//	0 of 100:  0 to 3.8415/103.8415 = 0.036994
//	1 of 100:  (0.01 + 0.019207 -+ 1.959964 x root(0.000099 + 0.00009604)) / 1.038415
//	           = (0.029207 -+ 0.027372) / 1.038415 = 0.001767 and 0.054486
//	5 of 50:   (0.1 + 0.038415 -+ 1.959964 x root(0.0018 + 0.00038415)) / 1.076829
//	           = (0.138415 -+ 0.091598) / 1.076829 = 0.043476 and 0.213602
func TestFullChangeRangeIsTheWilsonInterval(t *testing.T) {
	tests := []struct {
		name      string
		mean      float64
		tasks     int
		low, high float64
	}{
		// With a mean of 0, the range has the same size on the two sides.
		{name: "no task changed, 100 tasks", mean: 0, tasks: 100, low: -0.036994, high: 0.036994},
		{name: "5 of 50 tasks changed", mean: 0.1, tasks: 50, low: 0.043476, high: 0.213602},
		{name: "5 of 50 tasks changed, down", mean: -0.1, tasks: 50, low: -0.213602, high: -0.043476},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			low, high := fullChangeRange(tt.mean, tt.tasks)
			if !within(low, tt.low, 2e-6) || !within(high, tt.high, 2e-6) {
				t.Errorf("fullChangeRange(%v, %d) = %.6f to %.6f, want %.6f to %.6f", tt.mean, tt.tasks, low, high, tt.low, tt.high)
			}
		})
	}
}

// With one task of 100 that changed (mean 0.01), the upper end is the Wilson limit
// 0.054486. The lower end is below 0: the data cannot exclude that the true mean is
// a little below 0, with tasks that changed in the other direction and are not in
// the sample. By hand, for t = -s: (s + 0.01)^2 <= 0.038415 x s x (1 - s), so
// 1.038415 s^2 - 0.018415 s + 0.0001 <= 0. The larger root is
// (0.018415 + root(0.00033911 - 0.00041537)) / 2.07683: the value below the root is
// negative, so there is no such s, and the lower end is the Wilson limit 0.001767.
// With a mean of 0.005 (1 of 200): c = 0.019207, 1.019207 s^2 - 0.009207 s + 0.000025 <= 0,
// root(0.00008477 - 0.00010192) is not real. With a mean of 0.002 (1 of 500): c = 0.0076829,
// 1.0076829 s^2 - 0.0036829 s + 0.000004 <= 0, root(0.000013564 - 0.000016123) is not real.
// So for a mean of k/n with k of 1 or more, the range is the Wilson interval.
// A mean that is smaller than that comes from scores between 0 and 1: mean 0.001 of 100 tasks:
// 1.038415 s^2 - 0.036415 s + 0.000001 <= 0, larger root (0.036415 + root(0.0013261 - 0.0000042)) / 2.07683
// = (0.036415 + 0.036358) / 2.07683 = 0.035040. Upper side: 1.038415 t^2 - 0.040415 t + 0.000001 <= 0,
// (0.040415 + root(0.0016334 - 0.0000042)) / 2.07683 = 0.038895.
func TestFullChangeRangeWithASmallMean(t *testing.T) {
	low, high := fullChangeRange(0.01, 100)
	if !within(low, 0.001767, 2e-6) || !within(high, 0.054486, 2e-6) {
		t.Errorf("fullChangeRange(0.01, 100) = %.6f to %.6f, want 0.001767 to 0.054486", low, high)
	}
	low, high = fullChangeRange(0.001, 100)
	if !within(low, -0.035040, 2e-6) || !within(high, 0.038895, 2e-6) {
		t.Errorf("fullChangeRange(0.001, 100) = %.6f to %.6f, want -0.035040 to 0.038895", low, high)
	}
}

func TestNewDifference(t *testing.T) {
	// Four tasks. Candidate minus baseline, from the means of the runs:
	//   t1: 0.75 - 0.25 = 0.5    t2: 1 - 1 = 0    t3: 0 - 0.5 = -0.5    t4: 0.5 - 0 = 0.5
	// Mean 0.125. Baseline mean (0.25 + 1 + 0.5 + 0) / 4 = 0.4375, candidate mean 0.5625.
	// Standard deviation: the squares of (d - 0.125) are 0.140625, 0.015625, 0.390625, 0.140625,
	// sum 0.6875, divided by 3 = 0.229167, root 0.478714.
	// Share of pairs of one run of each version with a different score:
	//   t1: baseline 1 of 4 pass, candidate 3 of 4: 0.25 x 0.25 + 0.75 x 0.75 = 0.625
	//   t2: 0    t3: baseline 0.5, candidate 0: 0.5    t4: baseline 0, candidate 0.5: 0.5
	// Bonett-Price: sum 0.5, squares 0.75, different 1.625. Size (0.75 + 2) / (1.625 + 2) = 0.758621.
	// Centre 0.5/6 = 0.083333. Variance (0.75 + 1.517241)/6 - 0.006944 = 0.370929. Root of 0.370929/6 = 0.248640.
	// 0.083333 -+ 1.959964 x 0.248640 = -0.403992 and 0.570659.
	// The range for tasks that change fully, mean 0.125 of 4 tasks (c = 0.960365):
	//   upper: (0.25 + 0.960365 + root(1.210365^2 - 4 x 1.960365 x 0.015625)) / 3.92073 = (1.210365 + 1.158645) / 3.92073 = 0.604227
	//   lower side below 0: 1.960365 s^2 - 0.710365 s + 0.015625 <= 0, (0.710365 + root(0.504618 - 0.122523)) / 3.92073 = 0.338842
	// The interval is the wider of the two at each end: -0.403992 to 0.604227.
	d := NewDifference(pairs(
		[][]float64{{0, 1, 0, 0}, {1, 1}, {1, 0}, {0, 0}},
		[][]float64{{1, 1, 0, 1}, {1}, {0, 0, 0}, {1, 0}},
	))
	check := func(name string, got, want float64) {
		t.Helper()
		if !within(got, want, 2e-6) {
			t.Errorf("%s = %.6f, want %.6f", name, got, want)
		}
	}
	if d.Tasks != 4 || d.Different != 3 {
		t.Errorf("Tasks = %d, Different = %d, want 4 and 3", d.Tasks, d.Different)
	}
	check("Mean", d.Mean, 0.125)
	check("BaselineMean", d.BaselineMean, 0.4375)
	check("CandidateMean", d.CandidateMean, 0.5625)
	check("SD", d.SD, 0.478714)
	check("Low", d.Low, -0.403992)
	check("High", d.High, 0.604227)
}

// The share of pairs with a different score has a short form for scores of 0 and 1.
// For other scores it is the mean difference without the sign over all pairs.
// By hand: baseline 0.2, 0.9 and candidate 0.5, 0.5, 1: the six differences are
// 0.3, 0.3, 0.8, 0.4, 0.4, 0.1, mean 0.383333.
func TestCrossDifference(t *testing.T) {
	tests := []struct {
		name      string
		baseline  []float64
		candidate []float64
		want      float64
	}{
		{name: "scores between 0 and 1", baseline: []float64{0.2, 0.9}, candidate: []float64{0.5, 0.5, 1}, want: 0.383333},
		{name: "scores of 0 and 1", baseline: []float64{0, 1, 0, 0}, candidate: []float64{1, 1, 0, 1}, want: 0.625},
		// The same data with one score that is not 0 or 1 uses the general form: 0.625 x 16 pairs = 10,
		// and the pairs of the new run of the baseline (0.5) add 4 x 0.5 = 2. 12 / 20 = 0.6.
		{name: "almost all scores are 0 and 1", baseline: []float64{0, 1, 0, 0, 0.5}, candidate: []float64{1, 1, 0, 1}, want: 0.6},
		{name: "one run each", baseline: []float64{0.25}, candidate: []float64{1}, want: 0.75},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := crossDifference(tt.baseline, tt.candidate); !within(got, tt.want, 2e-6) {
				t.Errorf("crossDifference = %.6f, want %.6f", got, tt.want)
			}
		})
	}
}

// One task with 300,000 runs for each version must not take a time that grows with
// the square of the number of runs.
func TestCrossDifferenceWithManyRuns(t *testing.T) {
	a := make([]float64, 300000)
	b := make([]float64, 300000)
	for i := range a {
		a[i] = float64(i%7) / 10
		b[i] = float64(i%5) / 10
	}
	// By hand: a has the values 0 to 0.6 (7 values) and b has 0 to 0.4 (5 values), each
	// with almost the same count. The mean of |x - y| over the 35 pairs of values is
	// (sum over x = 0..6, y = 0..4 of |x - y|) / 35 / 10. The sums for y = 0 to 4 are
	// 21, 16, 13, 12, 13, together 75. 75 / 35 / 10 = 0.214286.
	if got := crossDifference(a, b); !within(got, 0.214286, 1e-4) {
		t.Errorf("crossDifference = %.6f, want 0.214286", got)
	}
}

func TestIntervalNeverHasZeroWidth(t *testing.T) {
	tests := []struct {
		name      string
		baseline  [][]float64
		candidate [][]float64
	}{
		{name: "all tasks pass in the two versions", baseline: [][]float64{{1}, {1}, {1}, {1}, {1}}, candidate: [][]float64{{1}, {1}, {1}, {1}, {1}}},
		{name: "all tasks fail in the two versions", baseline: [][]float64{{0, 0}, {0, 0}, {0, 0}}, candidate: [][]float64{{0, 0}, {0, 0}, {0, 0}}},
		{name: "one task", baseline: [][]float64{{0.5}}, candidate: [][]float64{{0.5}}},
		{name: "each task has the same small difference", baseline: [][]float64{{0.5}, {0.5}, {0.5}, {0.5}}, candidate: [][]float64{{0.51}, {0.51}, {0.51}, {0.51}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := NewDifference(pairs(tt.baseline, tt.candidate))
			if d.High-d.Low < 0.01 {
				t.Errorf("interval = %v to %v, want a width above 0.01", d.Low, d.High)
			}
			if d.Low > d.Mean || d.High < d.Mean {
				t.Errorf("interval = %v to %v does not hold the difference %v", d.Low, d.High, d.Mean)
			}
		})
	}
}

// The interval changes its sign when the two versions are exchanged, and when each
// score s becomes 1 - s. The test grid uses this (ADR 0010).
func TestIntervalIsSymmetric(t *testing.T) {
	baseline := [][]float64{{0, 1, 0, 0}, {1, 1}, {1, 0.25}, {0, 0}, {0.5}}
	candidate := [][]float64{{1, 1, 0, 1}, {1}, {0, 0, 0}, {1, 0}, {0.75, 1}}
	d := NewDifference(pairs(baseline, candidate))
	exchanged := NewDifference(pairs(candidate, baseline))
	if !within(exchanged.Low, -d.High, 1e-12) || !within(exchanged.High, -d.Low, 1e-12) || !within(exchanged.Mean, -d.Mean, 1e-12) {
		t.Errorf("exchanged versions: %v (%v to %v), want the signs changed of %v (%v to %v)",
			exchanged.Mean, exchanged.Low, exchanged.High, d.Mean, d.Low, d.High)
	}
	flip := func(tasks [][]float64) [][]float64 {
		out := make([][]float64, len(tasks))
		for i, scores := range tasks {
			for _, s := range scores {
				out[i] = append(out[i], 1-s)
			}
		}
		return out
	}
	flipped := NewDifference(pairs(flip(baseline), flip(candidate)))
	if !within(flipped.Low, -d.High, 1e-12) || !within(flipped.High, -d.Low, 1e-12) {
		t.Errorf("each score s as 1 - s: %v to %v, want the signs changed of %v to %v", flipped.Low, flipped.High, d.Low, d.High)
	}
}

// One task with 50 runs and 30 tasks with one run: the task with many runs is one
// task of 31. By hand: the 30 tasks have a difference of 0 (all pass in the two
// versions). The one task has baseline 1 in each run and candidate 0 in each run:
// difference -1. Mean -1/31 = -0.032258. A method that counts runs gives
// -50/80 = -0.625.
func TestOneTaskWithManyRunsDoesNotDominate(t *testing.T) {
	baseline := make([][]float64, 31)
	candidate := make([][]float64, 31)
	for i := range 30 {
		baseline[i] = []float64{1}
		candidate[i] = []float64{1}
	}
	for range 50 {
		baseline[30] = append(baseline[30], 1)
		candidate[30] = append(candidate[30], 0)
	}
	d := NewDifference(pairs(baseline, candidate))
	if !within(d.Mean, -1.0/31, 1e-12) {
		t.Errorf("Mean = %v, want %v", d.Mean, -1.0/31)
	}
	if d.High < 0 {
		t.Errorf("interval = %v to %v, want it to hold 0: one task of 31 changed", d.Low, d.High)
	}
}

// What is missing. By hand, for the data of TestNewDifference: SD 0.478714, 4 tasks.
// Standard error: 0.478714 / 2 = 0.239357.
// Smallest change: 2.801585 x 0.478714 / 2 = 0.670579.
// Tasks for a change of 0.05: 2.801585^2 x 0.229167 / 0.0025 = 7.848879 x 91.6667 = 719.48, so 720.
func TestSmallestChangeAndTasksFor(t *testing.T) {
	d := NewDifference(pairs(
		[][]float64{{0, 1, 0, 0}, {1, 1}, {1, 0}, {0, 0}},
		[][]float64{{1, 1, 0, 1}, {1}, {0, 0, 0}, {1, 0}},
	))
	if !within(d.StandardError(), 0.239357, 2e-6) {
		t.Errorf("StandardError = %.6f, want 0.239357", d.StandardError())
	}
	if !within(d.SmallestChange(), 0.670579, 2e-6) {
		t.Errorf("SmallestChange = %.6f, want 0.670579", d.SmallestChange())
	}
	if got := d.TasksFor(0.05); got != 720 {
		t.Errorf("TasksFor(0.05) = %d, want 720", got)
	}
}

// The noise between runs and the variation between tasks. By hand, 3 tasks with 2 runs for each version:
//
//	t1: baseline 1 0 (mean 0.5, variance 0.5), candidate 1 1 (mean 1, variance 0): d = 0.5, noise 0.5/2 + 0 = 0.25
//	t2: baseline 0 0, candidate 0 0: d = 0, noise 0
//	t3: baseline 1 1 (variance 0), candidate 0 1 (mean 0.5, variance 0.5): d = -0.5, noise 0.25
//
// Variance of d: mean 0, squares 0.25 + 0 + 0.25 = 0.5, divided by 2 = 0.25.
// Noise: (0.25 + 0 + 0.25) / 3 = 0.166667. Between tasks: 0.25 - 0.166667 = 0.083333.
// For a change of 0.25 with 3 tasks, the variance of d must be 3 x 0.0625 / 7.848879 = 0.023889 or less.
// The part between tasks alone is 0.083333, which is more: more runs cannot make the data sufficient.
// For a change of 0.5: 3 x 0.25 / 7.848879 = 0.095555. The noise can be 0.095555 - 0.083333 = 0.012222,
// so the runs must be 0.166667 / 0.012222 = 13.64 times as many.
func TestRunsFor(t *testing.T) {
	d := NewDifference(pairs(
		[][]float64{{1, 0}, {0, 0}, {1, 1}},
		[][]float64{{1, 1}, {0, 0}, {0, 1}},
	))
	if !d.NoiseKnown || !within(d.NoiseVariance, 0.166667, 2e-6) {
		t.Errorf("NoiseVariance = %.6f, known %v, want 0.166667 and true", d.NoiseVariance, d.NoiseKnown)
	}
	if factor, ok := d.RunsFor(0.25); ok {
		t.Errorf("RunsFor(0.25) = %v, want not possible", factor)
	}
	factor, ok := d.RunsFor(0.5)
	if !ok || !within(factor, 13.636, 0.01) {
		t.Errorf("RunsFor(0.5) = %v, %v, want 13.64 and true", factor, ok)
	}
	// One run for each task of the candidate: the noise of the candidate is not known.
	d = NewDifference(pairs(
		[][]float64{{1, 0}, {0, 0}, {1, 1}},
		[][]float64{{1}, {0}, {0}},
	))
	if d.NoiseKnown {
		t.Errorf("NoiseKnown = true with one run for each task of the candidate, want false")
	}
	if _, ok := d.RunsFor(0.5); ok {
		t.Errorf("RunsFor = possible with a noise that is not known, want not possible")
	}
}

// The rule for "not different". By hand, 400 tasks with equal scores in the two versions:
// the range for tasks that change fully is plus and minus 3.841459 / 403.841459 = 0.009512
// (the Bonett-Price interval is narrower: 1.959964 x root(2/402) / root(402) = 0.006895).
// Each end moves out by 3.841459 / (2 x 400) = 0.004802, so the limit is 0.014314.
func TestInsideMargin(t *testing.T) {
	baseline := make([][]float64, 400)
	for i := range baseline {
		baseline[i] = []float64{1}
	}
	d := NewDifference(pairs(baseline, baseline))
	if !within(d.High, 0.009512, 2e-6) || !within(d.Low, -0.009512, 2e-6) {
		t.Fatalf("interval = %.6f to %.6f, want -0.009512 to 0.009512", d.Low, d.High)
	}
	tests := []struct {
		margin float64
		want   bool
	}{
		{margin: 0.05, want: true},
		{margin: 0.0144, want: true},
		{margin: 0.0143, want: false},
		{margin: 0.0096, want: false}, // the interval is inside, but not with the ends moved out
	}
	for _, tt := range tests {
		if got := d.Inside(tt.margin); got != tt.want {
			t.Errorf("Inside(%v) = %v, want %v", tt.margin, got, tt.want)
		}
	}
	// 10 tasks: the interval is plus and minus 3.841459 / 13.841459 = 0.277533. No margin
	// of 0.25 or less can hold it.
	few := NewDifference(pairs(baseline[:10], baseline[:10]))
	if few.Inside(0.25) {
		t.Errorf("Inside(0.25) = true with 10 tasks, want false")
	}
}
