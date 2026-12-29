"""Check the numbers in the golden files of the compare command (want.json).

This script does not use the code of agentab. It reads the plain input files of
each case and calculates the comparison again from the formulas of
docs/adr/0011-the-interval-method.md, docs/adr/0012-the-verdict-rule.md, and
docs/adr/0015-what-is-missing.md.
It needs Python 3 and no other package.

Usage, from this folder:  python3 -I -B check.py
It prints one line for each case and stops with exit code 1 if a number differs.
"""
import json
import math
import os
import sys

Z = 1.959964  # 97.5% of the normal distribution is below this point
POWER = 0.841621  # 80% of the normal distribution is below this point
MIN_TASKS = 10

TWO = (["base.jsonl"], ["cand.jsonl"], None)
FOUR = (["base1.jsonl", "base2.jsonl"], ["cand1.jsonl", "cand2.jsonl"], None)
# The cases of TestCompareReport in cmd/agentab/compare_test.go that have plain files only:
# the files of the baseline, of the candidate, and of the control, and the margin in points.
CASES = {
    "better": (FOUR, None),
    "worse": (TWO, None),
    "not-different": (TWO, 5),
    "not-known": (FOUR, 20),
    "not-known-no-margin": (FOUR, None),
    "more-tasks": (FOUR, 5),
    "more-runs": (FOUR, 10),
    "one-run-task": (FOUR, 10),
    "few-tasks": (TWO, None),
    "not-confirmed": (TWO, None),
    "no-difference": (TWO, 5),
    "control": ((["old1.jsonl", "old2.jsonl"], ["cand1.jsonl", "cand2.jsonl"], ["new1.jsonl", "new2.jsonl"]), None),
    "control-is-baseline": ((["old.jsonl"], ["cand.jsonl"], ["old.jsonl"]), None),
    "lost-runs": (FOUR, None),
    "lost-runs-same-verdict": (FOUR, None),
    "scores": (TWO, None),
    "not-shared": (TWO, None),
    "same-version": (TWO, None),
    "two-agents": (TWO, None),
    "many-runs": (TWO, None),
    "same-difference": (TWO, 5),
}


def read(folder, names):
    """The runs of one version: for each task, the list of scores and the number of lost runs."""
    tasks = {}
    for name in names:
        with open(os.path.join(folder, name), encoding="utf-8") as f:
            for line in f:
                run = json.loads(line)
                scores, lost = tasks.setdefault(run["task"], ([], [0]))
                if run.get("lost"):
                    lost[0] += 1
                else:
                    scores.append(run["score"])
    return {task: (scores, lost[0]) for task, (scores, lost) in tasks.items()}


def mean(xs):
    return sum(xs) / len(xs)


def variance(xs):
    m = mean(xs)
    return sum((x - m) ** 2 for x in xs) / (len(xs) - 1)


def exchange(pairs):
    """The exact test that exchanges the two versions on each task: the share of all
    cases of signs in which the sum of the task differences is as far from 0 as it
    is, or farther. With fractions, and with all sums in a table: not the way of the code.
    The value is exact. For scores that are not 0 or 1 and more than 20 tasks with a
    difference, the code rounds to a grid, and its value can be a little above this one."""
    from fractions import Fraction

    def exact(xs):
        return sum(Fraction(x) for x in xs) / len(xs)

    d = [exact(b) - exact(a) for a, b in pairs]
    d = [x for x in d if x != 0]
    sums = {Fraction(0): Fraction(1)}
    for x in d:
        after = {}
        for total, share in sums.items():
            for t in (total + x, total - x):
                after[t] = after.get(t, 0) + share / 2
        sums = after
    far = abs(sum(d))
    return float(sum(share for total, share in sums.items() if abs(total) >= far))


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
           "first": mean([mean(a) for a, _ in pairs]), "second": mean([mean(b) for _, b in pairs])}
    out["not_confirmed"] = False
    if low > 0 or high < 0:
        p = exchange(pairs)
        out["not_confirmed"] = p is not None and p > 0.05
    out["sd"] = math.sqrt(variance(d)) if n > 1 else 0.0
    out["fourth"] = mean([(x - total / n) ** 4 for x in d])
    many_a = [variance(a) / len(a) for a, _ in pairs if len(a) > 1]
    many_b = [variance(b) / len(b) for _, b in pairs if len(b) > 1]
    out["noise"] = mean(many_a) + mean(many_b) if many_a and many_b else None
    # The noise is measured on each task when each task has two runs or more in each version.
    out["noise_each"] = len(many_a) == len(pairs) and len(many_b) == len(pairs)
    return out


