package stats

import "testing"

func TestNewNoise(t *testing.T) {
	// Five tasks with scores of 0 and 1.
	//   A: 1 0      mean 0.5  variance 0.5   pairs that differ: 1 of 1
	//   B: 1 1 0 0  mean 0.5  variance 1/3   pairs that differ: 4 of 6
	//   C: 1 1      mean 1    variance 0     pairs that differ: 0
	//   D: 0 0 0    mean 0    variance 0     pairs that differ: 0
	//   E: 0 1      mean 0.5  variance 0.5   pairs that differ: 1 of 1
	// Mean score: (0.5 + 0.5 + 1 + 0 + 0.5) / 5 = 0.5.
	// Tasks with different scores: A, B, and E.
	// Two runs differ: (1 + 2/3 + 0 + 0 + 1) / 5 = 0.533333.
	//
	// One run against one run. Take two different runs of each task, second minus first.
	//   A and E: -1 or +1, 1/2 each.  B: -1 or +1, 1/3 each, and 0 with 1/3.  C and D: 0.
	//   A plus E: -2 (1/4), 0 (1/2), +2 (1/4).
	//   Sum of all: -3 (1/12), -2 (1/12), -1 (1/12 + 2/12), 0 (2/12), +1 (3/12), +2 (1/12), +3 (1/12).
	// The difference of the mean scores is the sum divided by 5: 0 points (2/12), 20 (6/12), 40 (2/12), 60 (2/12).
	//   3 points or more: 10/12.
	//   95% size: 40 points or less has 10/12, which is below 95%. 60 points or less has 1. Size 0.6.
	//
	// Smallest change, best case (the condition of a comparison, docs/adr/0021): with S as the sum of
	// (2 x variance / runs), it is (1.959964 x root(S + 3.841459) + 0.841621 x root(S)) / 5.
	//   A: 2 x 0.5 / 2 = 0.5.  B: 2 x (1/3) / 4 = 1/6.  E: 0.5.  S = 7/6.
	//   Roots 2.237884 and 1.080123: (4.386172 + 0.909055) / 5 = 1.0590454.
	//   With two times the runs, S = 7/12: roots 2.103519 and 0.763763: (4.122821 + 0.642799) / 5 = 0.9531240.
	got := NewNoise([][]float64{{1, 0}, {1, 1, 0, 0}, {1, 1}, {0, 0, 0}, {0, 1}})
	want := Noise{
		MeanScore:        0.5,
		PassFail:         true,
		RunDifference:    0.533333,
		MixedTasks:       3,
		Enough:           true,
		Exact:            true,
		Share3:           10.0 / 12,
		Size95:           0.6,
		SmallestChange:   1.0590454,
		SmallestChange2x: 0.9531240,
	}
	checkNoise(t, got, want)
}

// With 100 tasks, a difference of 3 tasks is exactly 3 points. It must count as
// "3 points or more".
func TestNewNoiseADifferenceOfExactly3Points(t *testing.T) {
	// 100 tasks with two runs: 31 tasks have the scores 1 and 0, 40 have 1 and 1, 29 have 0 and 0.
	// Mean score: (31 x 0.5 + 40) / 100 = 0.555. Two runs differ on 31 of 100 tasks.
	//
	// One run against one run: each of the 31 tasks gives -1 or +1, 1/2 each. Their sum S is an
	// odd number, and P(S = 2k - 31) is C(31, k) / 2^31.
	//   3 points or more is |S| of 3 or more: 1 - P(|S| = 1) = 1 - 2 x C(31, 15) / 2^31
	//   = 1 - 300540195 / 1073741824 = 0.720100. If |S| = 3 did not count, the result would be 0.473130.
	//   95% size: P(|S| <= 9) = 0.929244 and P(|S| <= 11) = 0.970551. Size 11 tasks = 0.11.
	//   The command for these four numbers:
	//   python3 -c "from math import comb; p = lambda j: sum(comb(31, k) for k in range(32) if abs(2*k - 31) <= j) / 2**31; print(1 - p(1), 1 - p(3), p(9), p(11))"
	//
	// Smallest change: S is 31 x 0.5 = 15.5.
	//   Roots 4.397893 and 3.937004: (8.619712 + 3.313465) / 100 = 0.1193318.
	//   With two times the runs, S = 7.75: roots 3.404623 and 2.783882: (6.672938 + 2.342974) / 100 = 0.0901591.
	var tasks [][]float64
	for i := range 100 {
		switch {
		case i < 31:
			tasks = append(tasks, []float64{1, 0})
		case i < 71:
			tasks = append(tasks, []float64{1, 1})
		default:
			tasks = append(tasks, []float64{0, 0})
		}
	}
	want := Noise{
		MeanScore:        0.555,
		PassFail:         true,
		RunDifference:    0.31,
		MixedTasks:       31,
		Enough:           true,
		Exact:            true,
		Share3:           0.720100,
		Size95:           0.11,
		SmallestChange:   0.1193318,
		SmallestChange2x: 0.0901591,
	}
	checkNoise(t, NewNoise(tasks), want)
}

