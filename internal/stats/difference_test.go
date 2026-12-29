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
// function bonett_price_paired_ci_multirun_cluster, with this program:
//
//	import numpy as np
//	from evalstats.core.resampling import bonett_price_paired_ci_multirun_cluster as f
//	print('%.9f %.9f' % f(np.array(CANDIDATE), np.array(BASELINE), 0.05))
//
// The package adds two tasks to the data: this is a weight of 2.
func TestIntervalWithAWeightOf2AgreesWithEvalstats(t *testing.T) {
	tests := []struct {
		name      string
		baseline  [][]float64
		candidate [][]float64
		low, high float64
	}{
		{
			// By hand: the differences are 0 1 0 0 1 0 0 0 -1 0. Sum 1, sum of squares 3.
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
			low:       -0.385496895, high: 0.510496895,
		},
		{
			name:      "two runs for each task",
			baseline:  [][]float64{{1, 0}, {0, 0}, {1, 1}, {0, 1}, {1, 1}, {0, 0}, {1, 0}, {1, 1}},
			candidate: [][]float64{{1, 1}, {0, 1}, {1, 1}, {1, 1}, {1, 0}, {0, 0}, {1, 1}, {0, 1}},
			low:       -0.261399502, high: 0.461399502,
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
			low, high := interval(d.sum, d.squares, d.Tasks, 2)
			if !within(low, tt.low, 2e-6) || !within(high, tt.high, 2e-6) {
				t.Errorf("interval = %.6f to %.6f, want %.6f to %.6f", low, high, tt.low, tt.high)
			}
		})
	}
}

// The interval of agentab uses a weight of z^2 = 1.959964^2 = 3.841459. By hand:
//
//	0 1 0 0 1 0 0 0 -1 0 (10 tasks): sum 1, squares 3, n + weight = 13.841459.
//	  Centre 1/13.841459 = 0.072247. Variance 6.841459/13.841459 - 0.005220 = 0.489053.
//	  Root of 0.489053/13.841459 = 0.187969. 0.072247 -+ 1.959964 x 0.187969 = -0.296167 and 0.440660.
//	8 tasks with no difference: variance 3.841459/11.841459 = 0.324408, root of 0.324408/11.841459 = 0.165517,
//	  1.959964 x 0.165517 = 0.324408. This is z^2 / (n + z^2), the Wilson limit for "0 of 8".
//	5 tasks from fail to pass: centre 5/8.841459 = 0.565518. Variance 1 - 0.319810 = 0.680190.
//	  Root of 0.680190/8.841459 = 0.277366. 0.565518 - 1.959964 x 0.277366 = 0.021890. The upper end is limited to 1.
func TestIntervalByHand(t *testing.T) {
	tests := []struct {
		name      string
		baseline  [][]float64
		candidate [][]float64
		low, high float64
	}{
		{
			name:      "one run for each task",
			baseline:  [][]float64{{1}, {0}, {1}, {0}, {0}, {0}, {1}, {1}, {1}, {1}},
			candidate: [][]float64{{1}, {1}, {1}, {0}, {1}, {0}, {1}, {1}, {0}, {1}},
			low:       -0.296167, high: 0.440660,
		},
		{
			name:      "all scores equal",
			baseline:  [][]float64{{1, 1}, {1, 1}, {1, 1}, {1, 1}, {1, 1}, {1, 1}, {1, 1}, {1, 1}},
			candidate: [][]float64{{1, 1}, {1, 1}, {1, 1}, {1, 1}, {1, 1}, {1, 1}, {1, 1}, {1, 1}},
			low:       -0.324408, high: 0.324408,
		},
		{
			name:      "each task goes from fail to pass, the upper end is limited to 1",
			baseline:  [][]float64{{0, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0}},
			candidate: [][]float64{{1, 1}, {1, 1}, {1, 1}, {1, 1}, {1, 1}},
			low:       0.021890, high: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := NewDifference(pairs(tt.baseline, tt.candidate))
			if !within(d.Low, tt.low, 2e-6) || !within(d.High, tt.high, 2e-6) {
				t.Errorf("interval = %.6f to %.6f, want %.6f to %.6f", d.Low, d.High, tt.low, tt.high)
			}
		})
	}
}