def added(d, change):
    """The variance that the part of a change that is not in the data can add between the tasks (docs/adr/0015)."""
    e = min(max(change - abs(d["mean"]), 0), 1)
    return e * (1 - e)


def upper(d):
    """The upper limit (97.5%) of the variance of the task differences: the variance multiplied by the
    degrees of freedom and divided by the 2.5% point of the chi-square distribution, with the formula of
    Wilson and Hilferty. The degrees of freedom are n - 1, or fewer when few tasks have a difference:
    2 n / (m4 / variance^2 - (n - 3) / (n - 1)), where m4 is the mean of the fourth powers of the
    differences minus their mean."""
    n = d["tasks"]
    free = n - 1
    if d["sd"] > 0:
        free = min(free, 2 * n / (d["fourth"] / d["sd"] ** 4 - (n - 3) / (n - 1)))
    k = 2 / (9 * free)
    return d["sd"] ** 2 / (1 - k - Z * math.sqrt(k)) ** 3


def shows(d, change, n, noise_factor=None):
    """If n tasks find a true difference of the size change in 80% of the cases.
    noise_factor: by how much the number of runs for each task is multiplied. The part between the
    tasks then comes from the upper limit of the variance."""
    var = d["sd"] ** 2 + added(d, change)
    if noise_factor is not None:
        var = max(upper(d) - d["noise"], 0) + added(d, change) + d["noise"] / noise_factor
    squares = n * var
    return change * n >= Z * math.sqrt(squares + Z * Z) + POWER * math.sqrt(squares)


def smallest_change(d):
    """A search in steps, not the way of the code."""
    if not shows(d, 1, d["tasks"]):
        return None
    change, step = 1.0, 0.1
    while step > 1e-13:
        while change - step > 0 and shows(d, change - step, d["tasks"]):
            change -= step
        step /= 10
    return change


def tasks_for(d, change):
    n, step = 1, 1 << 40
    while step >= 1:
        while not shows(d, change, n + step - 1):
            n += step
        step //= 2
    return n


def runs_for(d, change):
    """The smallest factor above 1 for the runs with which these tasks show the change. None if there is none."""
    if not d["noise"] or not d["noise_each"] or change * d["tasks"] <= Z * Z:
        return None
    if shows(d, change, d["tasks"], 1.0) or not shows(d, change, d["tasks"], 1e12):
        return None
    low, high = 1.0, 1e12
    for _ in range(200):
        mid = math.sqrt(low * high)
        if shows(d, change, d["tasks"], mid):
            high = mid
        else:
            low = mid
    return high


def verdict(d, margin):
    if d["tasks"] < MIN_TASKS:
        return "not known", "few_tasks"
    if d["different"] == 0:
        return "not known", "no_task_differs"
    out = Z * Z / (2 * d["tasks"])
    if margin and d["low"] - out > -margin and d["high"] + out < margin:
        return "not different", None
    if d["not_confirmed"]:
        return "not known", "not_confirmed"
    if d["low"] > 0:
        return "better", None
    if d["high"] < 0:
        return "worse", None
    return "not known", "interval_holds_0"


