# ADR 0007: The limit of claim C10

Status: accepted (2026-12-28)

This record changes a limit of `docs/testing.md`. `AGENTS.md` permits that only with a decision record. The owner accepted it at the gate of this milestone (2026-12-28).

## Context

Claim C10 says that the 95% size of the noise report holds for new runs. The first text of its limit was: "a new pair of single runs has a difference below the reported size in 93.0% to 97.0% of the comparisons", in each of the 90 cells.

No method can meet that text. With scores of 0 and 1, the difference of two mean scores is a whole number of steps of 1 divided by the number of tasks. When few tasks have noise, one step holds a large share of all differences: in the cells of the grid, 0.8% to 14.8% of the new differences are exactly equal to the reported size, and in 37 of 86 cells it is more than 4%. The range from 93% to 97% is 4 points wide. So the share of differences "at or below" a size can go from below 93% to above 97% in one step, and then no size is inside the range. Two more points were not in the first text:

- It does not say if a difference that is equal to the size is "below" it. On a grid, this case is frequent.
- It does not say what counts when the report gives no size ([ADR 0006](0006-the-numbers-of-the-noise-report.md)).

Measured with the code of this record (10,000 comparisons for each cell, fixed seeds): in the 86 cells where the report gives the size in 1,000 comparisons or more, a new difference is the size or less in 94.4% to 99.3% of them. With the first text, 15 cells are above 97.0% and no cell is below 93.0%.

## Decision

The limit of C10 is:

- Count only the comparisons where the report gives the size. A cell with fewer than 1,000 such comparisons has no limit. The test output shows these cells.
- In each other cell, a new pair of single runs has a difference **larger** than the reported size in not more than 7.0% of the comparisons, and a difference **smaller** than the reported size in not more than 97.0%. A difference that is equal to the size counts for neither.
- Not too careful: in the cells with 100 tasks or more and a mean of 0.30 or 0.50, the report gives the size in each comparison.

The grid, the number of comparisons, and the rule for the seeds do not change.

## Why this is the same claim

The report says: "95% of the differences are N points or less". The two parts of the limit test that sentence from the two sides. The first part says that the size is not too small: not more than 7.0% of new differences are above it (the same 93.0% as before). The second part says that the size is not too large: the next smaller step would hold not more than 97.0% of the differences. For a number that is not on a grid, the two parts together are the first text.

## Consequences

- The measured values: the largest share above the size is 5.6%, and the largest share below the size is 95.5%. Four cells have no limit (50 or 100 tasks, a mean of 0.98, tasks of the type `mixed`): fewer than one task in a hundred has noise there, and the report gives a size in 1.4% to 8.4% of the comparisons.
- The test cannot find a size that is too small in the cells with no limit. The rule for too little variation is the guard there.
- `make check` runs the 10 cells with 50 tasks and 2 runs. `make prove` runs all 90 cells.
