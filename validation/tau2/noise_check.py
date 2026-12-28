#!/usr/bin/env python3
"""Compare the noise report of agentab with the reference numbers on the public results.

For each result index in FOLDER, this script:
  1. converts the index to plain files, one for each trial number (to_plain.py),
  2. runs `agentab noise --format json` on these files,
  3. compares the numbers with the recorded outputs of check.py (columns pass, mixed, AA-diff)
     and of one_run_trap.py (columns ">= 3 points" and "95% are below"),
  4. calculates "one run against one run" again, exactly, with fractions. This is a second
     implementation of that part. The numbers of one_run_trap.py come from 4,000 random draws,
     so they have an error of about 0.8 points.
  5. for a version where agentab and one_run_trap.py differ by more than the limit, runs the
     method of one_run_trap.py again with 100,000 draws, to show which number is correct.

Limits: the pass rate agrees to 0.1 points, the other numbers to 1 point. The limit is
applied to the recorded number as it is. The recorded numbers are rounded (most of them to a
whole percentage), and no part of the limit is added for that.

The exit code is 1 if a number is outside its limit. noise_check.sh compares the output of
this script with the recorded output, and does not use the exit code.

Usage: python3 -I noise_check.py FOLDER AGENTAB_BINARY PLAIN_OUT_FOLDER
"""
import glob
import json
import os
import random
import re
import subprocess
import sys
from fractions import Fraction

HERE = os.path.dirname(os.path.abspath(__file__))
sys.dont_write_bytecode = True  # no cache folder next to the scripts
sys.path.insert(0, HERE)
import to_plain  # noqa: E402


def reference():
    """The recorded numbers, by the first part of the name of the version."""
    ref = {}
    row = re.compile(r"^\s+(\S+)_sierra_\S+\s+(\d+)\s+(\d+)\s+([\d.]+)%\s+[\d.]+\s+[\d.]+\s+(\d+)%\s+(\d+)%")
    with open(os.path.join(HERE, "check_output.txt"), encoding="utf-8") as f:
        for line in f:
            m = row.match(line)
            if m:
                ref[m.group(1)] = {"tasks": int(m.group(2)), "lost": int(m.group(3)), "pass": float(m.group(4)),
                                   "mixed": float(m.group(5)), "aa": float(m.group(6))}
    row = re.compile(r"^\s+(\S+)\s+(\d+)\s+(\d+)%\s+\d+%\s+([\d.]+) pts")
    with open(os.path.join(HERE, "one_run_trap_output.txt"), encoding="utf-8") as f:
        for line in f:
            m = row.match(line)
            if m and m.group(1) in ref:
                ref[m.group(1)].update({"share3": float(m.group(3)), "size95": float(m.group(4))})
    return ref


def scored_runs(paths):
    """The scores of each task that has two runs or more with a score."""
    scores = {}
    for path in paths:
        with open(path, encoding="utf-8") as f:
            for line in f:
                row = json.loads(line)
                if not row.get("lost"):
                    scores.setdefault(row["task"], []).append(row["score"])
    return {task: s for task, s in scores.items() if len(s) >= 2}


def more_draws(paths, draws=100000):
    """The method of one_run_trap.py with more draws: the share with 3 points or more, and the value at 95%."""
    runs = scored_runs(paths)
    rng = random.Random(5)
    diffs = []
    for _ in range(draws):
        d = 0.0
        for task in runs:
            a, b = rng.sample(runs[task], 2)
            d += b - a
        diffs.append(abs(100 * d / len(runs)))
    diffs.sort()
    return 100 * sum(1 for x in diffs if x >= 3) / draws, diffs[int(0.95 * draws)]


def exact_pair(paths):
    """One run against one run, exactly: the share with 3 points or more, the 95% size, and the share at or below it."""
    used = list(scored_runs(paths).values())
    n = len(used)
    dist = {0: Fraction(1)}  # the distribution of the sum of (one run minus one more run)
    for s in used:
        pairs = [(a, b) for i, a in enumerate(s) for j, b in enumerate(s) if i != j]
        step = {}
        for a, b in pairs:
            step[int(a - b)] = step.get(int(a - b), 0) + Fraction(1, len(pairs))
        new = {}
        for total, p in dist.items():
            for d, q in step.items():
                new[total + d] = new.get(total + d, 0) + p * q
        dist = new
    share3 = sum(p for total, p in dist.items() if 100 * abs(total) >= 3 * n)
    cum = Fraction(0)
    size = None
    for j in range(n + 1):
        cum += dist.get(j, 0) + (dist.get(-j, 0) if j else 0)
        if cum >= Fraction(95, 100):
            size = Fraction(j, n)
            break
    return 100 * float(share3), 100 * float(size), 100 * float(cum)


