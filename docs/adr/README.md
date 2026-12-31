# Decision records

Each file in this folder is one decision about the method, the interface, or the scope of agentab: the context, the decision, the reasons, and the consequences. A record is not changed after it is accepted, except for a note that names a later record. So a record can describe a method that a later record changed. [`docs/design.md`](../design.md) has the method as it is today.

Where a record from before 2026-12-30 says "the README", the text can now be in [`docs/guide.md`](../guide.md), [`docs/limits.md`](../limits.md), or [`docs/evidence.md`](../evidence.md) ([ADR 0027](0027-the-readme-is-short.md)).

## Status

- **accepted:** the decision is in the code and in the documents.
- **proposed:** the maintainer did not decide yet. The record says what the code does until then.

## Words about the process

agentab was built in steps, and the records name them. These words are not about the tool:

| Word | Meaning |
|---|---|
| The owner | The maintainer of the project, who makes each decision about the scope, the method, and public text. |
| The builder | The person or the coding agent that wrote a change. |
| The reviewer | A person or a coding agent that did not write the change, and that looks for a wrong verdict ([`docs/testing.md`](../testing.md), layer 6). |
| A milestone | One step of the work before the first release. M0: the check of existing tools. M1: the input and the noise report. M2: the comparison. M3: the proof on real data. M4: the material for the release. |
| A gate | The end of a milestone. The owner reads the report of the builder and the report of the reviewer, and decides what comes next. |

## The records

| Record | Decision |
|---|---|
| [0001](0001-scope-ends-at-the-verdict.md) | The scope ends at the verdict (accepted) |
| [0002](0002-a-lost-run-is-not-a-score.md) | A lost run is not a score (accepted) |
| [0003](0003-no-dependency-for-the-noise-report.md) | The noise report has no dependency outside the standard library (accepted) |
| [0004](0004-the-plain-format.md) | The plain format (accepted) |
| [0005](0005-several-files-for-one-version.md) | Several files for one version (accepted) |
| [0006](0006-the-numbers-of-the-noise-report.md) | The numbers of the noise report (accepted) |
| [0007](0007-the-limit-of-claim-c10.md) | The limit of claim C10 (accepted) |
| [0008](0008-the-reader-for-inspect-ai.md) | The reader for Inspect AI (accepted) |
| [0009](0009-the-interface-of-the-noise-command.md) | The interface of the noise command (accepted) |
| [0010](0010-the-test-grid-of-the-comparison.md) | The test grid of the comparison (accepted) |
| [0011](0011-the-interval-method.md) | The interval method (accepted) |
| [0012](0012-the-verdict-rule.md) | The verdict rule and the margin (accepted) |
| [0013](0013-lost-runs-in-a-comparison.md) | Lost runs in a comparison (accepted) |
| [0014](0014-the-checks-between-the-sides.md) | The checks between the baseline, the candidate, and the control (accepted) |
| [0015](0015-what-is-missing.md) | What is missing when the verdict is `not known` (accepted) |
| [0016](0016-many-candidates.md) | Many candidates and many looks (proposed) |
| [0017](0017-the-interface-of-the-compare-command.md) | The interface of the compare command (accepted) |
| [0018](0018-the-changes-after-the-review-of-m2.md) | The changes after the review of M2 (accepted) |
| [0019](0019-the-cost-of-the-method-and-the-known-shape.md) | The cost of the method in place of the floor, and the known shape above the limit (accepted) |
| [0020](0020-the-proof-on-real-data.md) | The proof on real data: all versions, three data sets, one command (accepted) |
| [0021](0021-the-changes-after-the-code-review-of-m3.md) | The changes after the code review of M3 (accepted) |
| [0022](0022-the-number-of-runs-goes-out-of-compare.md) | The number of runs goes out of `compare` (accepted) |
| [0023](0023-an-error-of-the-program.md) | An error of the program gives exit code 3 (accepted) |
| [0024](0024-the-example-for-a-ci-job.md) | The example for a CI job (accepted) |
| [0025](0025-the-readme-is-tested.md) | The README is tested against recorded outputs (accepted) |
| [0026](0026-the-release.md) | The release is a script and a draft (accepted) |
| [0027](0027-the-readme-is-short.md) | The README is short, and three pages have its details (accepted for the short README, the rest is proposed) |
| [0028](0028-the-way-to-the-first-verdict.md) | The way to the first verdict: an example that makes result files (accepted) |
