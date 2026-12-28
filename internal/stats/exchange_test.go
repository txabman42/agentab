package stats

import (
	"math"
	"testing"
)

// pairsOf makes one pair for each difference: the baseline has the score 0 or 1,
// and the candidate has the score that gives the difference.
func pairsOf(differences ...float64) []Pair {
	out := make([]Pair, len(differences))
	for i, d := range differences {
		if d >= 0 {
			out[i] = Pair{Baseline: []float64{0}, Candidate: []float64{d}}
		} else {
			out[i] = Pair{Baseline: []float64{1}, Candidate: []float64{1 + d}}
		}
	}
	return out
}

func repeat(n int, d float64) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = d
	}
	return out
}

// The expected values are calculations by hand. When each task changes fully, the
// test is the sign test: with n tasks and k of them down, the value is two times
// the sum of C(n, i) for i from 0 to k, divided by 2^n.
func TestExchangeTestKnownAnswers(t *testing.T) {
	tests := []struct {
		name  string
		pairs []Pair
		want  float64
	}{
		{
			// 2 x (C(10,0) + C(10,1) + C(10,2)) / 1024 = 2 x 56 / 1024.
			name:  "10 tasks change fully, 8 up and 2 down",
			pairs: pairsOf(append(repeat(8, 1), repeat(2, -1)...)...),
			want:  112.0 / 1024,
		},
		{
			// 2 x (1 + 10) / 1024.
			name:  "10 tasks change fully, 9 up and 1 down",
			pairs: pairsOf(append(repeat(9, 1), -1)...),
			want:  22.0 / 1024,
		},
		{
			// 2 / 2^6.
			name:  "6 tasks change fully, all up",
			pairs: pairsOf(repeat(6, 1)...),
			want:  2.0 / 64,
		},
		{
			// 13 tasks, 10 up and 3 down: 2 x (1 + 13 + 78 + 286) / 8192.
			name:  "13 tasks change fully, 10 up and 3 down",
			pairs: pairsOf(append(repeat(10, 1), repeat(3, -1)...)...),
			want:  756.0 / 8192,
		},
		{
			// A task with no difference does not count: the same as 6 tasks, all up.
			name:  "tasks with no difference do not change the value",
			pairs: pairsOf(append(repeat(6, 1), repeat(30, 0)...)...),
			want:  2.0 / 64,
		},
		{
			// Differences 0.5, 0.25, -0.25. The sum is 0.5. The 8 sums with exchanged
			// signs are 1, 0.5, 0.5, 0, 0, -0.5, -0.5, -1. Six of them are 0.5 or more
			// from 0.
			name:  "scores that are not 0 or 1",
			pairs: pairsOf(0.5, 0.25, -0.25),
			want:  6.0 / 8,
		},
		{
			// Scores of 0 and 1 with 2 runs: the differences are 1, 0.5, 0.5, -0.5.
			// The sum is 1.5. Of the 16 sums, those that are 1.5 or more from 0:
			// +1+0.5+0.5+0.5 = 2.5, three with one 0.5 down = 1.5, and the same four
			// with all signs exchanged. 8 of 16.
			name: "scores of 0 and 1 with two runs",
			pairs: []Pair{
				{Baseline: []float64{0, 0}, Candidate: []float64{1, 1}},
				{Baseline: []float64{0, 0}, Candidate: []float64{1, 0}},
				{Baseline: []float64{1, 0}, Candidate: []float64{1, 1}},
				{Baseline: []float64{1, 1}, Candidate: []float64{0, 1}},
			},
			want: 8.0 / 16,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := ExchangeTest(tt.pairs)
			if !ok || !within(got, tt.want, 1e-12) {
				t.Errorf("ExchangeTest = %v, %v, want %v, true", got, ok, tt.want)
			}
		})
	}
}

// With many tasks and scores of 0 and 1, the value comes from a sum over all counts
// and not from a list of all 2^n cases. For tasks that change fully it is the sign
// test, which this test calculates again from the binomial numbers.
func TestExchangeTestWithManyTasksIsTheSignTest(t *testing.T) {
	for _, tt := range []struct{ up, down int }{{30, 13}, {60, 40}, {215, 185}, {26, 24}} {
		n := tt.up + tt.down
		// The probability of "down" tasks or fewer, or "up" tasks or more, of n.
		want := 0.0
		for k := 0; k <= n; k++ {
			if k <= tt.down || k >= tt.up {
				lg, _ := math.Lgamma(float64(n + 1))
				lk, _ := math.Lgamma(float64(k + 1))
				lnk, _ := math.Lgamma(float64(n - k + 1))
				want += math.Exp(lg - lk - lnk - float64(n)*math.Ln2)
			}
		}
		got, ok := ExchangeTest(pairsOf(append(repeat(tt.up, 1), repeat(tt.down, -1)...)...))
		if !ok || !within(got, want, 1e-9) {
			t.Errorf("%d up and %d down: ExchangeTest = %v, %v, want %v, true", tt.up, tt.down, got, ok, want)
		}
	}
}

