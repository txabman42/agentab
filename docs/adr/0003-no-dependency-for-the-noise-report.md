# ADR 0003: The noise report has no dependency outside the standard library

Status: proposed (2026-12-28)

## Context

`AGENTS.md` asks for the Go standard library first, and for a decision record for each dependency. Open question 4 of `docs/design.md` says that the standard library has no quantile function for the interval.

## Decision

The input layer, the first reader, and the noise report use only the Go standard library.

- The noise report needs two points of the normal distribution (97.5% and 80%). They are constants in the code.
- It needs the tail of the normal distribution. `math.Erfc` gives it.
- The first reader reads JSON with `encoding/json`.

## Consequences

- A reader for the default `.eval` log of Inspect AI is not possible without a dependency, because that file uses Zstandard compression. See [ADR 0008](0008-the-reader-for-inspect-ai.md).
- Question 4 stays open for the interval of the `compare` command. A quantile of the normal distribution for any level needs no dependency (`math.Erfinv`). A quantile of the t distribution is not in the standard library.
