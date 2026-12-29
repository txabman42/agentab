"""Check the numbers in the golden files of the noise command (want.json).

This script does not use the method of the Go code. For scores of 0 and 1 it
makes a list of each way to take one run and one more run of each task, and it
counts. It uses exact fractions. It needs Python 3 and no other package.

Usage, from this folder:  python3 -I -B check.py
It prints one line for each case and stops with exit code 1 if a number differs.
"""
import itertools
import json
import math
import sys
from fractions import Fraction

# The cases of TestNoiseReport in cmd/agentab/noise_test.go.
CASES = {
    "normal": ["run1.jsonl", "run2.jsonl", "run3.jsonl", "run4.jsonl"],
    "lost-runs": ["runs.jsonl"],
    "one-run-tasks": ["runs.jsonl"],
    "no-variation": ["run1.jsonl", "run2.jsonl"],
    "little-variation": ["run1.jsonl", "run2.jsonl"],
    "scores-between-0-and-1": ["runs.jsonl"],
    "different-tasks": ["run1.jsonl", "run2.jsonl"],
    "same-content": ["run1.jsonl", "copy.jsonl", "run2.jsonl"],
    "agent-and-version": ["run1.jsonl", "run2.jsonl"],
}


def pairs(scores):
    """All ordered pairs of two different runs of one task."""
    return [(a, b) for i, a in enumerate(scores) for j, b in enumerate(scores) if i != j]


def variance(scores):
    mean = sum(scores) / len(scores)
    return sum((x - mean) ** 2 for x in scores) / (len(scores) - 1)


def numbers(folder, names):
    scores, files_with = {}, {}
    for name in names:
        seen = set()
        with open(folder + "/" + name, encoding="utf-8") as f:
            for line in f:
                if not line.strip():
                    continue
                row = json.loads(line)
                seen.add(row["task"])
                if not row.get("lost"):
                    scores.setdefault(row["task"], []).append(Fraction(str(row["score"])))
        for task in seen:
            files_with[task] = files_with.get(task, 0) + 1
    used = [s for task, s in sorted(scores.items()) if len(s) >= 2 and files_with[task] == len(names)]
    n = len(used)
    mixed = [s for s in used if len(set(s)) > 1]
    out = {
        "tasks": n,
        "mean_score": sum(sum(s) / len(s) for s in used) / n,
        "mean_difference": sum(sum(abs(a - b) for a, b in pairs(s)) / len(pairs(s)) for s in used) / n,
        "mixed": len(mixed),
        "share3": None, "size95": None, "smallest": None, "smallest2": None,
    }
    if len(mixed) < 3:
        return out
    # The smallest change that a comparison finds in 80% of the cases (docs/adr/0021).
    noise = float(sum(2 * variance(s) / len(s) for s in used))
    for name, total in (("smallest", noise), ("smallest2", noise / 2)):
        out[name] = (1.959964 * math.sqrt(total + 1.959964 ** 2) + 0.841621 * math.sqrt(total)) / n
    if all(x in (0, 1) for s in used for x in s):
        dist = {}
        for combo in itertools.product(*[pairs(s) for s in mixed]):
            prob = Fraction(1)
            for s in mixed:
                prob /= len(pairs(s))
            size = abs(sum(a - b for a, b in combo))
            dist[size] = dist.get(size, 0) + prob
        out["share3"] = sum(p for size, p in dist.items() if 100 * size >= 3 * n)
        total = Fraction(0)
        for size in sorted(dist):
            total += dist[size]
            if total >= Fraction(95, 100):
                out["size95"] = size / n
                break
    else:
        sd = math.sqrt(sum(2 * variance(s) for s in used)) / n
        out["share3"] = math.erfc(0.03 / sd / math.sqrt(2))
        out["size95"] = 1.959964 * sd
    return out


def main():
    bad = 0
    for folder, names in CASES.items():
        got = numbers(folder, names)
        with open(folder + "/want.json", encoding="utf-8") as f:
            want = json.load(f)
        one = want["one_run_against_one_run"] or {}
        smallest = want["smallest_change"] or {}
        pairs_to_check = [
            ("tasks", want["tasks"]["used"]),
            ("mean_score", want["mean_score"]),
            ("mean_difference", want["two_runs_of_a_task"]["mean_difference"]),
            ("mixed", want["two_runs_of_a_task"]["tasks_with_different_scores"]),
            ("share3", one.get("share_3_points_or_more")),
            ("size95", one.get("size_95")),
            ("smallest", smallest.get("runs_in_files")),
            ("smallest2", smallest.get("two_times_the_runs")),
        ]
        wrong = [
            "%s: this script %s, golden file %s" % (name, got[name], value)
            for name, value in pairs_to_check
            if (got[name] is None) != (value is None)
            or (value is not None and abs(float(got[name]) - value) > 1e-6)
        ]
        print("%-24s %s" % (folder, "; ".join(wrong) if wrong else "ok"))
        bad += len(wrong)
    sys.exit(1 if bad else 0)


main()
