#!/usr/bin/env python3
"""Make the input of the checks in validation/checks/ from the public tau2-bench results.

For each result index in FOLDER, this script writes the plain files of the version to
OUT/plain/NAME/ (to_plain.py). It writes OUT/groups.txt: each line has the versions that
ran in the same conditions. The conditions are those of check.py: the commit of the
benchmark, the model of the user simulator, the retrieval configuration, and the number
of trials. Only versions of one line are compared as a real pair.

It also prints, for each version, the tasks of the data set that have no entry in its index.

Usage: python3 -I prepare.py FOLDER OUT
"""
import glob
import gzip
import json
import os
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.dont_write_bytecode = True  # no cache folder next to the scripts
sys.path.insert(0, HERE)
import to_plain  # noqa: E402


def main(folder, out):
    groups = {}
    tasks = {}
    for index in sorted(glob.glob(os.path.join(folder, "*.json.gz"))):
        name = os.path.basename(index)[:-len(".json.gz")]
        to_plain.convert(index, os.path.join(out, "plain", name))
        doc = json.loads(gzip.decompress(open(index, "rb").read()).decode("utf-8"))
        info = doc["info"]
        key = (info.get("git_commit", "")[:8], info["user_info"]["llm"], str(info.get("retrieval_config")), info.get("num_trials"))
        groups.setdefault(key, []).append(name)
        tasks[name] = {s["task_id"] for s in doc["simulation_index"]}
    with open(os.path.join(out, "groups.txt"), "w", encoding="utf-8") as f:
        for key in sorted(groups, key=lambda k: (-len(groups[k]), k)):
            f.write(" ".join(groups[key]) + "\n")
    all_tasks = set().union(*tasks.values())
    print("Versions: %d. Tasks of the data set: %d. Groups of versions that ran in the same conditions: %s." % (
        len(tasks), len(all_tasks), ", ".join(str(len(g)) for g in sorted(groups.values(), key=len, reverse=True))))
    absent = {name: len(all_tasks - t) for name, t in tasks.items() if all_tasks - t}
    if absent:
        for name, n in sorted(absent.items()):
            print("  %s has no entry for %d tasks" % (name, n))
    else:
        print("  Each version has an entry for each task.")
    return 0


if __name__ == "__main__":
    if len(sys.argv) != 3:
        sys.exit(__doc__)
    sys.exit(main(sys.argv[1], sys.argv[2]))
