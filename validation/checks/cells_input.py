#!/usr/bin/env python3
"""Write the real pairs of one data set as the input of the test TestRealData.

The test is in internal/compare/real_test.go. It draws tasks from each real pair and
checks claims C1, C2, and C5 of docs/testing.md on these draws. This script writes one
JSON file with, for each pair of versions that ran in the same conditions and for each
task that has a score in the two versions, the scores of the baseline and the scores of
the candidate. Lost runs are not written.

GROUPS is a text file. Each line has the names of versions that ran in the same
conditions, with spaces between them.

Usage: python3 -I cells_input.py NAME PLAIN_FOLDER GROUPS_FILE OUT_FILE
"""
import itertools
import json
import os
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.dont_write_bytecode = True  # no cache folder next to the scripts
sys.path.insert(0, HERE)
import second  # noqa: E402


def main(name, plain, groups_file, out):
    with open(groups_file, encoding="utf-8") as f:
        groups = [g.split() for g in f if g.strip() and not g.startswith("#")]
    data = {v: second.read(os.path.join(plain, v)) for g in groups for v in g}
    pairs = []
    for a, b in (p for g in groups for p in itertools.combinations(sorted(g), 2)):
        tasks = [[data[a][t][0], data[b][t][0]] for t in sorted(set(data[a]) & set(data[b])) if data[a][t][0] and data[b][t][0]]
        pairs.append({"baseline": a, "candidate": b, "tasks": tasks})
    with open(out, "w", encoding="utf-8") as f:
        json.dump({"name": name, "pairs": pairs}, f)
    return 0


if __name__ == "__main__":
    if len(sys.argv) != 5:
        sys.exit(__doc__)
    sys.exit(main(*sys.argv[1:]))
