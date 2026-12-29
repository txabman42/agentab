package stats

import "math"

// Pair has the scores of one task for the two versions of a comparison.
// Each version must have one score or more.
type Pair struct {
	Baseline  []float64
	Candidate []float64
}

// Difference holds the numbers of one comparison: the candidate minus the baseline,
// with the task as the unit. All numbers are in the unit of the score: 0.03 is 3 points.
type Difference struct {
	// Tasks is the number of tasks.
	Tasks int
	// Different is the number of tasks with a difference that is not 0.
	Different int
	// BaselineMean and CandidateMean are the means of the mean scores of the tasks.
	BaselineMean, CandidateMean float64
	// Mean is the mean of the differences of the tasks.
	Mean float64
	// Low and High are the ends of the 95% interval of the difference, for the kind
	// of work that the tasks are a sample of. The interval never has zero width.
	Low, High float64
	// SD is the standard deviation of the differences of the tasks. It is 0 with one task.
	SD float64
	// NoiseVariance is the part of the variance of a task difference that comes from
	// the variation between runs: the mean, over the tasks, of the variance of the
	// runs divided by their number, for the two versions together. It is known only
	// when each version has a task with two runs or more.
	NoiseVariance float64
	NoiseKnown    bool
	// NoiseOnEachTask is true when each task has two runs or more in each version.
	// If it is false, NoiseVariance is the mean of the tasks with two runs or more
	// only, and the noise of the other tasks can be far from it.
	NoiseOnEachTask bool
	// NotConfirmed is true when the interval does not hold 0, but the exact test that
	// exchanges the two versions on each task (ExchangeTest) gives a probability
	// above 0.05. The data are then not sufficient for "better" or "worse".
	NotConfirmed bool

	// The sums that the interval uses: the sum of the task differences and the sum
	// of their squares.
	sum, squares float64
	// fourth is the sum of the fourth powers of the task differences minus their mean.
	fourth float64
}

// addedWeight is the weight of the tasks that the interval adds to the data.
const addedWeight = z975 * z975

// exchangeLimit is the largest probability of ExchangeTest with which an interval
// that does not hold 0 is confirmed.
const exchangeLimit = 0.05

// sameScore is the largest difference of two mean scores that counts as no difference.
// The same scores in a different order can give two means that differ by a rounding
// error of the computer (about 1e-17 for few runs).
const sameScore = 1e-9

// taskDifference returns the difference of one task: the mean score of the candidate
// minus the mean score of the baseline. It is exactly 0 when only a rounding error is left.
func taskDifference(p Pair) float64 {
	d := Mean(p.Candidate) - Mean(p.Baseline)
	if math.Abs(d) <= sameScore {
		return 0
	}
	return d
}

// NewDifference calculates the numbers of a comparison from the scores of each task.
// It returns the zero value when pairs is empty.
//
// The interval comes from the mean differences of the tasks, with added tasks
// (see interval). When it does not hold 0, the exact test that exchanges the two
// versions must confirm it (see ExchangeTest).
// docs/adr/0011-the-interval-method.md has the reasons and the source.
func NewDifference(pairs []Pair) Difference {
	n := float64(len(pairs))
	if n == 0 {
		return Difference{}
	}
	out := Difference{Tasks: len(pairs)}
	var (
		sumBase, sumCand     float64
		noiseBase, noiseCand float64
		manyBase, manyCand   int // the tasks with two runs or more
	)
	differences := make([]float64, len(pairs))
	for i, p := range pairs {
		d := taskDifference(p)
		differences[i] = d
		sumBase += Mean(p.Baseline)
		sumCand += Mean(p.Candidate)
		if d != 0 {
			out.Different++
		}
		out.sum += d
		out.squares += d * d
		if k := len(p.Baseline); k > 1 {
			noiseBase += Variance(p.Baseline) / float64(k)
			manyBase++
		}
		if k := len(p.Candidate); k > 1 {
			noiseCand += Variance(p.Candidate) / float64(k)
			manyCand++
		}
	}
	out.BaselineMean = sumBase / n
	out.CandidateMean = sumCand / n
	out.Mean = out.sum / n
	if n > 1 {
		// The sum of the squares of (d - mean) is the sum of the squares minus n x mean^2.
		// A small negative result can come from rounding when all differences are equal.
		out.SD = math.Sqrt(max(out.squares-n*out.Mean*out.Mean, 0) / (n - 1))
	}
	for _, d := range differences {
		d -= out.Mean
		out.fourth += d * d * d * d
	}
	if manyBase > 0 && manyCand > 0 {
		out.NoiseKnown = true
		out.NoiseOnEachTask = manyBase == len(pairs) && manyCand == len(pairs)
		out.NoiseVariance = noiseBase/float64(manyBase) + noiseCand/float64(manyCand)
	}
	out.Low, out.High = interval(out.sum, out.squares, out.Tasks, addedWeight)
	if out.Low > 0 || out.High < 0 {
		out.NotConfirmed = !exchangeConfirms(pairs, out.sum, out.squares)
	}
	return out
}

