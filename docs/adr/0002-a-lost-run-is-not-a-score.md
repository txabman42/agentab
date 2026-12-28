# ADR 0002: A lost run is not a score

Status: proposed (2026-12-28)

## Context

A run can have no score because of a fault outside the agent, for example an infrastructure error. In the public results that this project uses, 104 of 6,596 runs have no score, and two versions have most of them.

`docs/design.md` had two open questions about this: what agentab does with a lost run (question 3), and what a line with a score and with `"lost": true` means (question 12).

## Decision

- A lost run is not a score. agentab does not use it in a number. It counts the lost runs and shows the count.
- agentab has no option that counts a lost run as a failure. A user who wants this writes a score of 0 in place of `"lost": true`. Then the choice is in the data, where a reader of the result can see it.
- A line with a score and with `"lost": true` is an error. agentab does not guess which of the two is correct.
- A run that is not in its file, but that the file must have, is a lost run ([ADR 0004](0004-the-plain-format.md) and [ADR 0008](0008-the-reader-for-inspect-ai.md) say when this applies). The output shows how many of the lost runs are of this type.
- The noise report uses a task only if it has two runs or more with a score.

## Consequences

- agentab takes lost runs as lost by chance. If a version loses runs more frequently on tasks that it would fail, its numbers are too good. The output shows the number of lost runs, so that the user can see when this is possible.
- The limit for a warning about lost runs (question 10) and what a comparison shows for them are decisions for the `compare` command.
