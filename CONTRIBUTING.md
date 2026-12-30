# Contribute to agentab

agentab gives verdicts, so the first rule of the project is about the verdict: **a wrong verdict is worse than `not known`.** A change that makes agentab say `better` or `worse` more frequently must show that the rate of false alarms stays in its limit.

## Report a wrong verdict

This is the most valuable report. Use the issue form "A wrong verdict". It asks for the result files, or for a script that makes data of the same shape. Each report becomes a permanent test.

## Report a different problem

Open an issue with the version (`agentab --version`), the command, the output, and what you expected. For a security problem, read [`SECURITY.md`](SECURITY.md) first and do not open a public issue.

## Before you propose a feature

agentab reads results and gives a verdict. It does not run agents, score runs, split traffic, or store data ([ADR 0001](docs/adr/0001-scope-ends-at-the-verdict.md)). A feature outside this scope is not accepted. Open an issue before you write the code, and say which part of the root problem in [`docs/design.md`](docs/design.md) the feature solves.

## Build and test

You need Go 1.25 or later and [golangci-lint](https://golangci-lint.run/) version 2. `make check` also needs `python3`, with no package, for the test of an example.

| Command | Purpose | Time |
|---|---|---|
| `make check` | All gates: lint, tests, build, and the tests of the two examples. CI runs the same gates | about 1 minute |
| `make prove` | All shapes of the simulation, and a comparison of its summary with the recorded output | about 5 minutes |
| `make validate` | All checks on the public results of three benchmarks. The first run downloads the results | about 45 minutes |

Run `make check` before each commit. Run `make prove` when you change the statistics. Run `make validate` when you change the statistics, the comparison, or an input reader. CI does not run `make prove` or `make validate`, so say in the pull request that you ran them, with the last lines of their output.

## The rules for a change

[`AGENTS.md`](AGENTS.md) has all rules, for a person and for a coding agent. The most important:

- **Write the test first.** See it fail, then write the code.
- **Do not change a limit, the grid, or a seed of a statistical test to make the test pass.** A change of a limit is a decision of the maintainer, with a decision record.
- **An expected value in a statistics test comes from outside the code:** a calculation by hand in a comment, or a known package with the command that made the value.
- **A test file for a reader comes from the real runner,** with the script and the runner version that made it.
- **The Go standard library only.** A new dependency needs a decision record that gives the reason.
- **A change of the method, the interface, or the scope needs a decision record** in [`docs/adr/`](docs/adr/).
- **The README says only what the tool does today, and it is short.** The details are in [`docs/guide.md`](docs/guide.md), [`docs/limits.md`](docs/limits.md), and [`docs/evidence.md`](docs/evidence.md). Each output and each number of these four pages has a recorded output or a line of the code as its source, and `readme_test.go` fails when they do not agree. If you change an output, make the recorded output again with its script, and say why in the commit message.
- **Use the words of [`CONTEXT.md`](CONTEXT.md)** in code, tests, documents, and output. Use short sentences and plain words.

## Commits and pull requests

- One topic for each commit. The message format is `area: what changed`, for example `stats: add the paired interval`.
- A pull request says what it changes, why, and which commands you ran.
- Your contribution has the license of the project, [Apache License 2.0](LICENSE).
