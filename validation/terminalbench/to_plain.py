#!/usr/bin/env python3
"""Convert the job results of the Terminal-Bench 2.0 submissions to the plain format of agentab.

FOLDER has one folder for each version (a submission) and, in it, one JSON file for each
job (fetch.sh). A job result has, for each reward value, the names of the trials with
that reward, and for each type of exception, the names of the trials with that
exception. The name of a trial is the name of the task, two underscores, and a random
suffix. The words of the data source are submission (version) and trial (run).

The rules, which were written before this script read a result:

  a trial with a reward      a run with that reward as the score. The test script of
                             the task gives the reward.
  a trial with no reward     a lost run. Such a trial is in a list of exceptions and
                             in no list of rewards. The leaderboard counts it as 0.
                             agentab does not: no test gave a result for it.
  a trial with an exception  a run with its score. Most of these are trials where the
  and a reward               agent reached its time limit and the tests then ran.

The trials have no number. The trials of a task are put in the order of the job and
the trial name, and that position is the number of the run. A task with fewer trials
than the task with the most trials gets a lost run for each trial that it does not have.
A trial with two different rewards is an error, and the script stops.

This script writes one plain file for each run to OUT/plain/VERSION/, and OUT/groups.txt
with all versions on one line: the same agent on the same tasks.
It prints counts of the structure. It prints no pass rate.

Usage: python3 -I to_plain.py FOLDER OUT
"""
import json
import os
import sys


def main(folder, out):
    versions = sorted(d for d in os.listdir(folder) if os.path.isdir(os.path.join(folder, d)))
    all_tasks = set()
    tasks_of = {}
    totals = {"trials with a reward": 0, "lost: trials with no reward": 0, "lost: no trial for a run number": 0}
    for version in versions:
        rewards = {}  # (job, trial) -> reward
        known = set()  # each (job, trial) that a list names
        listed = 0
        for name in sorted(os.listdir(os.path.join(folder, version))):
            if not name.endswith(".json"):
                continue
            with open(os.path.join(folder, version, name), encoding="utf-8") as f:
                job = json.load(f)
            listed += job.get("n_total_trials") or 0
            for result in ((job.get("stats") or {}).get("evals") or {}).values():
                for bins in (result.get("reward_stats") or {}).values():
                    for value, trials in bins.items():
                        for trial in trials:
                            key = (name, trial)
                            if rewards.get(key, float(value)) != float(value):
                                sys.exit("%s: the trial %s has two rewards" % (version, trial))
                            rewards[key] = float(value)
                            known.add(key)
                for trials in (result.get("exception_stats") or {}).values():
                    known.update((name, trial) for trial in trials)
        if not known:
            sys.exit("%s: no trial" % version)
        by_task = {}
        for key in sorted(known):
            by_task.setdefault(key[1].rsplit("__", 1)[0], []).append(rewards.get(key))
        runs = max(len(trials) for trials in by_task.values())
        tasks_of[version] = set(by_task)
        all_tasks |= set(by_task)
        os.makedirs(os.path.join(out, "plain", version), exist_ok=True)
        for run in range(runs):
            with open(os.path.join(out, "plain", version, "run%d.jsonl" % run), "w", encoding="utf-8") as f:
                for task in sorted(by_task):
                    trials = by_task[task]
                    line = {"version": version, "task": task}
                    if run < len(trials) and trials[run] is not None:
                        line["score"] = int(trials[run]) if trials[run] in (0.0, 1.0) else trials[run]
                        totals["trials with a reward"] += 1
                    else:
                        line["lost"] = True
                        totals["lost: trials with no reward" if run < len(trials) else "lost: no trial for a run number"] += 1
                    f.write(json.dumps(line) + "\n")
        note = "" if listed == len(known) else " (the jobs say %d trials)" % listed
        print("%-34s %d tasks, %d runs, %d trials in the lists%s" % (version, len(by_task), runs, len(known), note))
    with open(os.path.join(out, "groups.txt"), "w", encoding="utf-8") as f:
        f.write(" ".join(versions) + "\n")
    print("Versions: %d. Tasks of the data set: %d." % (len(versions), len(all_tasks)))
    absent = {v: len(all_tasks - t) for v, t in tasks_of.items() if all_tasks - t}
    if absent:
        for v, n in sorted(absent.items()):
            print("  %s has no entry for %d tasks" % (v, n))
    else:
        print("  Each version has an entry for each task.")
    for key, value in totals.items():
        print("  %-32s %6d" % (key, value))
    return 0


if __name__ == "__main__":
    if len(sys.argv) != 3:
        sys.exit(__doc__)
    sys.exit(main(sys.argv[1], sys.argv[2]))
