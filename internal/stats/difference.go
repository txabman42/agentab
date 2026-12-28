package stats

import (
	"math"
	"slices"
)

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

	// The sums that the interval uses: the sum of the task differences, the sum of
	// their squares, and the sum over the tasks of the share of pairs of one run of
	// each version with a different score.
	sum, squares, differ float64
}

// NewDifference calculates the numbers of a comparison from the scores of each task.
// It returns the zero value when pairs is empty.
//
// The interval is the Bonett-Price interval for repeated runs (see bonettPrice),
// made wider at each end to the range that the data cannot exclude if the
// difference came from tasks that change fully (see fullChangeRange).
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
	for _, p := range pairs {
		base, cand := Mean(p.Baseline), Mean(p.Candidate)
		d := cand - base
		sumBase += base
		sumCand += cand
		if d != 0 {
			out.Different++
		}
		out.sum += d
		out.squares += d * d
		out.differ += crossDifference(p.Baseline, p.Candidate)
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
	if manyBase > 0 && manyCand > 0 {
		out.NoiseKnown = true
		out.NoiseVariance = noiseBase/float64(manyBase) + noiseCand/float64(manyCand)
	}
	out.Low, out.High = bonettPrice(out.sum, out.squares, out.differ, out.Tasks)
	low, high := fullChangeRange(out.Mean, out.Tasks)
	out.Low, out.High = min(out.Low, low), max(out.High, high)
	return out
}

// crossDifference returns the mean difference without the sign between one score
// of a and one score of b, over all pairs. With scores of 0 and 1, this is the
// share of the pairs with a different result.
func crossDifference(a, b []float64) float64 {
	// With scores of 0 and 1 the result has a short form: a pair differs when one
	// score is 1 and the other is 0.
	onesA, binaryA := countOnes(a)
	onesB, binaryB := countOnes(b)
	if binaryA && binaryB {
		pa, pb := onesA/float64(len(a)), onesB/float64(len(b))
		return pa*(1-pb) + pb*(1-pa)
	}
	// The general form. A loop over all pairs needs a time that grows with the product
	// of the two lengths. In the order of size of the scores of b, the scores of a that
	// are below a score y of b are a start of the sorted a. For such a score x the
	// difference is y - x, and for the others it is x - y.
	sa, sb := slices.Clone(a), slices.Clone(b)
	slices.Sort(sa)
	slices.Sort(sb)
	total := 0.0
	for _, x := range sa {
		total += x
	}
	sum := 0.0
	below, belowSum := 0, 0.0 // the scores of a that are not above y
	for _, y := range sb {
		for below < len(sa) && sa[below] <= y {
			belowSum += sa[below]
			below++
		}
		sum += y*float64(below) - belowSum + (total - belowSum) - y*float64(len(sa)-below)
	}
	return sum / (float64(len(a)) * float64(len(b)))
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

// bonettPrice returns the Bonett-Price interval for the mean of the task
// differences, in the form for repeated runs of the Python package evalstats
// (function bonett_price_paired_ci_multirun_shrunk of evalstats 0.3.4, MIT license,
// copyright 2026 Ian Arawjo). This is a new implementation from the formula:
//
//	size^2  = (squares + 2) / (differ + 2)
//	centre  = sum / (n + 2)
//	variance = (squares + 2 x size^2) / (n + 2) - centre^2
//	interval = centre -+ z x root(variance / (n + 2)), limited to the range from -1 to 1
//
// The formula adds two tasks that are not real to the data: one with a difference
// of +size and one with -size. So the variance is not near 0 when few tasks have a
// difference, and the interval never has zero width. sum is the sum of the task
// differences, squares the sum of their squares, and differ the sum over the tasks
// of the share of pairs of one run of each version with a different score.
func bonettPrice(sum, squares, differ float64, tasks int) (low, high float64) {
	n := float64(tasks) + 2
	size2 := (squares + 2) / (differ + 2)
	centre := sum / n
	variance := max((squares+2*size2)/n-centre*centre, 0)
	half := z975 * math.Sqrt(variance/n)
	return max(centre-half, -1), min(centre+half, 1)
}

// fullChangeRange returns the range of values t for the true difference that the
// data cannot exclude if the whole difference came from tasks that change fully
// (a task difference of -1 or +1). A share |t| of such tasks gives a variance of
// |t| x (1 - |t|), so the range is all t with
//
//	(t - mean)^2 <= z^2 x |t| x (1 - |t|) / n
//
// On the side of the mean, this is the Wilson interval for a share of |mean| of n
// tasks. For a mean of 0, the range is plus and minus z^2 / (n + z^2): the known
// limit for "0 of n". When the mean is very near 0, the range also has values on
// the other side of 0.
func fullChangeRange(mean float64, tasks int) (low, high float64) {
	c := z975 * z975 / float64(tasks)
	m := math.Abs(mean)
	// The side of the mean: (1 + c) t^2 - (2m + c) t + m^2 <= 0.
	a := 1 + c
	b := 2*m + c
	root := math.Sqrt(max(b*b-4*a*m*m, 0))
	low, high = (b-root)/(2*a), (b+root)/(2*a)
	// The other side, with t = -s: (1 + c) s^2 + (2m - c) s + m^2 <= 0.
	// It has values only when the mean is small against c.
	if b := c - 2*m; b > 0 && b*b >= 4*a*m*m {
		low = -(b + math.Sqrt(b*b-4*a*m*m)) / (2 * a)
	}
	if mean < 0 {
		return -high, -low
	}
	return low, high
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

// SmallestChange returns the smallest true difference that a comparison with these
// tasks and runs finds in 80% of the cases with a 95% interval: 2.80 multiplied by
// the standard error of the difference. This is the definition of the noise report
// (ADR 0006), with the variation that the comparison measured.
func (d Difference) SmallestChange() float64 {
	return (z975 + z80) * d.StandardError()
}

// TasksFor returns the number of tasks with which a comparison finds a true
// difference of the size change in 80% of the cases, with the same runs for each
// task and the same variation between the tasks. change must be above 0.
func (d Difference) TasksFor(change float64) int {
	k := z975 + z80
	tasks := math.Ceil(k * k * d.SD * d.SD / (change * change))
	// A number from a file decides the size of SD. The limit keeps the conversion safe.
	return int(min(max(tasks, 1), 1e15))
}

// RunsFor returns by how much the number of runs for each task must be multiplied,
// with the same tasks, so that a comparison finds a true difference of the size
// change in 80% of the cases. More runs make only the noise between runs smaller.
// ok is false when the noise is not known, or when the variation between the tasks
// alone is too large: more runs cannot make the data sufficient then.
func (d Difference) RunsFor(change float64) (factor float64, ok bool) {
	if !d.NoiseKnown || d.NoiseVariance <= 0 {
		return 0, false
	}
	k := z975 + z80
	// The largest variance of a task difference with which the change is found.
	target := float64(d.Tasks) * change * change / (k * k)
	between := max(d.SD*d.SD-d.NoiseVariance, 0)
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
