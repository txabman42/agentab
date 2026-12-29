"""The second implementation of the comparison and of the noise report, for real data.

This module does not use the code of agentab. It reads plain files (one JSON object
for each run, see docs/design.md) and calculates the numbers again from the formulas
of the decision records:

  docs/adr/0011-the-interval-method.md      the interval and the exact test
  docs/adr/0012-the-verdict-rule.md         the verdict
  docs/adr/0013-lost-runs-in-a-comparison.md the rule for lost runs
  docs/adr/0006-the-numbers-of-the-noise-report.md  the noise report

The other scripts of this folder import it. It needs Python 3 and no other package.
The ways of calculation are not those of the Go code: fractions, and all counts of
the exact test in one large whole number. The scores must be fractions with small
numbers below the line (0 and 1 are). For other scores the exact test can be too
large, and the verdict is then not calculated here.
"""
import glob
import json
import math
import os
from fractions import Fraction

Z = 1.959964  # 97.5% of the normal distribution is below this point
POWER = 0.841621  # 80% of the normal distribution is below this point
MIN_TASKS = 10
# The exact test keeps the counts of all possible sums in one whole number. This
# is the largest size of that number in bits. Above it the test is not calculated here.
MAX_BITS = 4_000_000_000


def files(folder):
    """The plain files of one version, in the order of the runs: run0.jsonl, run1.jsonl, and so on."""
    return sorted(glob.glob(os.path.join(folder, "*.jsonl")), key=lambda p: (len(p), p))


def slots(folder):
    """One version: for each task, one entry for each line of the task in the order of the
    files. An entry is the score, or None for a lost run."""
    tasks = {}
    for path in files(folder):
        with open(path, encoding="utf-8") as f:
            for line in f:
                if not line.strip():
                    continue
                row = json.loads(line)
                tasks.setdefault(row["task"], []).append(None if row.get("lost") else row["score"])
    return tasks


def read(folder):
    """One version: for each task, the scores of its runs and the number of its lost runs."""
    return {task: ([x for x in s if x is not None], sum(1 for x in s if x is None)) for task, s in slots(folder).items()}


def mean(xs):
    return sum(xs) / len(xs)


def variance(xs):
    m = mean(xs)
    return sum((x - m) ** 2 for x in xs) / (len(xs) - 1)


def exact_mean(xs):
    return sum(Fraction(x) for x in xs) / len(xs)