func TestNewNoiseScoresBetween0And1(t *testing.T) {
	// Three tasks with scores that are not 0 or 1.
	//   A: 0.2 0.4      mean 0.3  variance 0.02
	//   B: 0.5 0.5 0.8  mean 0.6  variance 0.03
	//   C: 0.9 0.7      mean 0.8  variance 0.02
	// Mean score: 1.7 / 3 = 0.566667. Tasks with different scores: 3.
	// Two runs of a task differ by: A 0.2, B (0 + 0.3 + 0.3) / 3 = 0.2, C 0.2. Mean 0.2.
	//
	// One run against one run, normal approximation: the variance of the difference of the mean scores is
	// (2 x 0.02 + 2 x 0.03 + 2 x 0.02) / 3^2 = 0.14 / 9 = 0.0155556. Standard deviation 0.124722.
	//   95% size: 1.959964 x 0.124722 = 0.244450.
	//   3 points or more: python3 -c "import math; print(math.erfc(0.03 / 0.124722 / math.sqrt(2)))" gives 0.8099156.
	//
	// Smallest change: S = 0.02 + 0.02 + 0.02 = 0.06. The result is above 1: 3 tasks cannot show a change.
	//   Roots 1.975211 and 0.244949: (3.871343 + 0.206154) / 3 = 1.3591656.
	//   With two times the runs, S = 0.03: roots 1.967602 and 0.173205: (3.856430 + 0.145773) / 3 = 1.3340676.
	got := NewNoise([][]float64{{0.2, 0.4}, {0.5, 0.5, 0.8}, {0.9, 0.7}})
	want := Noise{
		MeanScore:        0.566667,
		PassFail:         false,
		RunDifference:    0.2,
		MixedTasks:       3,
		Enough:           true,
		Exact:            false,
		Share3:           0.8099156,
		Size95:           0.244450,
		SmallestChange:   1.3591656,
		SmallestChange2x: 1.3340676,
	}
	checkNoise(t, got, want)
}

// The smallest change of the noise report is the limit of the condition that the
// comparison uses for "found in 80% of the cases" (shows), with the variance of the
// noise only. A formula with no added tasks fails here (docs/adr/0021): for 20 tasks with
// 10 runs, a comparison found a change of the size that it gave in 5% of the cases.
func TestNoiseSmallestChangeIsTheLimitOfTheComparison(t *testing.T) {
	for _, tt := range []struct{ tasks, ones, runs int }{{20, 4, 10}, {50, 4, 10}, {100, 1, 10}, {97, 2, 4}, {400, 1, 2}} {
		tasks := make([][]float64, tt.tasks)
		for i := range tasks {
			tasks[i] = append(repeat(tt.ones, 1), repeat(tt.runs-tt.ones, 0)...)
		}
		got := NewNoise(tasks)
		n := float64(tt.tasks)
		variance := 2 * Variance(tasks[0]) / float64(tt.runs)
		for _, c := range []struct{ change, variance float64 }{{got.SmallestChange, variance}, {got.SmallestChange2x, variance / 2}} {
			if !shows(c.change*1.0001, n, c.variance) || shows(c.change*0.9999, n, c.variance) {
				t.Errorf("%+v: the smallest change %.5f is not the limit of the comparison", tt, c.change)
			}
		}
	}
}

func TestNewNoiseTooLittleVariation(t *testing.T) {
	tests := []struct {
		name  string
		tasks [][]float64
		want  Noise
	}{
		{
			// Each task has the same score in all its runs.
			name:  "no task has different scores",
			tasks: [][]float64{{1, 1}, {0, 0, 0}, {1, 1}},
			want:  Noise{MeanScore: 2.0 / 3, PassFail: true},
		},
		{
			// Two tasks have different scores. That is fewer than 3, so the numbers that
			// need the size of the noise are not given.
			// Mean score: (0.5 + 0.5 + 1 + 0) / 4. Two runs differ: (1 + 2/3) / 4 = 0.416667.
			name:  "two tasks have different scores",
			tasks: [][]float64{{1, 0}, {1, 1, 0, 0}, {1, 1}, {0, 0, 0}},
			want:  Noise{MeanScore: 0.5, PassFail: true, RunDifference: 0.416667, MixedTasks: 2},
		},
		{
			name:  "no tasks",
			tasks: nil,
			want:  Noise{PassFail: true},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkNoise(t, NewNoise(tt.tasks), tt.want)
		})
	}
}

func checkNoise(t *testing.T, got, want Noise) {
	t.Helper()
	if got.PassFail != want.PassFail || got.Enough != want.Enough || got.Exact != want.Exact || got.MixedTasks != want.MixedTasks {
		t.Errorf("PassFail, Enough, Exact, MixedTasks = %v, %v, %v, %d, want %v, %v, %v, %d",
			got.PassFail, got.Enough, got.Exact, got.MixedTasks, want.PassFail, want.Enough, want.Exact, want.MixedTasks)
	}
	numbers := []struct {
		name      string
		got, want float64
	}{
		{"MeanScore", got.MeanScore, want.MeanScore},
		{"RunDifference", got.RunDifference, want.RunDifference},
		{"Share3", got.Share3, want.Share3},
		{"Size95", got.Size95, want.Size95},
		{"SmallestChange", got.SmallestChange, want.SmallestChange},
		{"SmallestChange2x", got.SmallestChange2x, want.SmallestChange2x},
	}
	for _, n := range numbers {
		if !near(n.got, n.want) {
			t.Errorf("%s = %v, want %v", n.name, n.got, n.want)
		}
	}
}