def main(folder, binary, out):
    ref = reference()
    print("Noise report of agentab against the reference numbers (ref). All numbers in percent or points.")
    print("  %-24s %5s %5s | %6s %6s | %5s %5s | %5s %5s | %5s %7s %7s | %5s %7s %7s | %s" % (
        "version", "tasks", "lost", "pass", "ref", "mixed", "ref", "differ", "ref",
        ">=3", "exact", "ref", "95%", "exact", "ref", "result"))
    bad = 0
    count = 0
    same_as_exact = 0
    inside = {"numbers of check.py": 0, "one_run_trap.py": 0}
    details = []
    for index in sorted(glob.glob(os.path.join(folder, "*.json.gz"))):
        name = os.path.basename(index).replace(".json.gz", "")
        short = name.split("_")[0]
        paths = to_plain.convert(index, os.path.join(out, name))
        done = subprocess.run([binary, "noise", "--format", "json"] + paths, capture_output=True, text=True, check=False)
        if done.returncode != 0:
            print("  %-24s agentab gave exit code %d: %s" % (short, done.returncode, done.stderr.strip()))
            bad += 1
            continue
        got = json.loads(done.stdout)
        r = ref[short]
        tasks = got["tasks"]["used"]
        one = got["one_run_against_one_run"]
        values = {
            "pass": 100 * got["mean_score"],
            "mixed": 100 * got["two_runs_of_a_task"]["tasks_with_different_scores"] / tasks,
            "aa": 100 * got["two_runs_of_a_task"]["mean_difference"],
            "share3": 100 * one["share_3_points_or_more"],
            "size95": 100 * one["size_95"],
        }
        exact3, exact95, at_size = exact_pair(paths)
        limits = {"pass": 0.1, "mixed": 1, "aa": 1, "share3": 1, "size95": 1}
        wrong = [k for k in limits if abs(values[k] - r[k]) > limits[k] + 1e-9]
        if tasks != r["tasks"]:
            wrong.append("tasks")
        if got["runs"]["lost"] != r["lost"]:
            wrong.append("lost")
        if abs(values["share3"] - exact3) > 1e-3 or abs(values["size95"] - exact95) > 1e-3:
            wrong.append("exact")
        else:
            same_as_exact += 1
        if not set(wrong) & {"pass", "mixed", "aa", "tasks", "lost"}:
            inside["numbers of check.py"] += 1
        if not set(wrong) & {"share3", "size95"}:
            inside["one_run_trap.py"] += 1
        else:
            more3, more95 = more_draws(paths)
            details.append("  %-24s agentab: >= 3 points in %.1f%%, 95%% size %.1f (the exact share at or below this size is %.2f%%)\n"
                           "  %-24s one_run_trap.py, 4,000 draws: %.0f%% and %.1f. The same method, 100,000 draws: %.1f%% and %.1f" % (
                               short, values["share3"], values["size95"], at_size, "", r["share3"], r["size95"], more3, more95))
        print("  %-24s %5d %5d | %6.2f %6.1f | %5.1f %5.0f | %5.1f %5.0f | %5.1f %7.3f %7.0f | %5.1f %7.3f %7.1f | %s" % (
            short, tasks, got["runs"]["lost"], values["pass"], r["pass"], values["mixed"], r["mixed"],
            values["aa"], r["aa"], values["share3"], exact3, r["share3"], values["size95"], exact95, r["size95"],
            "ok" if not wrong else "DIFFERENT: " + ", ".join(wrong)))
        bad += 1 if wrong else 0
        count += 1
    print("Versions: %d. Versions with a number outside the limits: %d." % (count, bad))
    print("  Tasks, lost runs, pass rate, mixed, differ, against check.py: %d of %d inside the limits." % (inside["numbers of check.py"], count))
    print("  One run against one run, against the exact calculation with fractions: %d of %d the same to 0.001 points." % (same_as_exact, count))
    print("  One run against one run, against one_run_trap.py (4,000 random draws): %d of %d inside the limit of 1 point." % (inside["one_run_trap.py"], count))
    if details:
        print("Versions outside the limit against one_run_trap.py:")
        print("\n".join(details))
    return 1 if bad else 0


if __name__ == "__main__":
    if len(sys.argv) != 4:
        sys.exit(__doc__)
    sys.exit(main(sys.argv[1], sys.argv[2], sys.argv[3]))
