== compare
$ agentab compare --baseline claude-opus-4-8_sierra_2026-08-04/run0.jsonl claude-opus-4-8_sierra_2026-08-04/run1.jsonl claude-opus-4-8_sierra_2026-08-04/run2.jsonl claude-opus-4-8_sierra_2026-08-04/run3.jsonl --candidate claude-opus-5_sierra_2026-08-04/run0.jsonl claude-opus-5_sierra_2026-08-04/run1.jsonl claude-opus-5_sierra_2026-08-04/run2.jsonl claude-opus-5_sierra_2026-08-04/run3.jsonl

  verdict      better
  difference   +9.0 points   (95% interval: +0.2 to +17.2)
  pass rate    39.7% -> 48.7%
  baseline     version claude-opus-4-8_sierra_2026-08-04
  candidate    version claude-opus-5_sierra_2026-08-04
  tasks        97 shared by the baseline and the candidate, 4 runs for each task
  noise        two runs of one version differ on 17% (baseline) and 19% (candidate) of
               the tasks
  quality      same tasks, repeated runs, no control. Strong: the noise is measured.
               agentab cannot see if the environment changed.
  note         The verdict and the interval are for the kind of work that the tasks are
               a sample of, not only for the tasks in the files.

exit code 0
== compare with a margin
$ agentab compare --baseline claude-opus-4-7_sierra_2026-05-05/run0.jsonl claude-opus-4-7_sierra_2026-05-05/run1.jsonl claude-opus-4-7_sierra_2026-05-05/run2.jsonl claude-opus-4-7_sierra_2026-05-05/run3.jsonl --candidate claude-opus-4-8_sierra_2026-08-04/run0.jsonl claude-opus-4-8_sierra_2026-08-04/run1.jsonl claude-opus-4-8_sierra_2026-08-04/run2.jsonl claude-opus-4-8_sierra_2026-08-04/run3.jsonl --margin 3

  verdict      not known
  cause        The interval holds 0 and it is not inside the margin. With these data,
               the candidate can be better, worse, or not different.
  difference   -0.5 points   (95% interval: -6.0 to +5.0)
  pass rate    40.2% -> 39.7%
  margin       3.0 points
  baseline     version claude-opus-4-7_sierra_2026-05-05
  candidate    version claude-opus-4-8_sierra_2026-08-04
  tasks        97 shared by the baseline and the candidate, 4 runs for each task
  noise        two runs of one version differ on 18% (baseline) and 17% (candidate) of
               the tasks
  quality      same tasks, repeated runs, no control. Strong: the noise is measured.
               agentab cannot see if the environment changed.
  missing      The smallest change that these data can show: 11.7 points.
               To show a change of 3.0 points (the margin): about 624 tasks with the
               runs of these files. More runs for each task make only the noise
               smaller. agentab gives no number of runs.
  note         The verdict and the interval are for the kind of work that the tasks are
               a sample of, not only for the tasks in the files.

exit code 2
== noise
$ agentab noise claude-opus-4-8_sierra_2026-08-04/run0.jsonl claude-opus-4-8_sierra_2026-08-04/run1.jsonl claude-opus-4-8_sierra_2026-08-04/run2.jsonl claude-opus-4-8_sierra_2026-08-04/run3.jsonl

  version      claude-opus-4-8_sierra_2026-08-04
  tasks        97, 4 runs for each task
  pass rate    39.7%
  noise        two runs differ on 17% of the tasks
               31% of the tasks pass in some runs and fail in others
  one run against one run, with no change at all
               a difference of 3 points or more in 54% of the cases
               95% of the differences are 8.2 points or less
  the smallest change that a comparison on these tasks could show, in the best case
               7.4 points with the runs in these files
               6.1 points with two times the runs

exit code 0
