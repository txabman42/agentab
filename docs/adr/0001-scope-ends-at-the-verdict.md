# ADR 0001: The scope ends at the verdict

Status: accepted (2026-12-28)

## Context

A team changes an agent that is in use: a new model, a new prompt, a new tool. The team wants to know if the candidate is better or worse than the baseline, and by how much.

A full answer has many parts: something must run the agent, something must score each run, something can split traffic, something can stop a release. Tools exist for each of these parts. This project works on one part only, the verdict: the step from two sets of scores to "better, worse, not different, or not known".

A tool that does all parts must integrate with many systems. Each integration limits who can use the tool, and each one is work that does not improve the verdict.

## Decision

agentab reads results and gives a verdict. The scope ends there.

In scope:

- Read the scores of two versions (and of an optional control) from files.
- Report the noise of one version from its repeated runs, and the size of change that a comparison could show.
- Compare them with the task as the unit.
- Give the difference, the interval, the noise, the verdict, and the comparison quality.
- Tell the user how many more tasks or runs are necessary when the verdict is `not known`.
- Give the output as text, as JSON, and as an exit code.

Out of scope:

- To run agents or tasks.
- To score a run (no judge model, no checks of the answer).
- To split traffic, to control a release, to roll back.
- To verify the identity of an agent. agentab reads an identity as a name and does not talk to an identity system.
- To store results, to show a dashboard, to collect traces.

For each system that is out of scope, the project gives an example of how to connect it (for example a CI job). The project does not give an integration that it must maintain.

## Consequences

- The input is generic. A reader for the result files of one runner is in scope, because it only converts a file.
- The user owns the fair comparison. agentab checks what it can see in the data (the same tasks, lost runs, a control) and states the comparison quality. It cannot see a difference in the environment that the data do not show.
- A request to add a runner, a judge, or a release controller is declined with a pointer to this record.
- If the verdict is not useful without one of the parts that are out of scope, this record must be replaced by a new one. It must not be bypassed.
