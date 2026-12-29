package stats

import "math"

// The points of the normal distribution that the noise numbers use.
const (
	// z975 has 97.5% of the distribution below it. A 95% interval uses it.
	z975 = 1.959964
	// z80 has 80% of the distribution below it. "Found in 80% of the cases" uses it.
	z80 = 0.841621
)

// threePoints is the size of difference that the noise report counts: 3 points.
const threePoints = 0.03

// maxExactTasks is the largest number of tasks with different scores for which
// the difference between two single runs is calculated exactly. The time of the
// exact calculation grows with the square of this number.
const maxExactTasks = 10000

// minMixedTasks is the smallest number of tasks with different scores between
// runs for which the numbers that need the size of the noise are given. With
// fewer tasks, the data cannot show the size of the noise: in the simulation test
// of claim C10, the 95% size is then too small in up to 19% of the cases.
const minMixedTasks = 3

// Noise holds the numbers of the noise report for one version.
// All numbers are in the unit of the score: 0.03 is 3 points.
type Noise struct {
	// MeanScore is the mean of the mean scores of the tasks.
	MeanScore float64
	// PassFail is true when all scores are 0 or 1.
	PassFail bool
	// RunDifference is the mean difference between two runs of one task, without
	// the sign: the mean, over the tasks, of PairDifference. With scores of 0 and 1,
	// it is the share of the tasks where two runs give a different score.
	RunDifference float64
	// MixedTasks is the number of tasks that do not have the same score in all runs.
	MixedTasks int

	// Enough is true when MixedTasks is 3 or more. The numbers below need the size
	// of the noise. They are given only when Enough is true, and are 0 if not.
	Enough bool

	// The next three numbers are about one run of each task against one more run
	// of each task, with no change of the version.

	// Exact is true when the numbers come from the exact distribution, and false
	// when they come from a normal approximation.
	Exact bool
	// Share3 is the share of the cases where the two mean scores differ by 3 points or more.
	Share3 float64
	// Size95 is the size that 95% of the differences are not larger than.
	Size95 float64

	// SmallestChange is the smallest change that a comparison on these tasks could
	// show in 80% of the cases with a 95% interval, in the best case: the candidate
	// has the same noise and the same number of runs, and it changes each task by
	// the same amount. SmallestChange2x is the same with two times the runs. The
	// condition is the one of the comparison (shows). With few tasks, a value can be
	// above 1: no change is that large.
	SmallestChange   float64
	SmallestChange2x float64
}

// NewNoise calculates the noise numbers of one version.
// tasks has the scores of the runs of each task. Each task must have two scores or more.
func NewNoise(tasks [][]float64) Noise {
	n := float64(len(tasks))
	if n == 0 {
		return Noise{PassFail: true}
	}
	out := Noise{PassFail: true}
	var (
		sumMean, sumDiffer float64
		pairVar            float64 // the variance of the sum of (one run minus one more run) over the tasks
		meanVar            float64 // the same for the difference of two task means
		steps              = make([]float64, 0, len(tasks))
	)
	for _, scores := range tasks {
		differ := PairDifference(scores)
		variance := Variance(scores)
		sumMean += Mean(scores)
		sumDiffer += differ
		pairVar += 2 * variance
		meanVar += 2 * variance / float64(len(scores))
		if differ > 0 {
			out.MixedTasks++
		}
		steps = append(steps, differ)
		for _, x := range scores {
			if x != 0 && x != 1 {
				out.PassFail = false
			}
		}
	}
	out.MeanScore = sumMean / n
	out.RunDifference = sumDiffer / n
	if out.MixedTasks < minMixedTasks {
		return out
	}
	out.Enough = true
	// The change is the same on each task, so the noise is all the variance of a task difference.
	out.SmallestChange = smallestShown(n, meanVar/n)
	out.SmallestChange2x = smallestShown(n, meanVar/n/2)

	if out.PassFail && out.MixedTasks <= maxExactTasks {
		// With scores of 0 and 1, the difference between two runs of a task is -1 or +1
		// with the same probability, and PairDifference is the probability that it is not 0.
		// So the sum over the tasks has an exact distribution.
		out.Exact = true
		out.Share3, out.Size95 = exactPair(SignSum(steps), len(tasks))
		return out
	}
	sd := math.Sqrt(pairVar) / n
	out.Share3 = NormalTail(threePoints, sd)
	out.Size95 = z975 * sd
	return out
}

// exactPair returns the share of the cases where the mean scores of two single
// runs differ by 3 points or more, and the size that 95% of the differences are
// not larger than. dist is the distribution of the sum of the differences of the
// tasks (see SignSum), and tasks is the number of tasks.
func exactPair(dist []float64, tasks int) (share3, size95 float64) {
	m := (len(dist) - 1) / 2
	within := dist[m] // the probability that the sum is from -j to +j
	found := false
	for j := 0; j <= m; j++ {
		if j > 0 {
			both := dist[m-j] + dist[m+j]
			within += both
			// |sum| / tasks >= 3 / 100, in whole numbers.
			if 100*j >= 3*tasks {
				share3 += both
			}
		}
		// The small number makes the comparison safe against rounding of the sums.
		if !found && within >= 0.95-1e-12 {
			size95 = float64(j) / float64(tasks)
			found = true
		}
	}
	return share3, size95
}
