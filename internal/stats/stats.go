// Package stats has the statistics of agentab as pure functions.
// It reads no files, has no options, and writes no output.
package stats

import (
	"math"
	"slices"
)

// Mean returns the mean of xs. It returns 0 when xs is empty.
func Mean(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	sum := 0.0
	for _, x := range xs {
		sum += x
	}
	return sum / float64(len(xs))
}

// Variance returns the sample variance of xs (the divisor is the number of values minus 1).
// It returns 0 when xs has fewer than two values.
func Variance(xs []float64) float64 {
	if len(xs) < 2 {
		return 0
	}
	m := Mean(xs)
	sum := 0.0
	for _, x := range xs {
		sum += (x - m) * (x - m)
	}
	return sum / float64(len(xs)-1)
}

// PairDifference returns the mean difference between two values of xs, without
// the sign, over all pairs of values. With values of 0 and 1, this is the share
// of the pairs that are not equal. It returns 0 when xs has fewer than two values.
func PairDifference(xs []float64) float64 {
	n := len(xs)
	if n < 2 {
		return 0
	}
	// A loop over all pairs needs a time that grows with the square of n. In the
	// order of size, the step from value i-1 to value i is a part of the difference
	// of each pair with one value below the step and one above: i x (n-i) pairs.
	// Equal values have a step of exactly 0, so the result is then exactly 0.
	sorted := slices.Clone(xs)
	slices.Sort(sorted)
	sum := 0.0
	for i := 1; i < n; i++ {
		sum += (sorted[i] - sorted[i-1]) * float64(i) * float64(n-i)
	}
	return sum / (float64(n) * float64(n-1) / 2)
}

// SignSum returns the distribution of the sum of independent steps.
// Step i is -1 or +1 with probability p[i]/2 each, and 0 with probability 1-p[i].
// Let m be the number of steps with a probability above 0. The result has 2m+1 values:
// the value at index j+m is the probability that the sum is j.
func SignSum(p []float64) []float64 {
	m := 0
	for _, q := range p {
		if q > 0 {
			m++
		}
	}
	dist := make([]float64, 2*m+1)
	next := make([]float64, 2*m+1)
	dist[m] = 1
	done := 0 // the sum of the steps so far is from -done to +done
	for _, q := range p {
		if q <= 0 {
			continue
		}
		for j := m - done - 1; j <= m+done+1; j++ {
			v := (1 - q) * dist[j]
			if j > 0 {
				v += q / 2 * dist[j-1]
			}
			if j < 2*m {
				v += q / 2 * dist[j+1]
			}
			next[j] = v
		}
		dist, next = next, dist
		done++
	}
	return dist
}

// NormalTail returns the probability that a normal variable with mean 0 and
// standard deviation sd is x or more from 0, in the two directions together.
// With sd 0 the variable is always 0.
func NormalTail(x, sd float64) float64 {
	if x <= 0 {
		return 1
	}
	if sd <= 0 {
		return 0
	}
	return math.Erfc(x / sd / math.Sqrt2)
}