// exchangeConfirms reports if ExchangeTest gives a probability of 0.05 or less.
// It is also true when the test is not calculated (see ExchangeTest).
func exchangeConfirms(pairs []Pair, sum, squares float64) bool {
	// A known limit for a sum of values that each have a random sign (Hoeffding):
	// the probability is not above 2 x exp(-sum^2 / (2 x squares)). When the limit
	// is small, the exact calculation is not necessary.
	if 2*math.Exp(-sum*sum/(2*squares)) <= exchangeLimit {
		return true
	}
	p, ok := ExchangeTest(pairs)
	return !ok || p <= exchangeLimit
}

// countOnes returns the number of scores that are 1, and if all scores are 0 or 1.
func countOnes(xs []float64) (ones float64, binary bool) {
	for _, x := range xs {
		switch x {
		case 1:
			ones++
		case 0:
		default:
			return 0, false
		}
	}
	return ones, true
}

// interval returns the 95% interval for the mean of the task differences:
//
//	centre   = sum / (n + weight)
//	variance = (squares + weight) / (n + weight) - centre^2
//	interval = centre -+ z x root(variance / (n + weight)), limited to the range from -1 to 1
//
// The formula adds tasks that are not real to the data, with a total weight of
// weight: one half with a difference of +1 and one half with -1. So the variance is
// not near 0 when few tasks have a difference, and the interval never has zero
// width. sum is the sum of the task differences and squares the sum of their squares.
//
// With a weight of 2, this is the Bonett-Price interval for repeated runs of the
// Python package evalstats (function bonett_price_paired_ci_multirun_cluster of
// evalstats 0.3.4, MIT license, copyright 2026 Ian Arawjo). This is a new
// implementation from the formula. agentab uses a weight of z^2 (addedWeight):
// with no task that has a difference, the interval is then plus and minus
// z^2 / (n + z^2), the Wilson limit for "0 of n".
func interval(sum, squares float64, tasks int, weight float64) (low, high float64) {
	n := float64(tasks) + weight
	centre := sum / n
	variance := max((squares+weight)/n-centre*centre, 0)
	half := z975 * math.Sqrt(variance/n)
	return max(centre-half, -1), min(centre+half, 1)
}

// StandardError returns the standard error of the mean of the task differences:
// the standard deviation divided by the root of the number of tasks. The second
// implementation in validation/ gives the same number. The interval does not come
// from this number alone.
func (d Difference) StandardError() float64 {
	if d.Tasks == 0 {
		return 0
	}
	return d.SD / math.Sqrt(float64(d.Tasks))
}

// shows reports if a comparison with n tasks finds a true difference of the size
// change in 80% of the cases, when the task differences have the variance variance.
//
// The interval excludes 0 when the sum of the task differences is above
// z x root(squares + weight), where squares is n x variance. The sum has a mean of
// change x n and a standard deviation of root(squares).
func shows(change, n, variance float64) bool {
	squares := n * variance
	return change*n >= z975*math.Sqrt(squares+addedWeight)+z80*math.Sqrt(squares)
}

// varianceWith returns the variance of the task differences that "what is missing"
// uses for a true difference of the size change: the variance in the data, and the
// variance that the part of the change that is not in the data can add.
//
// The reason: when a version passes or fails almost all tasks, the data have
// almost no variance. A larger true difference then brings variance with it. The
// addition is the careful one: a share e of the tasks carries all of that part of
// the change (they go from pass to fail in all runs). That adds e x (1 - e) to the
// variance between the tasks, and more runs do not make it smaller. A change that
// is spread over the tasks adds less, so the numbers are then larger than
// necessary (docs/adr/0015-what-is-missing.md).
func (d Difference) varianceWith(change float64) float64 {
	e := min(max(change-math.Abs(d.Mean), 0), 1)
	return d.SD*d.SD + e*(1-e)
}

// smallestShown returns the smallest change for which shows is true with n tasks,
// when the variance does not depend on the change.
func smallestShown(n, variance float64) float64 {
	squares := n * variance
	return (z975*math.Sqrt(squares+addedWeight) + z80*math.Sqrt(squares)) / n
}

// SmallestChange returns the smallest true difference that a comparison with these
// tasks and runs finds in 80% of the cases or more. It is 0 when these tasks cannot
// show a difference of any size.
func (d Difference) SmallestChange() float64 {
	n := float64(d.Tasks)
	if n == 0 || !shows(1, n, d.varianceWith(1)) {
		return 0
	}
	// In most data, one value divides the changes that are found from those that are
	// not. When the mean in the data is large against its variation, there are two
	// such values: changes up to about the mean are found, larger changes are not
	// (the variance that a change can add starts at the mean), and changes above the
	// second value are found again. The search then returns one of the two values.
	low, high := 0.0, 1.0
	for range 50 {
		mid := (low + high) / 2
		if shows(mid, n, d.varianceWith(mid)) {
			high = mid
		} else {
			low = mid
		}
	}
	return high
}

