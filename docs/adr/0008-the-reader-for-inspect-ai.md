# ADR 0008: The reader for Inspect AI

Status: accepted (2026-12-28)

## Context

The first reader reads the result files of Inspect AI. The owner selected this runner at the gate of the check of the existing tools. A reader must give the same runs that the runner wrote (claim C8), and it must not guess.

Inspect AI writes one log for each execution of an eval. The default log is a `.eval` file: a zip archive with Zstandard compression. The Go standard library cannot read that compression. Inspect AI can also write the log as one JSON file, and it can convert a log.

The facts below come from the log schema of Inspect AI 0.3.298 (`inspect log schema`) and from logs that the runner wrote in a container (`internal/input/testdata/inspect/`).

## Decision

**The reader reads the JSON log, version 2.** A `.eval` file is an error that gives the command to convert it: `inspect log convert --to json --output-dir DIR FILE`. A log with a different format version is an error.

| Log | agentab |
|---|---|
| One sample (`samples[]`) | One run |
| `id` of the sample (a text or a whole number) | The task, as a text |
| `epoch` of the sample | The number of the run |
| `scores` of the sample, with one scorer | The score |
| A sample with no score (for example a sample with an error) | A lost run |
| A sample with an error and a score | A run with that score, and a warning that gives the number of such runs |
| `uuid` of the sample | The identifier of the run. The same identifier in two files is an error |
| A sample of `eval.dataset.sample_ids`, for an epoch from 1 to `eval.config.epochs`, that is not in `samples` | A lost run that is not in the file |
| `status` that is not `success` | A warning in the report |
| `eval.task`, `eval.model`, the name of the scorer | Used only to find files of different evals, of different models, or with different scorers |

**The value of a score.** Inspect AI has letters for the common results. The reader uses the same numbers that Inspect AI uses for its own accuracy: `C` (correct) is 1, `I` (incorrect) is 0, `P` (partly correct) is 0.5, `N` (no answer) is 0. A number stays as it is and must be from 0 to 1. `true` and `false` are 1 and 0. Each other value is an error that names the task and the run: a different text, a list, an object, a number outside 0 to 1.

**More than one scorer is an error.** The message names the scorers. agentab cannot know which score the user wants, and it does not take the first one.

**Files of different evals, models, or scorers are an error.** When the logs of one command have more than one `eval.task`, more than one `eval.model`, or more than one name of a scorer, agentab stops. The model is a part of the version. Without this check, two evals with samples that have the numbers 1, 2, 3 as identifiers would be mixed with no notice. With two scorers, the difference between two ways to score would look like noise.

**The same run in two logs is an error.** When an eval stops with an error, the retry of Inspect AI (`eval_retry`) writes a second log. The second log has all runs. It has again the runs that ended in the first log, with the same `uuid`. If agentab counted them two times, the noise would be too low, because two copies of one run always agree. So two files that have a sample with the same `uuid` are an error. The message says to give only the log of the retry. A copy of a log is the same case.

**A run with an error and a score is used.** With `score_on_error`, the runner gives a score to a sample that has an error. The user selected that, so the reader uses the score. An error of the runner is not a fault of the agent, and such a score can make the result worse than it is. Thus the report has a warning with the number of these runs.

**A score that is not a number cannot be read.** Inspect AI writes a score of NaN or of infinity as the word `NaN` or `Infinity`. These words are not JSON, and the JSON reader of the Go standard library stops there. The command `inspect log exclude` writes `NaN` as the score of the sample that it excludes. agentab gives an error that says what the cause can be. It does not read such a log.

**No `agent` and no `version` come from the log.** The log has no field with that meaning.

**The reader reads one sample at a time**, because a log can be large.

**The content of a log is checked before it is used.** A log is a file that can come from a different person, and a different tool can change it. A number of epochs below 0 is an error. More than 1,000,000 planned runs that are not in the log are an error ([ADR 0004](0004-the-plain-format.md) has the same limit). The epoch of a sample must be from 1 to the number of epochs of the eval. The identifier of a sample must be a text or a whole number, in UTF-8. Text after the end of the log is an error, and so is a log with no end.

## What was checked with the real runner

- With `limit=3` on a dataset of 5 samples, `eval.dataset.sample_ids` has the 3 samples that the eval used, and `eval.dataset.samples` is 5. Thus `sample_ids` is the correct list of the planned samples.
- When an error stops the eval, the log has `status: error`, the samples that ended, the sample with the error, and a sample that was cancelled. The other planned samples are not in the log.
- When the eval continues after an error (`fail_on_error=False`), the sample with the error is in the log with `"scores": {}`, and the status is `success`.
- With `score_on_error=True`, the sample with the error has the field `error` and the score `I`.
- After a retry of an eval of 4 tasks and 2 epochs that stopped in its sixth run, the second log has 8 samples. 5 of them have the same `uuid` as in the first log. The two logs have a different `eval.run_id` and the same `eval.task_id`.
- A scorer that gives NaN or infinity makes a log with the word `NaN` or `Infinity`. After `inspect log exclude`, the score of the excluded sample is `NaN`. That sample has no field `invalidation`.

## Consequences

- A user of the default `.eval` log must convert it first. A reader for `.eval` needs a dependency for Zstandard, and thus its own decision record.
- An eval with two scorers cannot be read. An option to select the scorer is a possible next step. Until then, the user writes a plain file.
- A text value that Inspect AI itself would convert (for example `yes`, or a number as a text) is an error here. This is on purpose: the reader accepts the documented letters and no more.
- A sample that reached a limit of the runner (time, tokens) and has a score is a run with that score. The agent used its budget, and the score says what came of it.
- The check of the model stops a user who gives logs of two models on purpose. That user has two versions, and the `compare` command is the tool for that.
- The test files come from Inspect AI 0.3.298. A later version of the runner can change the log. The format version in the log is the guard.
- A user of `inspect log exclude` cannot give the log to agentab. To read `NaN` as a lost run is a possible next step. It needs a reader for text that is not JSON.
- The check of the same run needs the `uuid` of the samples. A log with no `uuid` is not checked.
- The log schema has the fields `invalidated` (for the log) and `invalidation` (for a sample). The reader does not read them. No command of the runner that was tried made a log with these fields set, so there is no test file from the runner for them.
