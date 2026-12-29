#!/usr/bin/env python3
"""Convert the report files of the SWE-bench Verified results to the plain format of agentab.

FOLDER has one folder for each version and, in it, one report for each run:
run_0.json to run_9.json (fetch.sh). A report is the output of the SWE-bench harness:
lists of task identifiers by outcome.

The rules, which were written before this script read a result:

  resolved_ids      score 1. The tests of the task pass.
  unresolved_ids    score 0. The tests ran, and they do not pass.
  empty_patch_ids   score 0. The agent gave no patch, so no test ran. The harness
                    counts this as not resolved, and so does this script. It is a
                    result of the agent. It is not a fault outside the agent.
  error_ids         a lost run. The harness had an error.
  each other task   a lost run. The task is in incomplete_ids, or in no list of this
                    run and in a list of one more run of the version.

A task that is in two of these lists of one report is an error, and the script stops.
A task that no run of a version names is not written for that version.

This script writes one plain file for each run to OUT/plain/VERSION/, and OUT/groups.txt
with all versions on one line: they ran on the same tasks with the same harness.
It prints counts of the structure. It prints no pass rate.

Usage: python3 -I to_plain.py FOLDER OUT
"""
import json
import os
import re
import sys

LISTS = ("resolved_ids", "unresolved_ids", "empty_patch_ids", "error_ids")
OTHER = ("submitted_ids", "completed_ids", "incomplete_ids")


def main(folder, out):
    versions = sorted(d for d in os.listdir(folder) if os.path.isdir(os.path.join(folder, d)))
    counts = dict.fromkeys(("score from the tests", "empty patch, score 0", "lost: error of the harness", "lost: in no outcome list"), 0)
    all_tasks = set()
    tasks_of = {}
    for version in versions:
        runs = {}
        for name in os.listdir(os.path.join(folder, version)):
            m = re.fullmatch(r"run_(\d+)\.json", name)
            if not m:
                continue
            with open(os.path.join(folder, version, name), encoding="utf-8") as f:
                runs[int(m.group(1))] = json.load(f)
        if not runs:
            sys.exit("%s: no report" % version)
        tasks = set()
        for report in runs.values():
            for key in LISTS + OTHER:
                tasks.update(report.get(key) or [])
        tasks_of[version] = tasks
        all_tasks |= tasks
        os.makedirs(os.path.join(out, "plain", version), exist_ok=True)
        for run, report in sorted(runs.items()):
            sets = {key: set(report.get(key) or []) for key in LISTS}
            with open(os.path.join(out, "plain", version, "run%d.jsonl" % run), "w", encoding="utf-8") as f:
                for task in sorted(tasks):
                    where = [key for key in LISTS if task in sets[key]]
                    if len(where) > 1:
                        sys.exit("%s, run %d: the task %s is in %s" % (version, run, task, " and ".join(where)))
                    line = {"version": version, "task": task}
                    if where and where[0] != "error_ids":
                        line["score"] = 1 if where[0] == "resolved_ids" else 0
                        counts["empty patch, score 0" if where[0] == "empty_patch_ids" else "score from the tests"] += 1
                    else:
                        line["lost"] = True
                        counts["lost: error of the harness" if where else "lost: in no outcome list"] += 1
                    f.write(json.dumps(line) + "\n")
        print("%-50s %d tasks, %d runs" % (version, len(tasks), len(runs)))
    with open(os.path.join(out, "groups.txt"), "w", encoding="utf-8") as f:
        f.write(" ".join(versions) + "\n")
    print("Versions: %d. Tasks of the data set: %d." % (len(versions), len(all_tasks)))
    absent = {v: len(all_tasks - t) for v, t in tasks_of.items() if all_tasks - t}
    if absent:
        for v, n in sorted(absent.items()):
            print("  %s has no entry for %d tasks" % (v, n))
    else:
        print("  Each version has an entry for each task.")
    for key, value in counts.items():
        print("  %-28s %6d" % (key, value))
    return 0


if __name__ == "__main__":
    if len(sys.argv) != 3:
        sys.exit(__doc__)
    sys.exit(main(sys.argv[1], sys.argv[2]))
