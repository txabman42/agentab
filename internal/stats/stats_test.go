package stats

import (
	"math"
	"testing"
)

// near reports if got and want differ by less than 1e-6.
func near(got, want float64) bool {
	return math.Abs(got-want) < 1e-6
}

func TestMean(t *testing.T) {
	tests := []struct {
		name string
		xs   []float64
		want float64
	}{
		// (1 + 0 + 1 + 1) / 4 = 0.75
		{name: "pass and fail", xs: []float64{1, 0, 1, 1}, want: 0.75},
		// (0.2 + 0.4) / 2 = 0.3
		{name: "scores between 0 and 1", xs: []float64{0.2, 0.4}, want: 0.3},
		{name: "one value", xs: []float64{0.5}, want: 0.5},
		{name: "no values", xs: nil, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Mean(tt.xs); !near(got, tt.want) {
				t.Errorf("Mean(%v) = %v, want %v", tt.xs, got, tt.want)
			}
		})
	}
}

func TestVariance(t *testing.T) {
	tests := []struct {
		name string
		xs   []float64
		want float64
	}{
		// Mean 0.75. Squares: 3 x 0.0625 + 0.5625 = 0.75. Divide by 3: 0.25.
		{name: "pass and fail", xs: []float64{1, 0, 1, 1}, want: 0.25},
		// Mean 0.6. Squares: 0.01 + 0.01 + 0.04 = 0.06. Divide by 2: 0.03.
		{name: "scores between 0 and 1", xs: []float64{0.5, 0.5, 0.8}, want: 0.03},
		{name: "all values equal", xs: []float64{1, 1, 1}, want: 0},
		{name: "one value", xs: []float64{1}, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Variance(tt.xs); !near(got, tt.want) {
				t.Errorf("Variance(%v) = %v, want %v", tt.xs, got, tt.want)
			}
		})
	}
}

func TestPairDifference(t *testing.T) {
	tests := []struct {
		name string
		xs   []float64
		want float64
	}{
		// 6 pairs. The 0 differs from each of the three 1: 3 pairs with a difference of 1. 3 / 6.
		{name: "one fail in four runs", xs: []float64{1, 0, 1, 1}, want: 0.5},
		// 6 pairs. Each 1 differs from each 0: 4 pairs with a difference of 1. 4 / 6.
		{name: "two fails in four runs", xs: []float64{1, 1, 0, 0}, want: 2.0 / 3},
		// 3 pairs with the differences 0.3, 0, and 0.3. 0.6 / 3.
		{name: "scores between 0 and 1", xs: []float64{0.2, 0.5, 0.2}, want: 0.2},
		{name: "all runs equal", xs: []float64{1, 1}, want: 0},
		{name: "one run", xs: []float64{1}, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := PairDifference(tt.xs); !near(got, tt.want) {
				t.Errorf("PairDifference(%v) = %v, want %v", tt.xs, got, tt.want)
			}
		})
	}
}

func TestSignSum(t *testing.T) {
	tests := []struct {
		name string
		p    []float64
		want []float64 // want[j+m] is the probability of the sum j, for j from -m to m
	}{
		{name: "no steps", p: nil, want: []float64{1}},
		// One step: -1 and +1 with 0.25 each, 0 with 0.5.
		{name: "one step", p: []float64{0.5}, want: []float64{0.25, 0.5, 0.25}},
		// Two steps that are never 0: the sum is -2, 0, or +2. (1/2)^2 for each of the four sign pairs.
		{name: "two sure steps", p: []float64{1, 1}, want: []float64{0.25, 0, 0.5, 0, 0.25}},
		// First step: -1, 0, +1 with 0.25, 0.5, 0.25. Second step: -1, +1 with 0.5 each.
		// -2: 0.25 x 0.5. -1: 0.5 x 0.5. 0: 0.25 x 0.5 + 0.25 x 0.5. Symmetric.
		{name: "two different steps", p: []float64{0.5, 1}, want: []float64{0.125, 0.25, 0.25, 0.25, 0.125}},
		// A step with probability 0 does not make the range larger.
		{name: "a step that is always 0", p: []float64{0, 0.5, 0}, want: []float64{0.25, 0.5, 0.25}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SignSum(tt.p)
			if len(got) != len(tt.want) {
				t.Fatalf("SignSum(%v) has %d values, want %d", tt.p, len(got), len(tt.want))
			}
			for i := range got {
				if !near(got[i], tt.want[i]) {
					t.Errorf("SignSum(%v)[%d] = %v, want %v", tt.p, i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestNormalTail(t *testing.T) {
	tests := []struct {
		name string
		x    float64
		sd   float64
		want float64
	}{
		// python3 -c "import math; print(math.erfc(1.959964 / math.sqrt(2)))" gives 0.0499999982.
		{name: "the 95% point", x: 1.959964, sd: 1, want: 0.05},
		// python3 -c "import math; print(math.erfc(0.03 / 0.158114 / math.sqrt(2)))" gives 0.8495156.
		{name: "3 points with a standard deviation of 15.8 points", x: 0.03, sd: 0.158114, want: 0.849516},
		{name: "at 0", x: 0, sd: 1, want: 1},
		{name: "no variation, above 0", x: 0.03, sd: 0, want: 0},
		{name: "no variation, at 0", x: 0, sd: 0, want: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NormalTail(tt.x, tt.sd); !near(got, tt.want) {
				t.Errorf("NormalTail(%v, %v) = %v, want %v", tt.x, tt.sd, got, tt.want)
			}
		})
	}
}
