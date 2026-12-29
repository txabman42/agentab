"""Say what the lost runs of the Terminal-Bench 2.0 results are, and when the jobs ran.

Usage: python3 -I lost_runs.py DATA_FOLDER

DATA_FOLDER has one folder for each version, with the result files of its jobs
(fetch.sh). The converter (to_plain.py) makes a lost run of each trial with no reward.
This script counts these trials by the type of their exception. It also counts the
trials that have an exception and a reward, which the converter uses with their score.
It prints the start and the end of the jobs of each version.

This script was added after the first run of the checks. It changes no rule of the
converter and no other output. It needs Python 3 and no other package.
"""
import collections
import json
import os
import sys


def main(root):
    no_reward = collections.Counter()
    with_reward = collections.Counter()
    for version in sorted(os.listdir(root)):
        folder = os.path.join(root, version)
        if not os.path.isdir(folder):
            continue
        times = []
        for name in sorted(os.listdir(folder)):
            with open(os.path.join(folder, name), encoding="utf-8") as f:
                job = json.load(f)
            times += [str(job[key])[:16] for key in ("started_at", "finished_at") if job.get(key)]
            for result in ((job.get("stats") or {}).get("evals") or {}).values():
                rewarded = set()
                for bins in (result.get("reward_stats") or {}).values():
                    for trials in bins.values():
                        rewarded.update(trials)
                for kind, trials in (result.get("exception_stats") or {}).items():
                    for trial in trials:
                        (with_reward if trial in rewarded else no_reward)[kind] += 1
        print("%-34s the jobs ran from %s to %s" % (version, min(times, default="?"), max(times, default="?")))
    for text, counts in (("no reward (lost runs)", no_reward), ("a reward (runs with a score)", with_reward)):
        print("Trials with an exception and %s: %d" % (text, sum(counts.values())))
        for kind, count in sorted(counts.items(), key=lambda item: (-item[1], item[0])):
            print("  %-28s %5d" % (kind, count))


if __name__ == "__main__":
    if len(sys.argv) != 2:
        sys.exit(__doc__)
    main(sys.argv[1])
