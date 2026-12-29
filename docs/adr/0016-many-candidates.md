# ADR 0016: Many candidates and many looks

Status: proposed. Not built for the first release (decided at the gate of the milestone, 2026-12-29). The question is decided again after the release, when a user asks for the option.

## Context

Open question 14 of `docs/design.md`: a loop that tries 20 candidates (for example 20 prompts) and keeps the best one selects noise. Each comparison has a false alarm rate of about 5%. With 20 candidates and no true difference, the probability that one or more of them gets `better` is much higher than 5%. The same applies to a user who looks at the result many times and stops when it is good.

Programs and agents are callers of this tool, so this is a normal use. The owner decided on 2026-12-28 to decide this question together with the `compare` command. The check of the existing tools found three answers: one tool counts the looks, one has a test that permits a look after each round, and one divides the level by the number of candidates.

## Decision

This record proposes the design. **It is not in the code.** It is implemented only if the owner of the project accepts it. The decision of 2026-12-29: not for the first release. The README keeps the limit.

1. **An option `--candidates N`.** The user, or the program that calls agentab, gives the number of candidates that are compared with the same baseline in one search. agentab then makes the interval for a level of `1 - 0.05 / N` in place of 95% (the Bonferroni correction). The output states the level and the number. The default is 1.
2. **The same option is the answer for many looks:** a user who looks `N` times gives `N`.
3. **agentab does not count.** It stores no data ([ADR 0001](0001-scope-ends-at-the-verdict.md)), so it cannot know how many comparisons a user made. The caller must give the number. The README says so.
4. **The winner must run again.** The documents say that the mean score of the best of many candidates is too high, and that the correct last step is a new comparison of the winner with the baseline, with new runs. This needs no code.

### Why the Bonferroni correction

It is one line to explain, it is valid for each relation between the candidates, and it needs only a different point of the normal distribution. The Go standard library has the function for that point (`math.Erfinv`), so it needs no dependency. It is careful when the candidates are almost the same, which is the usual case in a prompt search. A method that is less careful needs the results of all candidates together, and that is a different command.

### What must be done before the code

- The interval of [ADR 0011](0011-the-interval-method.md) has its tests for the level of 95% only. Part 2 of the interval and the rule for `not different` use the same point of the normal distribution. A simulation test must show that C1 holds for the levels of 99.5% (10 candidates) and 99.75% (20 candidates): the rate of false alarms for the group of candidates must be not more than 6.0%.
- A test for sequential looks is a different method (a test that is valid at each look). It is not proposed here.

## Consequences

- Today, agentab has no protection against many comparisons. The limits in `docs/design.md` say this, and the README must say it for the `compare` command.
- With the option, a search over many candidates needs more tasks: the interval for 20 candidates is about 1.5 times as wide as the interval for one (the points of the normal distribution are 3.02 and 1.96).
- If the owner rejects the option, the answer to open question 14 is the documents only (items 3 and 4).
