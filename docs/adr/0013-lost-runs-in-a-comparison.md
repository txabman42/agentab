# ADR 0013: Lost runs in a comparison

Status: accepted (2026-12-29)

## Context

A lost run is not a score, and no option counts it as a failure ([ADR 0002](0002-a-lost-run-is-not-a-score.md)). The difference uses only the runs with a score. This is correct only if runs are lost by chance. If a version loses runs more frequently on tasks that it would fail, its mean score is too high.

The owner accepted on 2026-12-28: the output shows what the lost runs could change (the difference with each lost run counted against the candidate, and for the candidate), the verdict is `not known` when the verdict is not the same in these two cases, and the output asks for the planned number of runs when the numbers of runs are not regular. Open question 10 asks for the limit of the warning about lost runs.

## Decision

1. **The difference, the interval, and the mean scores use the runs with a score.** A task is used when each of the two versions has a run with a score for it.
2. **Two more comparisons, when a shared task has a lost run:**
   - *Against the candidate:* each lost run of the candidate is a score of 0, and each lost run of the version that it is compared with is a score of 1.
   - *For the candidate:* each lost run of the candidate is a score of 1, and each lost run of the other version is a score of 0.

   Each of the two has its difference, its interval, and its verdict by the rules of [ADR 0012](0012-the-verdict-rule.md). The output shows the two.
3. **These two comparisons use all tasks that the two versions share**, also a task with no score in one version. A version cannot remove a task from the comparison by losing all its runs.
4. **If the verdict from the scores is `better`, `worse`, or `not different`, and one of the two cases has a different verdict, the verdict is `not known`**, with the cause "lost runs". The next step in the output is: run the lost runs again, or find why they were lost.
5. **A warning when the shares of lost runs of the two versions differ by 5 points or more** (open question 10). The share is the number of lost runs divided by the number of all runs in the files of the version.
6. **A warning when the tasks of a version do not have the same number of runs** (runs with a score plus lost runs). agentab cannot see a run that is not in a file, unless the file says that the run was planned. The warning asks the user to make sure that no run is missing.

The limit of 5 points in item 5 is not from a test. It is the size of difference that many teams call important. Rule 4 does the work that a warning cannot do, so the exact limit of the warning changes no verdict.

## Consequences

- **Rule 4 is strict.** A score of 0 or 1 for each lost run is the worst case, not a probable case. In the 240 cells of the grid with lost runs (10% in the two versions, or 20% in the candidate only, and no true difference), the final verdict is `better` or `worse` in 0.01% of the comparisons on average, and in 0.11% in the highest cell (`make prove`). With that many lost runs, agentab almost never gives a verdict.
- With few lost runs, a verdict stays when the difference is clear. The check on the public results says how frequently this occurs there ([`validation/README.md`](../../validation/README.md)).
- Claim C1 for the cells with lost runs is counted on the verdict with no margin from the runs with a score, before rule 4 (ADR 0010, ADR 0018). It holds there: the highest cell has 4.79%.
- A user who knows that the runs are lost by chance can read the difference and the interval in the output. There is no option to turn rule 4 off. Such an option is a possible later change, and it needs a decision record.
- A lost run on a task that only one version has is counted in the totals and is not in the two cases.
