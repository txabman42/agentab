package stats

import "math"

// The limits of the exact calculation of ExchangeTest.
const (
	// exchangeListTasks is the largest number of tasks with a difference for which
	// the test makes the list of all 2^n cases.
	exchangeListTasks = 20
	// exchangeSteps is the largest number of steps of the sum over all counts.
	exchangeSteps = 2e7
	// exchangeGridSteps is the largest number of steps that the largest difference
	// gets when the differences are rounded to a grid.
	exchangeGridSteps = 1000
	// exchangeGridMove is the largest part of the sum of the data by which the
	// rounding to a grid can move a sum.
	exchangeGridMove = 0.02
)

// ExchangeTest returns the probability value of the exact test that exchanges the
// two versions on each task, with two sides.
//
// The question of the test: if the two versions were exchanged on each task with
// probability 1/2, how frequently would the sum of the task differences be as far
// from 0 as it is, or farther? When the differences of the tasks are symmetric
// around 0 (the two versions are the same on each task, or they differ on single
// tasks with no direction), the test says "0.05 or less" in not more than 5% of the
// cases, for each number of tasks. An interval from a normal approximation does not
// have this property when few values of the sum are possible, for example when
// each task changes fully.
//
// When the scores are not all 0 or 1 and more than 20 tasks have a difference, the
// differences are rounded to a grid. The value is then not below the exact value,
// and it can be above it (up to about 1.4 times for tasks that change almost fully).
//
// ok is false when the value is not calculated: more than 20 tasks have a
// difference, the sum over all counts needs too many steps, and the grid would be
// too coarse. With no task that has a difference,
// the value is 1.
func ExchangeTest(pairs []Pair) (p float64, ok bool) {
	if steps, sum, binary := wholeDifferences(pairs); binary {
		if p, ok = exchangeCounts(steps, float64(max(sum, -sum))); ok {
			return p, true
		}
		// The count needs too many steps, for example when one task has very many
		// runs. The calculations for scores of any size apply.
	}
	var ds []float64
	for _, pair := range pairs {
		if d := Mean(pair.Candidate) - Mean(pair.Baseline); d != 0 {
			ds = append(ds, d)
		}
	}
	if len(ds) > exchangeListTasks {
		return exchangeGrid(ds)
	}
	return exchangeList(ds), true
}

// exchangeGrid is the test for many differences of any size. Each difference is
// rounded to a whole number of steps of a grid. The largest difference has 1,000
// steps, or fewer when 1,000 need too many steps of the sum.
//
// The rounding moves a sum by not more than half a step for each task. So each
// case that is as far from 0 as the data in exact numbers is not nearer than "far"
// below, and the value is not below the exact value. When this move is more than
// 2% of the sum of the data, the grid is too coarse and the value is not calculated.
func exchangeGrid(ds []float64) (p float64, ok bool) {
	largest, sum, sizes := 0.0, 0.0, 0.0
	for _, d := range ds {
		largest = max(largest, math.Abs(d))
		sum += d
		sizes += math.Abs(d)
	}
	n := float64(len(ds))
	// The sum of the rounded differences is not above grid x sizes / largest + n / 2
	// steps, and exchangeCounts needs n times that number of steps.
	grid := min(exchangeGridSteps, math.Floor((exchangeSteps/n-n/2)*largest/sizes))
	if grid < 1 {
		return 0, false
	}
	step := largest / grid
	move := n / 2
	if move > exchangeGridMove*math.Abs(sum)/step {
		return 0, false
	}
	steps := make([]int64, len(ds))
	for i, d := range ds {
		steps[i] = int64(math.Round(math.Abs(d) / step))
	}
	return exchangeCounts(steps, math.Abs(sum)/step-move)
}

// wholeDifferences gives the differences of the tasks as whole numbers of one
// common step, without the sign and without the tasks that have no difference, and
// the sum of the differences with the sign, in the same step. This is possible
// when all scores are 0 or 1: the difference of a task is then a fraction with the
// product of the two numbers of runs below the line. binary is false when a score
// is not 0 or 1, or when the common step is too small for whole numbers.
func wholeDifferences(pairs []Pair) (steps []int64, sum int64, binary bool) {
	type fraction struct{ num, den int64 }
	fractions := make([]fraction, 0, len(pairs))
	common := int64(1) // the smallest number that all values below the line divide
	for _, pair := range pairs {
		onesA, binaryA := countOnes(pair.Baseline)
		onesB, binaryB := countOnes(pair.Candidate)
		if !binaryA || !binaryB {
			return nil, 0, false
		}
		ka, kb := int64(len(pair.Baseline)), int64(len(pair.Candidate))
		num, den := int64(onesB)*ka-int64(onesA)*kb, ka*kb
		if num == 0 {
			continue
		}
		g := gcd(max(num, -num), den)
		num, den = num/g, den/g
		// The check comes before the multiplication: with very many runs for one
		// task, the product is too large for a whole number of 64 bits.
		part := common / gcd(common, den)
		if part > exchangeSteps/den {
			return nil, 0, false
		}
		common = part * den
		fractions = append(fractions, fraction{num, den})
	}
	for _, f := range fractions {
		step := f.num * (common / f.den)
		sum += step
		steps = append(steps, max(step, -step))
	}
	return steps, sum, true
}

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// exchangeCounts is the test for differences that are whole numbers of one step:
// the probability that the sum with exchanged signs is as far from 0 as far, or
// farther. The sum with exchanged signs is 2 x W minus the total, where W is the
// sum of the tasks that keep their sign. The loop makes the distribution of W, one
// task at a time: each task is in W with probability 1/2.
func exchangeCounts(steps []int64, far float64) (p float64, ok bool) {
	var total int64
	for _, s := range steps {
		total += s
	}
	if float64(total)*float64(len(steps)) > exchangeSteps {
		return 0, false
	}
	prob := make([]float64, total+1)
	prob[0] = 1
	var reach int64 // the largest value of W that is possible up to now
	for _, s := range steps {
		for w := reach + s; w >= 0; w-- {
			v := prob[w] / 2
			if w >= s {
				v += prob[w-s] / 2
			}
			prob[w] = v
		}
		reach += s
	}
	// A sum that is equal to far in exact numbers can be smaller in the computer
	// by a rounding error. The tolerance counts such a sum as equal.
	far *= 1 - 1e-9
	for w, q := range prob {
		if t := float64(2*int64(w) - total); t >= far || -t >= far {
			p += q
		}
	}
	return min(p, 1), true
}

// exchangeList is the test for few differences of any size: it makes all 2^n sums.
// Each next case changes the sign of one difference (a Gray code), so that the sum
// needs one addition for each case.
func exchangeList(ds []float64) float64 {
	sum := 0.0
	for _, d := range ds {
		sum += d
	}
	// A sum that is equal to the sum of the data in exact numbers can be smaller in
	// the computer by a rounding error. The tolerance counts such a sum as equal.
	far := math.Abs(sum) * (1 - 1e-9)
	signs := make([]float64, len(ds))
	for i := range signs {
		signs[i] = 1
	}
	cases := uint64(1) << len(ds)
	count := 0
	current := sum
	for i := uint64(0); i < cases; i++ {
		if math.Abs(current) >= far {
			count++
		}
		// The position of the lowest bit of i+1 that is 1 is the difference that
		// changes its sign for the next case.
		next := i + 1
		k := 0
		for next&1 == 0 && k < len(ds)-1 {
			next >>= 1
			k++
		}
		if len(ds) > 0 {
			signs[k] = -signs[k]
			current += 2 * signs[k] * ds[k]
		}
	}
	return float64(count) / float64(cases)
}