// TasksFor returns the number of tasks with which a comparison finds a true
// difference of the size change in 80% of the cases or more, with the same runs for
// each task and the same variation between the tasks. change must be above 0.
func (d Difference) TasksFor(change float64) int {
	variance := d.varianceWith(change)
	// A number from a file decides the size of the variance. The limit keeps the search short.
	const limit = 1e15
	high := 1.0
	for high < limit && !shows(change, high, variance) {
		high *= 2
	}
	if high >= limit {
		return limit
	}
	low := high / 2 // not sufficient, or 0.5
	for high-low > 1 {
		mid := math.Floor((low + high) / 2)
		if shows(change, mid, variance) {
			high = mid
		} else {
			low = mid
		}
	}
	return int(high)
}

// RunsFor returns by how much the number of runs for each task must be multiplied,
// with the same tasks, so that a comparison finds a true difference of the size
// change in 80% of the cases or more. More runs make only the noise between runs
// smaller. ok is false when the noise is not measured on each task, or when the
// variation between the tasks alone can be too large: more runs cannot make the
// data sufficient then. change is above 0 and not above 1.
func (d Difference) RunsFor(change float64) (factor float64, ok bool) {
	// The calculation takes NoiseVariance as the noise of all tasks. With one run
	// for some tasks it is the noise of the other tasks only. When these are the
	// tasks with much noise, all variation looks like noise, and the number of runs
	// is much too small.
	if !d.NoiseOnEachTask || d.NoiseVariance <= 0 {
		return 0, false
	}
	// The largest sum of squares s^2 with which the change is found (see shows):
	// z x root(s^2 + weight) + z80 x s = total, where total is change x n. In s:
	// (z^2 - z80^2) s^2 + 2 x total x z80 x s + z^2 x weight - total^2 = 0.
	total := change * float64(d.Tasks)
	if total <= z975*math.Sqrt(addedWeight) {
		return 0, false
	}
	a := z975*z975 - z80*z80
	s := (-total*z80 + math.Sqrt(total*total*z80*z80+a*(total*total-z975*z975*addedWeight))) / a
	target := s * s / float64(d.Tasks)
	// The variation between the tasks is the variance of the task differences minus
	// the noise. The variance comes from these tasks only, so it can be too small by
	// chance, and the number of runs is then too small. The calculation uses the
	// upper limit of the variance: the true variance is above it in about 2.5% of
	// the cases. The limit is SD^2 x f / c, where c is the 2.5% point of the
	// chi-square distribution with f degrees of freedom. The formula of Wilson and
	// Hilferty gives c / f as the third power of 1 - k - z x root(k), with
	// k = 2 / (9 f).
	//
	// For differences with a normal distribution, f is n - 1. When few tasks have a
	// difference, the variance changes more between two comparisons than that. The
	// variance of a sample variance is (m4 / SD^4 - (n - 3) / (n - 1)) x SD^4 / n,
	// where m4 is the mean of the fourth powers of the differences minus their mean.
	// The chi-square distribution gives 2 x SD^4 / f. So f is 2n divided by the
	// first factor, and not above n - 1. For all data it is above 2, so the power
	// is above 0. Rounding can make it smaller when all differences are almost equal.
	// total is above 3.84 here, so there are 4 tasks or more.
	n := float64(d.Tasks)
	free := n - 1
	if d.SD > 0 {
		spread := d.fourth/(n*d.SD*d.SD*d.SD*d.SD) - (n-3)/(n-1)
		if spread > 2*n/(n-1) {
			free = max(2*n/spread, 2)
		}
	}
	k := 2 / (9 * free)
	c := 1 - k - z975*math.Sqrt(k)
	upper := d.SD * d.SD / (c * c * c)
	// The variance that the change can add is between the tasks (see varianceWith),
	// so more runs do not make it smaller.
	between := max(upper-d.NoiseVariance, 0) + d.varianceWith(change) - d.SD*d.SD
	if between >= target {
		return 0, false
	}
	return d.NoiseVariance / (target - between), true
}

// Inside reports if the interval is so far inside the range from -margin to
// +margin that the verdict can be "not different". Each end of the interval is
// first moved out by z^2 / (2n), where n is the number of tasks.
//
// The reason: an interval misses the true difference on one side more frequently
// than on the other when few tasks carry the difference. The Wilson interval for
// a share has its centre moved by this amount for the same reason.
// docs/adr/0012-the-verdict-rule.md has the numbers.
func (d Difference) Inside(margin float64) bool {
	if d.Tasks == 0 {
		return false
	}
	out := z975 * z975 / (2 * float64(d.Tasks))
	return d.Low-out > -margin && d.High+out < margin
}
