# ADR 0027: The README is short, and three pages have its details

Status: accepted (2026-12-30) for the short README. The owner of the project asked for it after the gate of the milestone that made the release material. The owner then asked for badges at the start, and for a text that says more clearly why a reader needs the tool, when to use it, and why to trust it more than other ways to compare. The names of the three pages, the content of the README, and the extension of the test are how the builder did it. They are proposals until the owner accepts them.

## Context

The README was the first page and also the full manual. It had each option, each rule of the input, all limits, the evidence, and the commands that make each number again: about 2,900 words of text.

The owner asked for a README that a person reads first. A person must understand fast what agentab is, and must find the answer to a doubt easily. The details go to `docs/`, and the README sends the reader there.

One fact sets the design. [ADR 0025](0025-the-readme-is-tested.md) tests each output and each number of the README against a recorded output. A text that leaves the README must not lose its test.

## Decision

1. **The README is short.** It has about half of the words. Its parts, in this order: four badges, what agentab is, one real output, why you need it, when to use it and when not, why you can trust it, how to install it, a quick start with the verdicts and their exit codes (it starts with the result files of an example, [ADR 0028](0028-the-way-to-the-first-verdict.md)), the most important limits, the answers to two common questions, and a table of the documents.
   - **Why you can trust it** has a table of three methods on the same eight comparisons of public results with no difference on average: each pair of runs as a unit, the task as the unit with a simple interval, and agentab. The numbers come from two recorded outputs of the reference check, and the test reads that the two outputs have the same eight comparisons. The eight cases are small and are an easy kind of case for the method, and the README says so: it gives the highest rate of agentab for one pair in all public results next to them. It also says that the false alarms of other tools were not measured.
   - **The four badges** are the CI workflow, the Go version of `go.mod`, the latest release, and the license. There is no badge of the Go reference, because agentab has no package that a different program can import. An outside service draws each badge. A test checks that each badge names the module of `go.mod`, a workflow that exists, or a file that exists. No test can see what a badge shows, and a badge shows nothing before the repository is public.
2. **Three pages have the details.**
   - [`docs/guide.md`](../guide.md): each command and each option, the input formats, what agentab does with the data, and what it does not do.
   - [`docs/limits.md`](../limits.md): all limits, with their numbers.
   - [`docs/evidence.md`](../evidence.md): the evidence, the results on public data, the commands that make each number again, and the sources of the method.
3. **No statement of the old README was removed.** Each one is in the README or in one of the three pages. A page got a sentence only where the move made one necessary.
4. **The check of ADR 0025 applies to the four pages in the same way.** So no output and no number lost its test.
   - A block of a page that starts with `$ agentab ` is compared with its recorded output. Each recorded command must be shown in a page, and the first one must be shown in the README.
   - The table of the test has the texts of all four pages. Each text of the table must be in a page. After the removal of the texts of the table, no page has a digit.
   - Each example of a plain file in a page must be a file that the reader of agentab reads.
5. **The rule "a new claim needs a test first" applies to the four pages,** not only to the README.

## Reasons

- A first reader decides in a short time if a tool is of use. A page that is also the manual makes that reader search for the first command.
- The limits stay on the first page as a short list, before the evidence. A reader who stops after the README has seen the most important ones, and the sentence that sends them to all limits.
- Three pages, and not one, because a reader comes with one of three questions: how do I use it, what can go wrong, and why can I trust it.
- The test was extended, and the moved text was not left without a test, because a wrong number in `docs/limits.md` is the same fault as a wrong number in the README.

## Evidence

- `make check` passes with the four pages.
- 29 wrong changes of the four pages and of their sources, one at a time: the test found each one. They were: a number that changed, a new number with no source, a line of an output block that changed or was removed, a mark that was removed, an option of a shown command that changed, an example of a plain file that agentab cannot read, a text of the table that no page has, and a source that changed.
- A reviewer who did not write the change read the four pages as a first reader, compared each sentence of the old README with the new pages, and ran the tool to check the new sentences. The reviewer found no wrong number and no wrong output. The reviewer found 22 points in the text, and they were corrected before the commit. One was left for the owner: see the first limit below.

## Limits

- **The README of a release archive has links to pages that the archive does not have.** An archive has the binary, the license, and the README ([ADR 0026](0026-the-release.md)). Before this record, that README had all limits and each option. Now it has the short list, and its links to `docs/` do not work in the archive. The archive did not change with this record. The owner decides if the three pages go into the archive.
- **A reader who stops after the README does not see all limits.** The README has six of them, and it says that `docs/limits.md` has all.
- The check does not read a sentence, as before (ADR 0025). It finds a number or an output that changed.
- Records from before this one say "the README" for a text that can now be in one of the three pages. They are not changed. The index of the records says so.