// An interval that does not hold 0 needs the confirmation of the exact test.
// By hand: 10 tasks, each with a difference of +1 or -1.
//
//	9 up, 1 down: sum 8, squares 10. Centre 8/13.841459 = 0.577974. Variance 1 - 0.334054 = 0.665946.
//	  Root of 0.665946/13.841459 = 0.219345. Lower end 0.577974 - 0.429909 = 0.148065: above 0.
//	  The exact test: 2 x (1 + 10) / 1024 = 0.0215. Confirmed.
//	8 up, 2 down: sum 6. Centre 0.433480. Variance 1 - 0.187905 = 0.812095. Root of 0.812095/13.841459 = 0.242221.
//	  Lower end 0.433480 - 0.474745 = -0.041265: the interval holds 0, the test is not necessary.
//
// 16 tasks, 13 up and 3 down: sum 10, squares 16, n + weight = 19.841459. Centre 0.503995.
// Variance 1 - 0.254011 = 0.745989. Root of 0.745989/19.841459 = 0.193901. Lower end 0.503995 - 0.380038 = 0.123957:
// above 0. The exact test: 2 x (1 + 16 + 120 + 560) / 65536 = 0.0213. Confirmed.
// 16 tasks, 12 up and 4 down: sum 8. Centre 0.403196. Variance 0.837433. Root of 0.837433/19.841459 = 0.205442.
// Lower end 0.403196 - 0.402658 = 0.000538: above 0. The exact test:
// 2 x (1 + 16 + 120 + 560 + 1820) / 65536 = 0.0768. Not confirmed.
func TestExchangeTestMustConfirmTheInterval(t *testing.T) {
	updown := func(up, down int) []Pair {
		var out []Pair
		for range up {
			out = append(out, Pair{Baseline: []float64{0}, Candidate: []float64{1}})
		}
		for range down {
			out = append(out, Pair{Baseline: []float64{1}, Candidate: []float64{0}})
		}
		return out
	}
	tests := []struct {
		name         string
		up, down     int
		low          float64
		notConfirmed bool
	}{
		{name: "9 up and 1 down, confirmed", up: 9, down: 1, low: 0.148065},
		{name: "8 up and 2 down, the interval holds 0", up: 8, down: 2, low: -0.041265},
		{name: "13 up and 3 down, confirmed", up: 13, down: 3, low: 0.123957},
		{name: "12 up and 4 down, not confirmed", up: 12, down: 4, low: 0.000538, notConfirmed: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := NewDifference(updown(tt.up, tt.down))
			if !within(d.Low, tt.low, 2e-6) {
				t.Errorf("Low = %.6f, want %.6f", d.Low, tt.low)
			}
			if d.NotConfirmed != tt.notConfirmed {
				t.Errorf("NotConfirmed = %v, want %v", d.NotConfirmed, tt.notConfirmed)
			}
			// The two versions exchanged: the same result on the other side.
			back := NewDifference(updown(tt.down, tt.up))
			if !within(back.High, -tt.low, 2e-6) || back.NotConfirmed != tt.notConfirmed {
				t.Errorf("exchanged: High = %.6f, NotConfirmed = %v, want %.6f and %v", back.High, back.NotConfirmed, -tt.low, tt.notConfirmed)
			}
		})
	}
}

