# Instructions for agents and contributors

agentab compares two versions of an AI agent on the same tasks and gives a verdict: `better`, `worse`, `not different`, or `not known`.

Read these files before you change something:

1. [`README.md`](README.md) and [`docs/limits.md`](docs/limits.md): what the tool does, its status, and its limits.
2. [`docs/design.md`](docs/design.md): the root problem, the method, the limits, the open questions.
3. [`docs/testing.md`](docs/testing.md): the claims and the test for each claim.
4. [`CONTEXT.md`](CONTEXT.md): the words of the project. Use them in code, tests, documents, and output.
5. [`docs/adr/`](docs/adr/): the decisions.

## The three rules that matter most

1. **Keep the invariant.** When the candidate is not better and not worse on average, agentab says `better` or `worse` in not more than the planned rate. A wrong verdict is worse than `not known`. Do not change a limit, the grid, or a seed in a statistical test to make the test pass.
2. **Stay in scope.** agentab reads results and gives a verdict ([ADR 0001](docs/adr/0001-scope-ends-at-the-verdict.md)). It does not run agents, score runs, split traffic, or store data. If a task needs one of these, stop and ask.
3. **Start from the root problem.** Before you add something, say which part of the problem in `docs/design.md` it solves. If you cannot, do not add it.

## Commands

| Command | Purpose |
|---|---|
| `make check` | All gates: lint, tests, build, and the tests of the two examples. It must pass before each commit. CI runs the same gates. It needs `python3` for the example that makes result files. |
| `make test` | Tests with the race detector. |
| `make lint` | Linters and format check. |
| `make fmt` | Format the code. |
| `make build` | Build `bin/agentab`. |
| `make prove` | All cells of the simulation tests, with the rates of each cell. It compares the summary with its recorded output. About 5 minutes. Run it when the statistics change. |
| `sh validation/tau2/reproduce.sh` | The second implementation on the public data. It needs the network for the first run and takes about 3 minutes. |
| `sh validation/tau2/noise_check.sh` | The noise report of agentab against the reference numbers on the public data. About 20 seconds. |
| `sh validation/tau2/compare_check.sh` | `agentab compare` against the second implementation, and the invariant on the public data. About 2 minutes. |
| `sh validation/tau2/readme.sh` | The three commands that the README and `docs/guide.md` show, against their recorded output. About 10 seconds after the first download. Run it when the text output changes. |
| `sh scripts/release_test.sh` | The test of the release script: it makes the archives of a test version and checks them. About 30 seconds the first time. Run it when the release script changes. |
| `make validate` | All checks on real data: the four scripts above, and all versions and all pairs of three public data sets. It compares each output with its recorded output. The first run needs the network. About 45 minutes. Run it when the statistics, the comparison, or the input changes. |

## Layout

```
cmd/agentab/        The command. Flags, files, exit codes. No statistics.
internal/stats/     Statistics as pure functions. No files, no flags, no output.
internal/input/     Readers: files to runs.
internal/noise/     The noise report of one version: which tasks are used, what is not used.
internal/compare/   The comparison: pairing, quality, verdict.
internal/report/    Output: text and JSON.
validation/         The second implementation, the public data checks, and the recorded outputs. No Go code.
readme_test.go      The test of the README and of its three pages in docs/ against the recorded outputs.
examples/ci/        An example for a CI job, with its test. No Go code.
examples/quickstart/ An example eval that makes result files, with its files and its test. No Go code.
scripts/            The release script and its test. No Go code.
docs/               The guide, the limits, the evidence, the design, the test method, the decisions.
```

Make a package when a change needs it, not before.

## Code

- Go standard library first. A new dependency needs an ADR that gives the reason.
- Functions in `internal/stats` are pure. Code that uses random numbers takes a seed or a source as a parameter.
- No global state. No `panic` for an input error. Only `main` calls `os.Exit`.
- Wrap an error with the context that a user needs to correct the input (file, line, field).
- The linter has two `gosec` rules off, with the reason in `.golangci.yml`. A `//nolint` comment needs a reason on the same line.
- Tests are table-driven and have names that say the case.
- Do not add a feature, an option, or an abstraction that the task did not ask for.

## Tests

- Write the test first. Then write the code that makes it pass.
- Each claim in `docs/testing.md` has a test. A new claim in the README or in one of its three pages needs a test first.
- An expected value in a statistics test comes from outside the code: a calculation by hand in a comment, or a known package with the command that made the value.
- A test file for a reader comes from the real runner, with the script and the runner version that made it. Do not write such a file by hand.
- Update a golden file only on purpose, and say why in the commit message.
- A simulation test uses fixed seeds and gives the same result each time.

## Documents

- The README says only what the tool does today. Mark planned items as planned.
- The README is short, and a person reads it first. It says what agentab is, how to start, what the limits are, and where the details are. Put a detail in a page of `docs/`, and link it from the README: [`docs/guide.md`](docs/guide.md) (how to use it), [`docs/limits.md`](docs/limits.md), or [`docs/evidence.md`](docs/evidence.md).
- Each output and each number of the README and of these three pages has a recorded output or a line of the code as its source ([ADR 0025](docs/adr/0025-the-readme-is-tested.md), [ADR 0027](docs/adr/0027-the-readme-is-short.md)). When you add a number to one of them, add it to the table of `readme_test.go` with its source. Do not copy an output into a page by hand: run the script that records it.
- A change of the method, the interface, or the scope needs an ADR in `docs/adr/`.
- Use short sentences and plain words. State the limits. Do not use sales language.

## Git

- One topic for each commit. Message format: `area: what changed`, for example `stats: add the paired interval`.
- Work on a branch. Do not commit to `main` directly after the first commit.
- Do not push, and do not open a pull request, unless the owner tells you to.
- Do not make a tag or a release. [`docs/releasing.md`](docs/releasing.md) has the steps of a release, and they are the steps of a maintainer.

## When you are not sure

Stop and ask. A question costs less than a wrong design. Write an open question in `docs/design.md` if the answer must wait.
