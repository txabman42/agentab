#!/usr/bin/env python3
"""One run for each version: how large is the difference between two runs of the SAME version?

Usage: python3 -I one_run_trap.py FOLDER OUTPUT_OF_CHECK
"""
import glob
import gzip
import json
import os
import random
import re
import statistics
import sys

rng = random.Random(5)
rows = []
for p in sorted(glob.glob(os.path.join(sys.argv[1], "*.json.gz"))):
    try:
        doc = json.loads(gzip.decompress(open(p, "rb").read()).decode("utf-8"))
    except Exception:
        continue
    runs = {}
    for s in doc["simulation_index"]:
        if s.get("reward") is not None:
            runs.setdefault(s["task_id"], []).append(float(s["reward"]))
    tasks = [t for t in runs if len(runs[t]) >= 2]
    diffs = []
    for _ in range(4000):
        d = 0.0
        for t in tasks:
            a, b = rng.sample(runs[t], 2)
            d += b - a
        diffs.append(abs(100 * d / len(tasks)))
    diffs.sort()
    rows.append((os.path.basename(p).split("_")[0], len(tasks), statistics.fmean(1.0 if x >= 3 else 0.0 for x in diffs),
                 statistics.fmean(1.0 if x >= 5 else 0.0 for x in diffs), diffs[int(0.95 * len(diffs))]))
print("Same version, two single runs on the same tasks: size of the difference in pass rate")
print("  %-26s %6s %12s %12s %16s" % ("version", "tasks", ">= 3 points", ">= 5 points", "95% are below"))
for r in rows:
    print("  %-26s %6d %11.0f%% %11.0f%% %12.1f pts" % (r[0][:26], r[1], 100 * r[2], 100 * r[3], r[4]))
print("  %-26s %6s %11.0f%% %11.0f%% %12.1f pts" % ("mean of all versions", "", 100 * statistics.fmean(r[2] for r in rows),
                                                 100 * statistics.fmean(r[3] for r in rows), statistics.fmean(r[4] for r in rows)))
txt = open(sys.argv[2]).read()
tail = txt[txt.index("False alarm check"):]
cells = [float(x) for x in re.findall(r"(\d+\.\d)%", tail)]
print("\nFalse alarm check in the main output: %d cells, mean %.1f%%, lowest %.1f%%, highest %.1f%%" %
      (len(cells), statistics.fmean(cells), min(cells), max(cells)))
