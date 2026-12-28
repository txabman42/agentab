#!/usr/bin/env python3
"""Is the task the unit? A check with real results.

Two methods are compared on data where the mean difference is 0 by construction:

  task as the unit      one difference for each task (the mean of its runs)
  run pair as the unit  one difference for each pair of runs, as if each pair were a new task

Two types of comparison:

  a version against itself   The runs of one version are divided into two parts at random.
  a real pair, exchanged     Two different versions. On each task, the two versions are exchanged
                             with probability 1/2. The versions differ on single tasks, but the
                             mean difference is 0.

A correct method reports a difference in about 5% of the comparisons of each type.

Usage: python3 -I unit_check.py FOLDER A,B [A,B ...]
"""
import gzip
import json
import math
import os
import random
import statistics
import sys

Z = 1.959964
RUNS = 4
COMPARISONS = 5000


def load(folder, name):
    raw = open(os.path.join(folder, name + ".json.gz"), "rb").read()
    doc = json.loads(gzip.decompress(raw).decode("utf-8"))
    runs = {}
    for s in doc["simulation_index"]:
        if s.get("reward") is not None:
            runs.setdefault(s["task_id"], []).append(float(s["reward"]))
    return runs


def found(diffs):
    """True if the two-sided 5% test on the mean of the differences reports a difference."""
    sd = statistics.stdev(diffs)
    return sd > 0 and abs(statistics.fmean(diffs)) > Z * sd / math.sqrt(len(diffs))


def rates(make, rng):
    by_task = by_pair = 0
    for _ in range(COMPARISONS):
        pairs = make(rng)  # for each task: a list of (score of one side, score of the other side)
        by_task += found([statistics.fmean(y - x for x, y in p) for p in pairs])
        by_pair += found([y - x for p in pairs for x, y in p])
    return 100 * by_task / COMPARISONS, 100 * by_pair / COMPARISONS


def main(folder, wanted):
    rng = random.Random(7)
    print("Share of comparisons where the method reports a difference (the mean difference is 0 by construction)")
    print("  %-52s %6s %14s %14s" % ("comparison", "tasks", "task as unit", "run pair as unit"))
    for a, b in wanted:
        ra, rb = load(folder, a), load(folder, b)
        tasks = sorted(t for t in ra if t in rb and len(ra[t]) >= RUNS and len(rb[t]) >= RUNS)

        def itself(r, t=tasks, x=ra):
            out = []
            for task in t:
                s = r.sample(x[task], RUNS)
                out.append(list(zip(s[:RUNS // 2], s[RUNS // 2:])))
            return out

        def exchanged(r, t=tasks, x=ra, y=rb):
            out = []
            for task in t:
                p = list(zip(r.sample(x[task], RUNS), r.sample(y[task], RUNS)))
                out.append([(v, u) for u, v in p] if r.random() < 0.5 else p)
            return out

        na, nb = a.split("_")[0], b.split("_")[0]
        print("  %-52s %6d %13.1f%% %13.1f%%" % ((na + " against itself")[:52], len(tasks), *rates(itself, rng)))
        print("  %-52s %6d %13.1f%% %13.1f%%" % ((na + " and " + nb + ", exchanged")[:52], len(tasks), *rates(exchanged, rng)))


if __name__ == "__main__":
    if len(sys.argv) < 3:
        sys.exit(__doc__)
    main(sys.argv[1], [tuple(x.split(",")) for x in sys.argv[2:]])
