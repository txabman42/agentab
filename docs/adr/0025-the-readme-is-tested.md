# ADR 0025: The README is tested against recorded outputs

Status: accepted (2026-12-30). The owner of the project accepted it at the gate of the milestone that made the release material. [ADR 0027](0027-the-readme-is-short.md) makes the README short and applies the check of this record to the README and to three pages of `docs/`.

## Context

The README is the first page of a public project. It shows outputs of the binary and it gives numbers: rates of the simulation, results on public data, limits. Before this decision, a person copied each of them into the README by hand. An output or a number could change in the code and stay in the README, and no gate would fail. For a tool that gives verdicts, a wrong number on the first page is a fault of the same type as a wrong verdict in a document.

Two more facts set the design:

- `make check` must stay below 60 seconds and must not need the network. The public data are not in the repository. The full simulation takes about 5 minutes, and the checks on public data take about 45 minutes.
- The repository already has recorded outputs: a script makes an output from the binary and the data, and compares it with a file in git.

## Decision

The README is checked in two steps. Each step fails when its two sides do not agree.

1. **Each source of the README is a recorded output.**
   - `validation/tau2/readme.sh` runs the three commands that the README shows, with the binary and the public results of the first data set. It compares what they print with `validation/tau2/readme_output.txt`. `make validate` runs it.
   - `validation/simulation/prove.sh` (`make prove`) runs all cells of the simulation and compares the summary lines of the tests with `validation/simulation/summary_output.txt`. The summary lines are log lines of the tests with the prefix `summary:`. They change no limit, no cell, and no seed.
   - The other numbers come from the recorded outputs that `make validate` already compares.
2. **`readme_test.go` compares the README with the recorded outputs.** It is a test file at the root of the module, in a package that has tests only, and it runs in `make check`.
   - A block of the README that starts with `$ agentab ` must have a mark before it: an HTML comment `recorded output: NAME`. The options of the command must be the options of the recorded command, and each line of the block must be a line of the recorded output, in the same order. A line `  ...` stands for lines that the block leaves out.
   - Each recorded command must be shown in the README.
   - Each number in the text of the README must be in a table of the test. An entry has the text of the README and its sources: a text that a recorded output or a file of the code has, or a function that calculates the text from a recorded table (for a lowest and a highest value). After the removal of the texts of the table, of link addresses, and of the numbers of decision records, the text of the README must have no digit.
   - The example of a plain file in the README must be a file that the reader of agentab reads.

The README can make the name of a file or a folder shorter in a command line, and it says so. The options and the output are exact.

## Consequences

- A change of the text output, of a rate of the simulation, or of a result on public data fails a script (`make validate` or `make prove`) until the recorded output is made again on purpose. Then `make check` fails until the README agrees.
- A new number in the README needs an entry in the table of the test, with its source. This makes the rule "a new claim in the README needs a test first" a gate.
- A person who changes the README for a reason of style must sometimes change the table of the test also, because the table has the exact text. This is a cost that the decision accepts.
- `make prove` now fails when the summary is different, also when all limits hold. A summary that is different after a change of the statistics is a result that a person reads and records.

## Limits

- The check does not read a sentence. It finds a number or an output that changed. It does not find a sentence that says something wrong about a correct number, and it does not find a claim that has no number. A person must read the text, and the review of each release reads it.
- `make check` compares the README with the recorded outputs, not with the binary. The recorded outputs are compared with the binary by `make validate` and `make prove`, which a person runs before each release ([`docs/testing.md`](../testing.md), "How to run the tests"). Between two releases, a recorded output can be out of date if a person does not run them.
- A number that is written as a word ("half", "one in twenty") is not checked.