def exchange(pairs):
    """The exact test that exchanges the two versions on each task: the share of all
    cases of signs in which the sum of the task differences is as far from 0 as it
    is, or farther. The value is exact, as a fraction.

    Each difference is a whole number of one common step. A case is a set of tasks
    that keep their sign. If the sizes of these tasks have the sum w, the sum with
    signs is 2w minus the sum of all sizes. One large whole number holds, for each
    w, the number of cases: each task multiplies it by (1 + x^size).

    Returns None when that number needs more than MAX_BITS bits."""
    d = [exact_mean(b) - exact_mean(a) for a, b in pairs]
    d = [x for x in d if x != 0]
    step = 1
    for x in d:
        step = step * x.denominator // math.gcd(step, x.denominator)
    sizes = [abs(int(x * step)) for x in d]
    far = abs(int(sum(d) * step))
    total = sum(sizes)
    if far == 0:
        return Fraction(1)
    width = len(sizes) // 8 + 1  # bytes for one count: a count is not above 2^(number of tasks)
    if 8 * width * (total + 1) > MAX_BITS:
        return None
    counts = 1
    for size in sizes:
        counts += counts << (8 * width * size)
    raw = counts.to_bytes(width * (total + 1), "little")

    def cases(first, last):
        return sum(int.from_bytes(raw[w * width:(w + 1) * width], "little") for w in range(first, last + 1))

    # 2w - total <= -far, or 2w - total >= far.
    return Fraction(cases(0, (total - far) // 2) + cases((total + far + 1) // 2, total), 2 ** len(sizes))


def difference(pairs):
    """pairs: for each task, the scores of the first version and the scores of the candidate."""
    n = len(pairs)
    d = [mean(b) - mean(a) for a, b in pairs]
    total, squares = sum(d), sum(x * x for x in d)
    weight = Z * Z
    centre = total / (n + weight)
    var = max((squares + weight) / (n + weight) - centre ** 2, 0)
    half = Z * math.sqrt(var / (n + weight))
    low, high = max(centre - half, -1), min(centre + half, 1)
    out = {"tasks": n, "different": sum(1 for x in d if abs(x) > 1e-9), "mean": total / n, "low": low, "high": high,
           "first": mean([mean(a) for a, _ in pairs]), "second": mean([mean(b) for _, b in pairs]),
           "sd": math.sqrt(variance(d)) if n > 1 else 0.0, "d": d}
    out["se"] = out["sd"] / math.sqrt(n)
    # confirmed: True, False, or None when this module cannot calculate the exact test.
    out["confirmed"] = True
    if low > 0 or high < 0:
        # A known limit for a sum of values with a random sign (Hoeffding). When it is
        # 0.05 or less, the exact value is also 0.05 or less.
        if 2 * math.exp(-total * total / (2 * squares)) > 0.05:
            p = exchange(pairs)
            out["confirmed"] = None if p is None else p <= Fraction(5, 100)
    return out


def verdict(d, margin=None):
    """The verdict and its cause (docs/adr/0012). The cause is None for a verdict that is not "not known".
    The verdict is None when the exact test was necessary and this module cannot calculate it."""
    if d["tasks"] < MIN_TASKS:
        return "not known", "few_tasks"
    if d["different"] == 0:
        return "not known", "no_task_differs"
    out = Z * Z / (2 * d["tasks"])
    if margin and d["low"] - out > -margin and d["high"] + out < margin:
        return "not different", None
    if d["low"] > 0 or d["high"] < 0:
        if d["confirmed"] is None:
            return None, None
        if not d["confirmed"]:
            return "not known", "not_confirmed"
        return ("better" if d["low"] > 0 else "worse"), None
    return "not known", "interval_holds_0"


def compare(first, candidate, margin=None):
    """The comparison of two versions as read() gives them.

    Returns the numbers from the runs with a score, the verdict and the cause after
    the rule for lost runs, the verdict before that rule, and the two cases of the
    lost runs (None with no lost run in the shared tasks)."""
    shared = sorted(set(first) & set(candidate))
    used = [t for t in shared if first[t][0] and candidate[t][0]]
    d = difference([(first[t][0], candidate[t][0]) for t in used])
    d["only_first"] = len(first) - len(shared)
    d["only_candidate"] = len(candidate) - len(shared)
    d["no_score"] = len(shared) - len(used)
    v, cause = verdict(d, margin)
    before = v
    lost = None
    if any(first[t][1] or candidate[t][1] for t in shared):
        lost = {}
        for name, fill_first, fill_candidate in (("against_the_candidate", 1, 0), ("for_the_candidate", 0, 1)):
            filled = [(first[t][0] + [fill_first] * first[t][1], candidate[t][0] + [fill_candidate] * candidate[t][1]) for t in shared]
            b = difference(filled)
            lost[name] = (b, verdict(b, margin)[0])
        if v not in ("not known", None) and any(bv != v for _, bv in lost.values()):
            v, cause = "not known", "lost_runs"
    return d, v, cause, before, lost


def pair_difference(scores):
    """The mean difference between two runs of one task, without the sign, over all pairs of runs."""
    k = len(scores)
    total = Fraction(0)
    for i in range(k):
        for j in range(i + 1, k):
            total += abs(Fraction(scores[i]) - Fraction(scores[j]))
    return total / (k * (k - 1) // 2)


def normal_tail(x, sd):
    """The probability that a normal value with mean 0 is x or more from 0."""
    if sd == 0:
        return 0.0
    return math.erfc(x / (sd * math.sqrt(2)))


def noise(version):
    """The noise numbers of one version as read() gives it (docs/adr/0006). All in the unit of the score.

    The tasks that are used have two runs or more with a score. The caller gives only tasks that are in all files."""
    used = [s for s, _ in version.values() if len(s) >= 2]
    n = len(used)
    out = {"tasks": n, "mean_score": mean([mean(s) for s in used]),
           "pass_fail": all(x in (0, 1) for s in used for x in s)}
    differ = [pair_difference(s) for s in used]
    out["mean_difference"] = float(sum(differ) / n)
    out["mixed"] = sum(1 for x in differ if x > 0)
    out["enough"] = out["mixed"] >= 3
    if not out["enough"]:
        return out
    mean_var = sum(2 * variance(s) / len(s) for s in used)
    out["smallest_change"] = (Z * math.sqrt(mean_var + Z * Z) + POWER * math.sqrt(mean_var)) / n
    if out["pass_fail"]:
        # One run against one more run of each task, exactly. With scores of 0 and 1,
        # the difference of a task is -1 or +1 with the same probability, and it is
        # not 0 with the probability pair_difference. The table has whole numbers:
        # the task with the probability a/b gives the weights 2(b - a), a, and a, and
        # the sum of all weights of the table is the product of the numbers 2b.
        dist = {0: 1}
        for p in differ:
            if p == 0:
                continue
            a, b = p.numerator, p.denominator
            new = {}
            for total, weight in dist.items():
                for step, q in ((0, 2 * (b - a)), (1, a), (-1, a)):
                    new[total + step] = new.get(total + step, 0) + weight * q
            dist = new
        whole = sum(dist.values())
        out["share3"] = float(Fraction(sum(weight for total, weight in dist.items() if 100 * abs(total) >= 3 * n), whole))
        within = 0
        for j in range(n + 1):
            within += dist.get(j, 0) + (dist.get(-j, 0) if j else 0)
            if 100 * within >= 95 * whole:
                out["size95"] = j / n
                break
    else:
        sd = math.sqrt(sum(2 * variance(s) for s in used)) / n
        out["share3"] = normal_tail(0.03, sd)
        out["size95"] = Z * sd
    return out
