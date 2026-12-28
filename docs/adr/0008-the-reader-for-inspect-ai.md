# ADR 0008: The reader for Inspect AI

Status: proposed (2026-12-28)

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
| A sample of `eval.dataset.sample_ids`, for an epoch from 1 to `eval.config.epochs`, that is not in `samples` | A lost run that is not in the file |
| `status` that is not `success` | A warning in the report |
| `eval.task`, `eval.model` | Used only to find files of different evals or of different models |

**The value of a score.** Inspect AI has letters for the common results. The reader uses the same numbers that Inspect AI uses for its own accuracy: `C` (correct) is 1, `I` (incorrect) is 0, `P` (partly correct) is 0.5, `N` (no answer) is 0. A number stays as it is and must be from 0 to 1. `true` and `false` are 1 and 0. Each other value is an error that names the task and the run: a different text, a list, an object, a number outside 0 to 1.

**More than one scorer is an error.** The message names the scorers. agentab cannot know which score the user wants, and it does not take the first one.

**Files of different evals or models are an error.** When the logs of one command have more than one `eval.task` or more than one `eval.model`, agentab stops. The model is a part of the version. Without this check, two evals with samples that have the numbers 1, 2, 3 as identifiers would be mixed with no notice.

**No `agent` and no `version` come from the log.** The log has no field with that meaning.

**The reader reads one sample at a time**, because a log can be large.

**The numbers in a log are checked before they are used.** A log is a file that can come from a different person. A number of epochs below 0 is an error. More than 1,000,000 planned runs that are not in the log are an error ([ADR 0004](0004-the-plain-format.md) has the same limit).

## What was checked with the real runner

- With `limit=3` on a dataset of 5 samples, `eval.dataset.sample_ids` has the 3 samples that the eval used, and `eval.dataset.samples` is 5. Thus `sample_ids` is the correct list of the planned samples.
- When an error stops the eval, the log has `status: error`, the samples that ended, the sample with the error, and a sample that was cancelled. The other planned samples are not in the log.
- When the eval continues after an error (`fail_on_error=False`), the sample with the error is in the log with `"scores": {}`, and the status is `success`.

## Consequences

- A user of the default `.eval` log must convert it first. A reader for `.eval` needs a dependency for Zstandard, and thus its own decision record.
- An eval with two scorers cannot be read. An option to select the scorer is a possible next step. Until then, the user writes a plain file.
- A text value that Inspect AI itself would convert (for example `yes`, or a number as a text) is an error here. This is on purpose: the reader accepts the documented letters and no more.
- A sample that reached a limit of the runner (time, tokens) and has a score is a run with that score. The agent used its budget, and the score says what came of it.
- The check of the model stops a user who gives logs of two models on purpose. That user has two versions, and the `compare` command is the tool for that.
- The test files come from Inspect AI 0.3.298. A later version of the runner can change the log. The format version in the log is the guard.