// The two ways to calculate the value agree: the list of all cases (for few tasks)
// and the sum over all counts (for scores of 0 and 1).
func TestExchangeTestTheTwoWaysAgree(t *testing.T) {
	binary := []Pair{
		{Baseline: []float64{0, 0, 1, 1}, Candidate: []float64{1, 1, 1, 0}},
		{Baseline: []float64{0, 1}, Candidate: []float64{1}},
		{Baseline: []float64{1, 1, 1}, Candidate: []float64{0, 1, 0, 1}},
		{Baseline: []float64{0}, Candidate: []float64{1, 1, 0}},
		{Baseline: []float64{1, 0, 0}, Candidate: []float64{0, 0}},
		{Baseline: []float64{0, 0}, Candidate: []float64{1, 1}},
		{Baseline: []float64{0}, Candidate: []float64{1}},
	}
	// The same differences with scores that are not 0 or 1: each score is moved by a
	// small amount that does not change the difference of the task.
	moved := make([]Pair, len(binary))
	for i, p := range binary {
		moved[i] = Pair{Baseline: []float64{0.25}, Candidate: []float64{0.25 + Mean(p.Candidate) - Mean(p.Baseline)}}
	}
	a, okA := ExchangeTest(binary)
	b, okB := ExchangeTest(moved)
	if !okA || !okB || !within(a, b, 1e-12) {
		t.Errorf("ExchangeTest = %v, %v with scores of 0 and 1 and %v, %v with other scores, want the same value", a, okA, b, okB)
	}
}

func TestExchangeTestWhenTheValueIsNotCalculated(t *testing.T) {
	t.Run("no task has a difference", func(t *testing.T) {
		if got, ok := ExchangeTest(pairsOf(repeat(12, 0)...)); !ok || got != 1 {
			t.Errorf("ExchangeTest = %v, %v, want 1, true", got, ok)
		}
	})
	t.Run("no tasks", func(t *testing.T) {
		if got, ok := ExchangeTest(nil); !ok || got != 1 {
			t.Errorf("ExchangeTest = %v, %v, want 1, true", got, ok)
		}
	})
	t.Run("too many tasks with scores that are not 0 or 1", func(t *testing.T) {
		differences := make([]float64, 3000)
		for i := range differences {
			differences[i] = 0.5 + 0.0001*float64(i)
		}
		if _, ok := ExchangeTest(pairsOf(differences...)); ok {
			t.Error("ExchangeTest gives a value for 3000 tasks with scores that are not 0 or 1, want ok = false")
		}
	})
}

// With more than 20 tasks and scores that are not 0 or 1, the test rounds each
// difference to a grid. The value must not be below the exact value, and the grid
// can add only a little.
//
// The 25 differences are whole numbers of 0.01. The exact value comes from a sum
// over all 2^25 cases in whole numbers (Python, fractions): the number of cases
// where the sum is as far from 0 as the sum of the data, divided by 2^25. "upper"
// is the same count for a sum that is 25 grid steps nearer to 0 (one step is
// 0.95 / 1000), which is the most that the rounding can add.
//
//	4 tasks down (0.95, 0.90, 0.88, 0.91): sum 6.55, 1,160,782 cases, exact 0.034593999, upper 0.035182476
//	5 tasks down (and 0.82):               sum 4.91, 3,941,664 cases, exact 0.117470741, upper 0.119015574
func TestExchangeTestWithAGridIsNotBelowTheExactValue(t *testing.T) {
	sizes := []float64{
		0.95, 0.90, 0.88, 0.12, 0.75, 0.60, 0.30, 0.45, 0.82, 0.91, 0.05, 0.66, 0.70,
		0.41, 0.58, 0.93, 0.22, 0.17, 0.64, 0.77, 0.08, 0.35, 0.49, 0.26, 0.84,
	}
	tests := []struct {
		name         string
		down         []int
		exact, upper float64
	}{
		{name: "4 tasks down", down: []int{0, 1, 2, 9}, exact: 0.034593999, upper: 0.035182476},
		{name: "5 tasks down", down: []int{0, 1, 2, 8, 9}, exact: 0.117470741, upper: 0.119015574},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			differences := append([]float64(nil), sizes...)
			for _, i := range tt.down {
				differences[i] = -differences[i]
			}
			got, ok := ExchangeTest(pairsOf(differences...))
			if !ok || got < tt.exact-1e-9 || got > tt.upper+1e-9 {
				t.Errorf("ExchangeTest = %.9f, %v, want a value from %.9f to %.9f", got, ok, tt.exact, tt.upper)
			}
		})
	}
}

// The value is symmetric: the same when the two versions are exchanged.
func TestExchangeTestIsSymmetric(t *testing.T) {
	pairs := pairsOf(1, 1, 1, -1, 0.5, 0.5, -0.25, 1, 1, 0, 1)
	other := make([]Pair, len(pairs))
	for i, p := range pairs {
		other[i] = Pair{Baseline: p.Candidate, Candidate: p.Baseline}
	}
	a, _ := ExchangeTest(pairs)
	b, _ := ExchangeTest(other)
	if !within(a, b, 1e-12) {
		t.Errorf("ExchangeTest = %v and %v with the versions exchanged, want the same value", a, b)
	}
}
