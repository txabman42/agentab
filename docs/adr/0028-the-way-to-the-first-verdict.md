# ADR 0028: The way to the first verdict

Status: accepted (2026-12-31). The owner asked for the change (2026-12-30), left the form to the builder, and accepted the record. The command that runs an eval ("Not decided", below) has no answer yet.

## Context

The quick start of the README started with "Run your eval with the baseline and with the candidate on the same tasks, two times or more for each version". The owner read it as a first reader and asked: how does a user know how to make these files, should agentab help with that, and is this way not hard to understand?

The question goes to the root problem ([`docs/design.md`](../design.md#the-root-problem)). A sound answer needs a fair comparison, a true score for each run, and sufficient data. agentab makes none of the three: it does the step after them ([ADR 0001](0001-scope-ends-at-the-verdict.md)). So a person who has an agent and no eval with repeated runs could not get to a first verdict, and the documents did not say how to get there.

Three ways to close the gap:

1. A command of agentab that runs the eval of the user several times and collects the files.
2. More readers, so that more runners need no conversion.
3. Documents and an example that show the way from an eval to the result files.

## Decision

1. **agentab still does not run an agent.** Way 1 is a change of the scope. It needs the tasks, the agent, and the scorer of the user, and the hard cases of a runner (lost runs, parallel runs, an environment that changes between runs). Good runners exist. A tool that only reads the scores also cannot change how they are made, and that is part of why a verdict can be trusted.
2. **An example makes result files.** `examples/quickstart/eval.py` is a small eval loop in Python with no package. It runs two versions of a toy agent on the same tasks, 4 times for each version, and writes one plain file for each execution. A user copies it and replaces three marked parts: the tasks, the call of the agent, and the scorer. The loop shows the three rules that a writer of such a loop gets wrong by accident: one file for each execution, a line for each lost run and a score of 0 for a failure of the agent, and no change but the version.
3. **The repository has the result files of the example,** in `examples/quickstart/results/`. So a person with no eval and no Python gets a first verdict with one command. The results are invented, and each page that names them says so.
4. **The quick start of the README starts with that command.** Then it has the three steps for an eval of the user, with a table of three ways to the files: Inspect AI (two options of `inspect eval`, no conversion), the loop of the example, and a conversion to the plain format. `docs/guide.md` has a new part, "Get the result files", with the commands of each way.
5. **The example has a test, and the test is a gate.** `examples/quickstart/test.sh` runs in `make check` and in the CI. It runs `eval.py` and compares its files with the files of the repository, and it runs the command of the README on the files of the repository and compares the report with the recorded report `want.txt`. `readme_test.go` checks that each command of a page that names files of `examples/` names files that exist.
6. **More readers come later** (way 2), each with result files of the real runner, as the rule for a reader says.

## Evidence

- The first form of the toy eval had 60 tasks. With a true gain of the candidate on half of the tasks, agentab said `not known` (difference +8.3 points, interval -1.2 to +16.9). The builder did not look for a different seed. The eval got 100 tasks, as a real eval that is too small must get more tasks, and the verdict is `better` (+10.5 points, interval +3.3 to +16.9).
- The two options for Inspect AI ran in the container with the pinned Inspect AI 0.3.298 and no network: `inspect eval` with `--epochs 2 --log-format json --log-dir`, one time for each side, and then `agentab compare` on the two logs. agentab read 4 tasks with 2 runs for each task.

## Limits

- **`make check` needs `python3` now,** with no package. The scripts of `validation/` needed it before, and the CI has it. A contributor with no Python cannot run all gates.
- **The results of the example are invented.** A reader can take the report of the example for evidence. The pages say that it is not.
- **The loop is not a runner.** It runs the tasks one after the other and cannot continue after a stop. The page of the example says so.
- **The way with Inspect AI has no test in the gates.** It ran one time by hand, with the pinned version. A later version of Inspect AI can change its options. The reader has tests with logs of the real runner ([ADR 0008](0008-the-reader-for-inspect-ai.md)).
- **A user of a different runner still writes a conversion.** That is the gap that way 2 closes later.

## Not decided

A command that runs the eval command of the user several times (way 1). The owner has the question. If the answer is yes, it needs a record that changes ADR 0001.