def compare(first, candidate, margin):
    shared = sorted(set(first) & set(candidate))
    pairs = [(first[t][0], candidate[t][0]) for t in shared if first[t][0] and candidate[t][0]]
    d = difference(pairs)
    v, cause = verdict(d, margin)
    lost = None
    if any(first[t][1] or candidate[t][1] for t in shared):
        lost = {}
        for name, fill_first, fill_candidate in (("against_the_candidate", 1, 0), ("for_the_candidate", 0, 1)):
            filled = [(first[t][0] + [fill_first] * first[t][1], candidate[t][0] + [fill_candidate] * candidate[t][1]) for t in shared]
            b = difference(filled)
            lost[name] = (b, verdict(b, margin)[0])
        if v != "not known" and any(bv != v for _, bv in lost.values()):
            v, cause = "not known", "lost_runs"
    return d, v, cause, lost


failed = False


def check(case, name, got, want, tolerance=2e-6):
    global failed
    if want is None or got is None:
        ok = got is None and want is None
    elif isinstance(want, str) or isinstance(want, bool):
        ok = got == want
    else:
        ok = abs(got - want) <= tolerance
    if not ok:
        failed = True
        print("%s: %s is %r in want.json, and this script gives %r" % (case, name, got, want))


for case, ((base_files, cand_files, control_files), points) in CASES.items():
    with open(os.path.join(case, "want.json"), encoding="utf-8") as f:
        got = json.load(f)
    margin = points / 100 if points else None
    baseline, candidate = read(case, base_files), read(case, cand_files)
    first = read(case, control_files) if control_files else baseline
    d, v, cause, lost = compare(first, candidate, margin)

    check(case, "verdict", got["verdict"], v)
    check(case, "cause", got["cause"], cause)
    check(case, "margin", got["margin"], margin)
    check(case, "difference", got["difference"], d["mean"])
    check(case, "interval.low", got["interval"]["low"], d["low"])
    check(case, "interval.high", got["interval"]["high"], d["high"])
    check(case, "standard_error", got["standard_error"], d["sd"] / math.sqrt(d["tasks"]))
    check(case, "tasks.used", got["tasks"]["used"], d["tasks"])
    check(case, "tasks.with_a_difference", got["tasks"]["with_a_difference"], d["different"])
    check(case, "candidate.mean_score", got["candidate"]["mean_score"], d["second"])
    if control_files:
        check(case, "control.mean_score", got["control"]["mean_score"], d["first"])
        shared = sorted(set(baseline) & set(first))
        drift = difference([(baseline[t][0], first[t][0]) for t in shared if baseline[t][0] and first[t][0]])
        check(case, "drift.difference", got["drift"]["difference"], drift["mean"])
        check(case, "drift.interval.low", got["drift"]["interval"]["low"], drift["low"])
        check(case, "drift.interval.high", got["drift"]["interval"]["high"], drift["high"])
        check(case, "baseline.mean_score", got["baseline"]["mean_score"], drift["first"])
    else:
        check(case, "baseline.mean_score", got["baseline"]["mean_score"], d["first"])
        check(case, "drift", got["drift"], None)
    if lost is None:
        check(case, "lost_runs_counted", got["lost_runs_counted"], None)
    else:
        for name, (b, bv) in lost.items():
            check(case, name + ".difference", got["lost_runs_counted"][name]["difference"], b["mean"])
            check(case, name + ".low", got["lost_runs_counted"][name]["interval"]["low"], b["low"])
            check(case, name + ".high", got["lost_runs_counted"][name]["interval"]["high"], b["high"])
            check(case, name + ".verdict", got["lost_runs_counted"][name]["verdict"], bv)
    if v != "not known":
        check(case, "next", got["next"], None)
    else:
        n = got["next"]
        smallest = smallest_change(d) if d["different"] > 0 and cause != "few_tasks" else None
        check(case, "next.smallest_change", n["smallest_change"], smallest)
        tasks = runs = None
        if cause == "few_tasks":
            tasks = MIN_TASKS
        elif margin and d["different"] > 0:
            tasks = tasks_for(d, margin)
            runs = runs_for(d, margin)
        check(case, "next.tasks", n["tasks"], tasks)
        check(case, "next.runs_factor", n["runs_factor"], runs, 2e-5)
    print("%-24s %-13s %+.6f (%+.6f to %+.6f) on %d tasks: the same" % (case, v, d["mean"], d["low"], d["high"], d["tasks"]))

sys.exit(1 if failed else 0)