// The same with scores that are not 0 or 1 and more than 20 tasks: 24 tasks, and
// each task has the scores 0.01 and 0.99, so each difference is 0.98 or -0.98.
// The exact test is the sign test.
//
//	17 up, 7 down: sum 9.8, squares 23.0496. centre = 9.8 / 27.841459 = 0.351993.
//	  variance = 26.891059 / 27.841459 - 0.351993^2 = 0.841965. half = 1.959964 x root(0.841965 / 27.841459) = 0.340839.
//	  Low = 0.011154. The test: 2 x (C(24,0) + ... + C(24,7)) / 2^24 = 1,072,310 / 16,777,216 = 0.0639. Not confirmed.
//	18 up, 6 down: sum 11.76. Low = 0.092772. The test: 380,102 / 16,777,216 = 0.0227. Confirmed.
func TestExchangeTestMustConfirmTheIntervalForScoresThatAreNot0Or1(t *testing.T) {
	updown := func(up, down int) []Pair {
		var out []Pair
		for range up {
			out = append(out, Pair{Baseline: []float64{0.01}, Candidate: []float64{0.99}})
		}
		for range down {
			out = append(out, Pair{Baseline: []float64{0.99}, Candidate: []float64{0.01}})
		}
		return out
	}
	tests := []struct {
		name         string
		up, down     int
		low          float64
		notConfirmed bool
	}{
		{name: "17 up and 7 down, not confirmed", up: 17, down: 7, low: 0.011154, notConfirmed: true},
		{name: "18 up and 6 down, confirmed", up: 18, down: 6, low: 0.092772},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := NewDifference(updown(tt.up, tt.down))
			if !within(d.Low, tt.low, 2e-6) || d.NotConfirmed != tt.notConfirmed {
				t.Errorf("Low = %.6f, NotConfirmed = %v, want %.6f and %v", d.Low, d.NotConfirmed, tt.low, tt.notConfirmed)
			}
		})
	}
}

// Scores of 0 and 1, and one task with very many runs: 43 tasks change fully with
// one run (28 up, 15 down), and one more task has 501 passes of 1,000 runs for the
// baseline and 499 passes of 1,001 runs for the candidate. The count for each
// possible sum needs too many steps here (the common step is 1 / 1,001,000), and
// the test must then use a different calculation, not "confirmed".
//
//	The difference of the last task is 499/1001 - 0.501 = -0.002499. sum = 12.997501.
//	centre = 12.997501 / 47.841459 = 0.271679. variance = 46.841465 / 47.841459 - 0.271679^2 = 0.905288.
//	half = 1.959964 x root(0.905288 / 47.841459) = 0.269612. Low = 0.002067.
//	The test: a sum is as far from 0 as the data when 28 tasks or more of the 43 go in
//	one direction: 2 x (C(43,28) + ... + C(43,43)) / 2^43 = 580,489,665,984 / 8,796,093,022,208 = 0.065994.
func TestExchangeTestWithOneTaskThatHasManyRuns(t *testing.T) {
	var pairs []Pair
	for range 28 {
		pairs = append(pairs, Pair{Baseline: []float64{0}, Candidate: []float64{1}})
	}
	for range 15 {
		pairs = append(pairs, Pair{Baseline: []float64{1}, Candidate: []float64{0}})
	}
	many := func(runs, passes int) []float64 {
		out := make([]float64, runs)
		for i := range passes {
			out[i] = 1
		}
		return out
	}
	pairs = append(pairs, Pair{Baseline: many(1000, 501), Candidate: many(1001, 499)})

	d := NewDifference(pairs)
	if !within(d.Low, 0.002067, 2e-6) || !d.NotConfirmed {
		t.Errorf("Low = %.6f, NotConfirmed = %v, want 0.002067 and true", d.Low, d.NotConfirmed)
	}
	if p, ok := ExchangeTest(pairs); !ok || !within(p, 0.065994, 2e-6) {
		t.Errorf("ExchangeTest = %.6f, %v, want 0.065994, true", p, ok)
	}
}

