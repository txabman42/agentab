# ADR 0004: The plain format

Status: accepted (2026-12-28). The rule for a field that is on a line two times was added on 2026-12-30, by a decision of the owner of the project (2026-12-29).

## Context

The plain format is the input that each user can write with a few lines of code. Its rules decide which mistakes agentab finds and which it does not. This record also answers a part of open question 11 of `docs/design.md` (what is an error) for the input.

## Decision

A plain file is UTF-8 text with one JSON object for each run, one object for each line (JSON Lines).

| Field | Rule |
|---|---|
| `task` | Necessary. A text that is not empty. |
| `score` | A number from 0 to 1. Necessary, unless the run is lost. |
| `lost` | `true` or `false`. A line with `"lost": true` must not have a score ([ADR 0002](0002-a-lost-run-is-not-a-score.md)). |
| `run` | Optional. A whole number, 0 or larger: the number of the run of this task in this file. |
| `agent`, `version` | Optional. Texts. |

More rules:

- **The score is from 0 to 1.** A score outside this range is an error, and the message tells the user to divide the score by its maximum. agentab never changes a score, and it never changes a score to pass or fail. The reason for the range: a point is one hundredth of the range from 0 to 1, so a score with a different range gives numbers with no clear meaning.
- **A field that is on a line two times is an error.** For example `{"task": "a", "score": 1, "score": 0}`. The JSON standard does not say which value is correct: one JSON reader takes the last value, and one more takes the first. The reader of the Go standard library takes the last and says nothing. So the score that agentab reads could be a different score from the one that the tool of the user reads. The rule applies to each field of the line, also to a field that agentab does not use, and also when the two values are equal. It applies to the name after JSON decoding, so `"score"` and `"\u0073core"` are the same field. It does not apply to an object in a value of the line: agentab does not read such a value. `"score"` and `"Score"` are two different fields, and agentab reads only the first.
- **`run` on all lines or on none.** If one line of a file has `run`, each line of that file must have it.
- **The same run two times is an error.** Two lines of one file with the same `task` and the same `run` are an error. The message names the two lines.
- **A run that is not in the file is a lost run.** agentab takes all run numbers that are in a file. If a task does not have a run with one of these numbers, agentab counts a lost run for it.
- **Without `run`**, each line of a task is one more run, in the order of the file. agentab then cannot see a run that is not in the file.
- A field that agentab does not know is ignored. An empty line is ignored. The mark for UTF-8 at the start of a file is accepted.
- These are errors, with the name of the file and the number of the line: a line that is not one JSON object, a line with text after its JSON object, a line that is not UTF-8 text, a field that is missing, has the wrong type, or is on the line two times, and a file with no runs.
- **The check for UTF-8 is necessary for correct numbers.** The JSON reader of the Go standard library reads each byte that is not valid UTF-8 as the same replacement character. Without the check, two different task identifiers of a file in a different encoding become one task, and the noise numbers are wrong.
- **Two limits keep a wrong file from using all memory.** A line is not longer than 1 MiB. Not more than 1,000,000 runs of one file can be "not in the file". A file above a limit is an error. The second limit also finds a common mistake: `run` used as the number of the line. Then each task lacks almost all run numbers.

## Consequences

- A user with scores from 1 to 5, or with a number of points, must convert them before agentab reads the file. This is on purpose: the user selects the conversion, not agentab.
- The rule for a run that is not in the file is wrong when the tasks of one file have different numbers of runs by intent. In that case, leave `run` out.
- A typing error in the name of an optional field is not found, because agentab ignores a field that it does not know.
- Each line is read two times: one time for its values, and one time for the names of its fields. The check uses the Go standard library only.
- A task identifier that has an escaped half of a character pair (for example `\ud800` alone) is valid UTF-8 text in the file, and the JSON reader changes it to the replacement character. agentab does not find this.
