"""Check the numbers in the golden files of the compare command (want.json).

This script does not use the code of agentab. It reads the plain input files of
each case and calculates the comparison again from the formulas of
docs/adr/0011-the-interval-method.md and docs/adr/0012-the-verdict-rule.md.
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
    "not-known": (FOUR, 5),
    "not-known-no-margin": (FOUR, None),
    "more-tasks": (FOUR, 5),
    "few-tasks": (TWO, None),
    "no-difference": (TWO, 5),
    "control": ((["old1.jsonl", "old2.jsonl"], ["cand1.jsonl", "cand2.jsonl"], ["new1.jsonl", "new2.jsonl"]), None),
    "lost-runs": (FOUR, None),
    "lost-runs-same-verdict": (FOUR, None),
    "scores": (TWO, None),
    "not-shared": (TWO, None),
    "same-version": (TWO, None),
    "two-agents": (TWO, None),
    "many-runs": (TWO, None),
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


def wilson_range(m, n):
    """All t with (t - m)^2 <= Z^2 |t| (1 - |t|) / n, found by a search and not by the formula of the code."""
    def inside(t):
        return (t - m) ** 2 <= Z * Z * abs(t) * (1 - abs(t)) / n + 1e-15

    def edge(step):
        # Go from m in steps while the point is inside, then make the step smaller.
        t = m
        while abs(step) > 1e-13:
            while -1 <= t + step <= 1 and inside(t + step):
                t += step
            step /= 2
        return t

    return edge(-0.01), edge(0.01)


def difference(pairs):
    """pairs: for each task, the scores of the first version and the scores of the candidate."""
    n = len(pairs)
    d = [mean(b) - mean(a) for a, b in pairs]
    u = [mean([abs(x - y) for x in a for y in b]) for a, b in pairs]
    total, squares, differ = sum(d), sum(x * x for x in d), sum(u)
    size2 = (squares + 2) / (differ + 2)
    centre = total / (n + 2)
    var = max((squares + 2 * size2) / (n + 2) - centre ** 2, 0)
    half = Z * math.sqrt(var / (n + 2))
    low, high = max(centre - half, -1), min(centre + half, 1)
    wide = wilson_range(total / n, n)
    out = {"tasks": n, "different": sum(1 for x in d if x != 0), "mean": total / n, "low": min(low, wide[0]), "high": max(high, wide[1]),
           "first": mean([mean(a) for a, _ in pairs]), "second": mean([mean(b) for _, b in pairs])}
    out["sd"] = math.sqrt(variance(d)) if n > 1 else 0.0
    many_a = [variance(a) / len(a) for a, _ in pairs if len(a) > 1]
    many_b = [variance(b) / len(b) for _, b in pairs if len(b) > 1]
    out["noise"] = mean(many_a) + mean(many_b) if many_a and many_b else None
    return out


def verdict(d, margin):
    if d["tasks"] < MIN_TASKS:
        return "not known", "few_tasks"
    if d["different"] == 0:
        return "not known", "no_task_differs"
    out = Z * Z / (2 * d["tasks"])
    if margin and d["low"] - out > -margin and d["high"] + out < margin:
        return "not different", None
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
        k = Z + POWER
        smallest = k * d["sd"] / math.sqrt(d["tasks"]) if d["sd"] > 0 else None
        check(case, "next.smallest_change", n["smallest_change"], smallest)
        tasks = runs = None
        if cause == "few_tasks":
            tasks = MIN_TASKS
        elif margin and d["sd"] > 0:
            tasks = math.ceil(k * k * d["sd"] ** 2 / margin ** 2)
            if d["noise"]:
                target = d["tasks"] * margin ** 2 / (k * k)
                between = max(d["sd"] ** 2 - d["noise"], 0)
                if between < target and d["noise"] / (target - between) > 1:
                    runs = d["noise"] / (target - between)
        check(case, "next.tasks", n["tasks"], tasks)
        check(case, "next.runs_factor", n["runs_factor"], runs)
    print("%-24s %-13s %+.6f (%+.6f to %+.6f) on %d tasks: the same" % (case, v, d["mean"], d["low"], d["high"], d["tasks"]))

sys.exit(1 if failed else 0)
