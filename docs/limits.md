# The limits of agentab

Read this page before you use a verdict. The [README](../README.md) has the short list, [`guide.md`](guide.md) says how to use each command, and [`evidence.md`](evidence.md) has the evidence for the numbers of this page.

> **Status: an early release.** The method is tested on simulated data and on the public results of three benchmarks. agentab is more careful than its planned rate of false alarms, and one known shape of data is above that rate. The text output and the JSON fields can change before version 1.0.

## What a verdict covers

- **The verdict is for the kind of work that the tasks are a sample of.** If your tasks are not like the real use of the agent, the verdict does not extend to the real use.
- **It takes the scores as true.** If a judge model gave the scores, its errors are not in the interval.
- **It cannot see a change of the environment** unless you give a control.
- **The control has no test on real data.** No public data set has a control. For the control the evidence is the simulation.
- **It does not compare cost or duration.** It compares the score only.
- **The evidence from real results is for scores of pass and fail.** agentab was developed with one public data set and checked on two more. No public data set was found that has scores between 0 and 1, repeated runs, and a license. For such scores the evidence is the simulation.

## The cost of a careful method

- **agentab is more careful than the planned 5% of false alarms, and that has a cost.** When there is no difference on average, it says `better` or `worse` in 1.3% to 3.9% of the comparisons on public results (the limit of the tests is 6.0%). So it finds a true difference less frequently than a simple interval. In the simulation with a true difference of 10 points, it says `better` or `worse` in 73.1% of the comparisons with 100 tasks, in 33.0% with 50 tasks, and in 2.5% with 20 tasks.
- **Small changes need many tasks.** In public results, for the pairs of versions with the verdict `not known`, the smallest change that the data can show is 9.8 to 16.5 points in a data set with 97 tasks and 4 runs for each task (40 of 65 pairs), and 2.3 to 4.5 points in a data set with 500 tasks and 10 runs for each task (8 of 66 pairs). Most of the pairs have lost runs, so a pair can use fewer tasks or fewer runs than its data set has. The numbers depend on the pair of versions. A smaller change gives `not known` in most comparisons. [What real results show](evidence.md#what-real-results-show) has the numbers.
- **"The smallest change" and the number of tasks are careful.** agentab calculates them for the case where few tasks carry all the change. For a change that is spread over the tasks, the numbers are larger than necessary. agentab gives no number of runs: more runs make only the noise smaller ([ADR 0022](adr/0022-the-number-of-runs-goes-out-of-compare.md)).
- **A lost run is counted in the worst case.** A run is lost when it has no score because of a fault outside the agent. The output shows the difference with each lost run counted against the candidate, and for the candidate. If the verdict is not the same in these two cases, the verdict is `not known`. With many lost runs, that is the usual verdict.

## Where the rate of false alarms is higher

- **One known shape of data is above the planned rate.** The scores are between 0 and 1 with almost no noise, a third to a half of the tasks go from 1 to 0, and all other tasks get better by the amount that keeps the mean the same. An exact calculation for each number of tasks from 10 to 110 gives a rate of `better` or `worse` above 6.0% for 32 of these 101 numbers of tasks. The highest rate is 7.08%. The 14 shapes of this type in the simulation give 5.73% to 7.61%, and the limit of the tests for this shape is 8.0%. The same occurs with scores of pass and fail when each task has very many runs. A review found this shape, and the method did not change for it ([ADR 0019](adr/0019-the-cost-of-the-method-and-the-known-shape.md)).
- **Many comparisons add false alarms.** If you compare many candidates and keep the best one, or you look many times and stop when the result is good, the rate of false alarms is higher than the planned rate. agentab has no protection against this. Run the winner again against the baseline, with new runs.

## The program

- **An exit code alone can be wrong after a fault of the program.** A fault that the Go runtime cannot catch (for example, no memory left) ends the program with exit code 2 and no report, and 2 is also the code of `not known`. A program that must be sure reads the verdict of the report also ([ADR 0023](adr/0023-an-error-of-the-program.md)). The script in [`examples/ci/`](../examples/ci/) does this.
- **There is no binary for Windows,** and agentab is not tested on Windows.

The noise report has its own limits: see [the noise of one version](guide.md#see-the-noise-of-one-version). [`evidence.md`](evidence.md#the-evidence) says what is not proved.