// Scores of 0 and 1, and one task with so many runs that the common step of all
// tasks is too small for a whole number of 64 bits: 43 tasks change fully with one
// run (28 up, 15 down), one task has 1,000 passes of 4,471 runs for the baseline
// and 999 passes of 4,472 runs for the candidate, and one task has 1,000 passes of
// 700,001 runs and 998 passes of 700,003 runs. The common step of the first 44
// tasks is 1 / 19,994,312. With the last task it is 1 / (19,994,312 x 490,002,800,003),
// and the number below the line is above 2^63. The test must then use a different
// calculation. It must not stop the program.
//
//	The differences of the two last tasks are -5,471 / 19,994,312 = -0.000274 and
//	-1,402,002 / 490,002,800,003 = -0.000003. sum = 12.999724.
//	centre = 12.999724 / 48.841459 = 0.266162. variance = 46.841459 / 48.841459 - 0.266162^2 = 0.888209.
//	half = 1.959964 x root(0.888209 / 48.841459) = 0.264309. Low = 0.001853.
//	The test: the two small differences are below 0, so each sum of 13 or more, or
//	of -13 or less, from the 43 tasks is as far from 0 as the data. That is 28 tasks
//	or more of the 43 in one direction: 0.065994, as in the test above.
func TestExchangeTestWithACommonStepThatIsTooSmall(t *testing.T) {
	var pairs []Pair
	for range 28 {
		pairs = append(pairs, Pair{Baseline: []float64{0}, Candidate: []float64{1}})
	}
	for range 15 {
		pairs = append(pairs, Pair{Baseline: []float64{1}, Candidate: []float64{0}})
	}
	many := func(runs, passes int) []float64 {
		out := make([]float64, runs)
		for i := range passes {
			out[i] = 1
		}
		return out
	}
	pairs = append(pairs,
		Pair{Baseline: many(4471, 1000), Candidate: many(4472, 999)},
		Pair{Baseline: many(700001, 1000), Candidate: many(700003, 998)},
	)

	if _, _, binary := wholeDifferences(pairs); binary {
		t.Errorf("wholeDifferences = whole numbers for a common step that is too small, want not possible")
	}
	d := NewDifference(pairs)
	if !within(d.Low, 0.001853, 2e-6) || !d.NotConfirmed {
		t.Errorf("Low = %.6f, NotConfirmed = %v, want 0.001853 and true", d.Low, d.NotConfirmed)
	}
	if p, ok := ExchangeTest(pairs); !ok || !within(p, 0.065994, 2e-6) {
		t.Errorf("ExchangeTest = %.6f, %v, want 0.065994, true", p, ok)
	}
}

