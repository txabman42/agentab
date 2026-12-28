#!/usr/bin/env python3
"""Convert one tau2-bench result index to the plain format of agentab.

The index has, for each task and each trial, the reward (0 or 1), or no reward for
a run that was lost. This script writes one plain file for each trial number, so
each file is one execution of the eval: run0.jsonl, run1.jsonl, and so on.
A run with no reward becomes a line with "lost": true. A task that has no entry
for a trial number also gets such a line, so each file has all tasks.

The words of the data source are submission (version) and trial (run).

A third argument is a filter: a file with one task identifier on each line. Only
these tasks are written. compare_check.py uses it, so that agentab and the
reference script use the same tasks.

Usage: python3 -I to_plain.py INDEX.json.gz OUT_FOLDER [TASKS_FILE]
"""
import gzip
import json
import os
import sys


def convert(index_path, out_folder, only=None):
    """Write the plain files and return their paths in the order of the trial numbers.

    only: a set of task identifiers. If it is given, only these tasks are written."""
    raw = open(index_path, "rb").read()
    if raw[:2] == b"\x1f\x8b":
        raw = gzip.decompress(raw)
    doc = json.loads(raw.decode("utf-8"))
    version = os.path.basename(index_path).replace(".json.gz", "").replace(".json", "")
    rewards = {}
    for s in doc["simulation_index"]:
        key = (s["task_id"], s["trial"])
        if key in rewards:
            sys.exit("%s: task %s has trial %s two times" % (index_path, key[0], key[1]))
        rewards[key] = s.get("reward")
    tasks = sorted({task for task, _ in rewards if only is None or task in only})
    trials = sorted({trial for _, trial in rewards})
    os.makedirs(out_folder, exist_ok=True)
    paths = []
    for trial in trials:
        path = os.path.join(out_folder, "run%d.jsonl" % trial)
        with open(path, "w", encoding="utf-8") as f:
            for task in tasks:
                line = {"version": version, "task": task}
                reward = rewards.get((task, trial))
                if reward is None:
                    line["lost"] = True
                else:
                    line["score"] = reward
                f.write(json.dumps(line) + "\n")
        paths.append(path)
    return paths


if __name__ == "__main__":
    if len(sys.argv) not in (3, 4):
        sys.exit(__doc__)
    keep = None
    if len(sys.argv) == 4:
        with open(sys.argv[3], encoding="utf-8") as f:
            keep = {line.strip() for line in f if line.strip()}
    for p in convert(sys.argv[1], sys.argv[2], keep):
        print(p)