func TestNewDifference(t *testing.T) {
	// Four tasks. Candidate minus baseline, from the means of the runs:
	//   t1: 0.75 - 0.25 = 0.5    t2: 1 - 1 = 0    t3: 0 - 0.5 = -0.5    t4: 0.5 - 0 = 0.5
	// Mean 0.125. Baseline mean (0.25 + 1 + 0.5 + 0) / 4 = 0.4375, candidate mean 0.5625.
	// Standard deviation: the squares of (d - 0.125) are 0.140625, 0.015625, 0.390625, 0.140625,
	// sum 0.6875, divided by 3 = 0.229167, root 0.478714.
	// The interval: sum 0.5, squares 0.75, n + weight = 7.841459. Centre 0.5/7.841459 = 0.063764.
	// Variance 4.591459/7.841459 - 0.004066 = 0.581471. Root of 0.581471/7.841459 = 0.272311.
	// 0.063764 -+ 1.959964 x 0.272311 = -0.469956 and 0.597484.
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
	check("Low", d.Low, -0.469956)
	check("High", d.High, 0.597484)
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

// What is missing: the smallest change that the data can show, and the tasks for a change.
// A change is found in 80% of the cases when
//
//	change x n >= 1.959964 x root(n x variance + 3.841459) + 0.841621 x root(n x variance)
//
// The variance is the variance of the task differences (SD^2), and the variance
// that the part e of the change that is not in the data can add between the tasks:
// e x (1 - e), for each number of runs.
//
// 400 tasks with one run, all pass in the baseline, 4 fail in the candidate. Mean -0.01,
// SD^2 = (4 - 400 x 0.0001) / 399 = 0.009925.
//
//	Smallest change 0.024614: e = 0.014614, variance 0.009925 + 0.014614 x 0.985386 = 0.024326, n x variance 9.7303.
//	  Left side 0.024614 x 400 = 9.8458. Right side 1.959964 x root(13.5717) + 0.841621 x root(9.7303)
//	  = 7.2205 + 2.6253 = 9.8458. The same.
//	Tasks for a change of 0.03: e = 0.02, variance 0.009925 + 0.0196 = 0.029525.
//	  327 tasks: left 9.8100, right 1.959964 x root(13.4961) + 0.841621 x root(9.6546) = 9.8154. Not sufficient.
//	  328 tasks: left 9.8400, right 9.8273. Sufficient. So 328.
//
// The formula 2.80 x SD / root(n) gives 0.013955 for these data: with a true
// difference of that size, the change is found in much fewer than 80% of the cases.
//
// The data of TestNewDifference (4 tasks with 1 to 4 runs, mean 0.125, SD^2 0.229167):
//
//	A change of 1 with 4 tasks: e = 0.875, variance 0.229167 + 0.109375 = 0.338542, n x variance 1.3542.
//	  Left 4, right 1.959964 x root(5.1956) + 0.841621 x root(1.3542) = 4.4675 + 0.9794 = 5.4469.
//	  Not sufficient: 4 tasks cannot show a change of any size.
//	Tasks for a change of 0.2: e = 0.075, variance 0.229167 + 0.069375 = 0.298542.
//	  66 tasks: left 13.2000, right 13.2463. 67 tasks: left 13.4000, right 13.3346. So 67.
//
// Few tasks carry the change, and each task has many runs (a finding of the second
// review of the comparison). 100 tasks with 10 runs for each version, all runs pass in the
// baseline, and 7 tasks fail in all runs of the candidate. Mean -0.07,
// SD^2 = (7 - 100 x 0.0049) / 99 = 0.065758.
//
//	Smallest change 0.095886: e = 0.025886, variance 0.065758 + 0.025886 x 0.974114 = 0.090973, n x variance 9.0973.
//	  Left side 9.5886. Right side 1.959964 x root(12.9388) + 0.841621 x root(9.0973) = 7.0501 + 2.5385 = 9.5886.
//
// With the addition divided by the 10 runs (the first form), the number was 0.085554,
// and a true change of that size in few tasks was found in fewer than 80% of the cases.
func TestSmallestChangeAndTasksFor(t *testing.T) {
	baseline := make([][]float64, 400)
	candidate := make([][]float64, 400)
	for i := range baseline {
		baseline[i], candidate[i] = []float64{1}, []float64{1}
		if i < 4 {
			candidate[i] = []float64{0}
		}
	}
	d := NewDifference(pairs(baseline, candidate))
	if !within(d.SmallestChange(), 0.024614, 2e-6) {
		t.Errorf("SmallestChange = %.6f, want 0.024614", d.SmallestChange())
	}
	if got := d.TasksFor(0.03); got != 328 {
		t.Errorf("TasksFor(0.03) = %d, want 328", got)
	}

	d = NewDifference(pairs(
		[][]float64{{0, 1, 0, 0}, {1, 1}, {1, 0}, {0, 0}},
		[][]float64{{1, 1, 0, 1}, {1}, {0, 0, 0}, {1, 0}},
	))
	if !within(d.StandardError(), 0.239357, 2e-6) {
		t.Errorf("StandardError = %.6f, want 0.239357", d.StandardError())
	}
	if got := d.SmallestChange(); got != 0 {
		t.Errorf("SmallestChange = %.6f, want 0: 4 tasks cannot show a change of any size", got)
	}
	if got := d.TasksFor(0.2); got != 67 {
		t.Errorf("TasksFor(0.2) = %d, want 67", got)
	}

	ten := func(score float64) []float64 {
		out := make([]float64, 10)
		for i := range out {
			out[i] = score
		}
		return out
	}
	baseline, candidate = make([][]float64, 100), make([][]float64, 100)
	for i := range baseline {
		baseline[i], candidate[i] = ten(1), ten(1)
		if i < 7 {
			candidate[i] = ten(0)
		}
	}
	d = NewDifference(pairs(baseline, candidate))
	if !within(d.SmallestChange(), 0.095886, 2e-6) {
		t.Errorf("SmallestChange = %.6f, want 0.095886", d.SmallestChange())
	}
}

// The noise between runs and the variation between tasks. By hand, 40 tasks with 2 runs for each version:
//
//	20 tasks: baseline 1 0 (mean 0.5, variance 0.5), candidate 1 1 (mean 1, variance 0): d = 0.5, noise 0.5/2 + 0 = 0.25
//	20 tasks: baseline 1 1 (variance 0), candidate 0 1 (mean 0.5, variance 0.5): d = -0.5, noise 0.25
//
// Variance of d: mean 0, squares 40 x 0.25 = 10, divided by 39 = 0.256410.
// Noise: 0.125 + 0.125 = 0.25. Between tasks: 0.256410 - 0.25 = 0.006410.
// More runs make only the noise smaller. The part between the tasks stays, and so
// does the variance that a change can add between the tasks: e x (1 - e), where e
// is the change (the mean is 0).
//
// The variance of 0.256410 comes from 40 tasks, so the part between the tasks uses its upper limit
// (97.5%): 0.256410 x 39 / c, where c is the 2.5% point of the chi-square distribution with 39 degrees
// of freedom. The formula of Wilson and Hilferty: 2 / (9 x 39) = 0.005698, and
// c / 39 = (1 - 0.005698 - 1.959964 x root(0.005698))^3 = 0.846354^3 = 0.606256. So c = 23.644 (a table
// of the distribution gives 23.654). The upper limit is 0.256410 / 0.606256 = 0.422941, and the part
// between the tasks is 0.422941 - 0.25 = 0.172941.
//
// For a change of 0.35: change x n = 14. The largest sum of squares with which the change is found is 22.3163:
// 1.959964 x root(22.3163 + 3.8415) + 0.841621 x root(22.3163) = 10.0242 + 3.9758 = 14.0000.
// For each task: 22.3163 / 40 = 0.557908. Between the tasks: 0.172941 + 0.35 x 0.65 = 0.400441.
// The noise can be 0.557908 - 0.400441 = 0.157467. The runs must be 0.25 / 0.157467 = 1.588 times as many.
//
// For a change of 0.3: change x n = 12. The largest sum of squares is 15.7032 (1.959964 x root(15.7032 + 3.8415) +
// 0.841621 x root(15.7032) = 8.6649 + 3.3351 = 12.0000), for each task 0.392581. Between the tasks:
// 0.172941 + 0.3 x 0.7 = 0.382941. The noise can be 0.009640. The runs must be 0.25 / 0.009640 = 25.93 times
// as many. With the variance of the data and no upper limit, the number is 1.419.
//
// For a change of 0.2: change x n = 8. The largest sum of squares is 5.5718 (1.959964 x root(5.5718 + 3.8415) +
// 0.841621 x root(5.5718) = 6.0134 + 1.9866 = 8.0000), for each task 0.139295. Between the tasks:
// 0.172941 + 0.2 x 0.8 = 0.332941, which is more: more runs cannot make the data sufficient.
// For a change of 0.1: the largest sum of squares is 0.0293, for each task 0.000731. Not possible.
// For a change of 0.09: change x n = 3.6, below 1.959964 x root(3.8415) = 3.8415. Not possible.
//
// In these 40 tasks the differences are 0.5 and -0.5 only. The mean of their fourth powers is 0.0625, and
// 0.0625 / 0.256410^2 = 0.9506. This is below 3, the value of a normal distribution, so the degrees of
// freedom stay 39.
func TestRunsFor(t *testing.T) {
	var baseline, candidate [][]float64
	for range 20 {
		baseline = append(baseline, []float64{1, 0}, []float64{1, 1})
		candidate = append(candidate, []float64{1, 1}, []float64{0, 1})
	}
	d := NewDifference(pairs(baseline, candidate))
	if !d.NoiseKnown || !d.NoiseOnEachTask || !within(d.NoiseVariance, 0.25, 2e-6) {
		t.Errorf("NoiseVariance = %.6f, known %v, on each task %v, want 0.25, true, and true", d.NoiseVariance, d.NoiseKnown, d.NoiseOnEachTask)
	}
	for _, change := range []float64{0.09, 0.1, 0.2} {
		if factor, ok := d.RunsFor(change); ok {
			t.Errorf("RunsFor(%v) = %v, want not possible", change, factor)
		}
	}
	factor, ok := d.RunsFor(0.35)
	if !ok || !within(factor, 1.588, 0.002) {
		t.Errorf("RunsFor(0.35) = %v, %v, want 1.588 and true", factor, ok)
	}
	factor, ok = d.RunsFor(0.3)
	if !ok || !within(factor, 25.93, 0.05) {
		t.Errorf("RunsFor(0.3) = %v, %v, want 25.93 and true", factor, ok)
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
	// The 40 tasks of the first case, but one task has one run of the baseline. The
	// noise is known from the other tasks, and it is not measured on each task. The
	// noise of a task with one run can be far from the mean of the others, so there
	// is no number of runs. With two runs for that task, RunsFor(0.35) gives 1.588.
	baseline[39] = []float64{1}
	d = NewDifference(pairs(baseline, candidate))
	if !d.NoiseKnown || d.NoiseOnEachTask {
		t.Errorf("NoiseKnown = %v, NoiseOnEachTask = %v with one run for one task, want true and false", d.NoiseKnown, d.NoiseOnEachTask)
	}
	if factor, ok := d.RunsFor(0.35); ok {
		t.Errorf("RunsFor(0.35) = %v with one run for one task, want not possible", factor)
	}
}

// Few tasks have a difference. The variance of the differences then changes more between two comparisons
// than the chi-square distribution with n - 1 degrees of freedom says, and the upper limit uses fewer
// degrees of freedom. By hand, 100 tasks with 2 runs for each version:
//
//	10 tasks: baseline 1 0, candidate 1 1: d = 0.5, noise 0.25
//	10 tasks: baseline 1 1, candidate 0 1: d = -0.5, noise 0.25
//	80 tasks: baseline 1 1, candidate 1 1: d = 0, noise 0
//
// Variance of d: mean 0, squares 20 x 0.25 = 5, divided by 99 = 0.050505. Noise: 0.025 + 0.025 = 0.05.
// The mean of the fourth powers of d: 20 x 0.0625 / 100 = 0.0125. Divided by the square of the variance:
// 0.0125 / 0.050505^2 = 4.9005. A normal distribution has 3.
//
// The variance of a sample variance is (m4 / variance^2 - (n - 3) / (n - 1)) x variance^2 / n, where m4 is
// the mean of the fourth powers. A chi-square distribution with f degrees of freedom gives
// 2 x variance^2 / f. So f = 2 n / (m4 / variance^2 - (n - 3) / (n - 1)) = 200 / (4.9005 - 0.9798) = 51.011.
// With a normal distribution this is n - 1 = 99.
//
// Wilson and Hilferty with 51.011: 2 / (9 x 51.011) = 0.0043563, and
// (1 - 0.0043563 - 1.959964 x root(0.0043563))^3 = 0.866281^3 = 0.650094. The upper limit is
// 0.050505 / 0.650094 = 0.077689, and the part between the tasks is 0.077689 - 0.05 = 0.027689.
// With 99 degrees of freedom: 0.904896^3 = 0.740963, upper limit 0.068161, between the tasks 0.018161.
//
// For a change of 0.12: change x n = 12, the largest sum of squares is 15.7032 (see TestRunsFor), for each
// task 0.157032. Between the tasks: 0.027689 + 0.12 x 0.88 = 0.133289. The noise can be 0.023743. The runs
// must be 0.05 / 0.023743 = 2.106 times as many. With 99 degrees of freedom the number is 1.503.
//
// For a change of 0.105: change x n = 10.5. The largest sum of squares is 11.4176 (1.959964 x root(11.4176 +
// 3.8415) + 0.841621 x root(11.4176) = 7.6562 + 2.8438 = 10.5000), for each task 0.114176. Between the tasks:
// 0.027689 + 0.105 x 0.895 = 0.121664, which is more: no number. With 99 degrees of freedom, between the
// tasks is 0.112136, and the number is 24.5.
func TestRunsForWhenFewTasksHaveADifference(t *testing.T) {
	var baseline, candidate [][]float64
	for i := range 100 {
		switch {
		case i < 10:
			baseline, candidate = append(baseline, []float64{1, 0}), append(candidate, []float64{1, 1})
		case i < 20:
			baseline, candidate = append(baseline, []float64{1, 1}), append(candidate, []float64{0, 1})
		default:
			baseline, candidate = append(baseline, []float64{1, 1}), append(candidate, []float64{1, 1})
		}
	}
	d := NewDifference(pairs(baseline, candidate))
	if !d.NoiseOnEachTask || !within(d.NoiseVariance, 0.05, 2e-6) || !within(d.SD*d.SD, 0.050505, 2e-6) {
		t.Fatalf("NoiseVariance = %.6f, on each task %v, variance %.6f, want 0.05, true, and 0.050505", d.NoiseVariance, d.NoiseOnEachTask, d.SD*d.SD)
	}
	factor, ok := d.RunsFor(0.12)
	if !ok || !within(factor, 2.106, 0.002) {
		t.Errorf("RunsFor(0.12) = %v, %v, want 2.106 and true", factor, ok)
	}
	if factor, ok := d.RunsFor(0.105); ok {
		t.Errorf("RunsFor(0.105) = %v, want not possible", factor)
	}
}

// The rule for "not different". By hand, 400 tasks with equal scores in the two versions:
// the interval is plus and minus 3.841459 / 403.841459 = 0.009512.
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

// The mean of 0.1, 0.2, and 0.3 and the mean of 0.3, 0.2, and 0.1 are not the same
// number in a computer. That is a rounding error and not a difference of a task.
// Without this rule, 200 such tasks and a margin gave "not different".
func TestARoundingErrorIsNotADifference(t *testing.T) {
	up, down := []float64{0.1, 0.2, 0.3}, []float64{0.3, 0.2, 0.1}
	if Mean(up) == Mean(down) {
		t.Fatal("the two means are the same number, so this test shows nothing")
	}
	tasks := make([]Pair, 200)
	for i := range tasks {
		tasks[i] = Pair{Baseline: up, Candidate: down}
	}
	if d := NewDifference(tasks); d.Different != 0 || d.Mean != 0 || d.SD != 0 {
		t.Errorf("Different, Mean, SD = %d, %g, %g, want 0, 0, 0", d.Different, d.Mean, d.SD)
	}
	if p, ok := ExchangeTest(tasks); p != 1 || !ok {
		t.Errorf("ExchangeTest = %v, %v, want 1: no task has a difference", p, ok)
	}
	// A small difference in the scores is a difference.
	tasks[0] = Pair{Baseline: []float64{0.5}, Candidate: []float64{0.500001}}
	if d := NewDifference(tasks); d.Different != 1 {
		t.Errorf("Different = %d, want 1", d.Different)
	}
}
