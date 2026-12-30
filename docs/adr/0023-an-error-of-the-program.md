# ADR 0023: An error of the program gives exit code 3

Status: accepted (2026-12-29). The owner of the project took this change at the gate of the milestone that made the proof on real data. The owner accepted the words of the message on 2026-12-30.

## Context

The exit code of `agentab compare` is its answer to a program ([ADR 0017](0017-the-interface-of-the-compare-command.md)): 0 for `better` or `not different`, 1 for `worse`, 2 for `not known`, and 3 for an error.

Go ends a program with exit code 2 when a fault of the program (a panic) is not caught. So a fault of agentab had the exit code of `not known`. A CI job that reads the exit code then says "the data are not sufficient, get more runs" when the true message is "agentab has a fault".

A review found one such input: a task with about two million runs stopped the command with a fault. That case is corrected, with a test. A next input of this kind is possible.

## Decision

1. **The command catches a fault of the program and gives exit code 3.** The function that runs the command has a `recover`. It applies to each command: `compare`, `noise`, `version`, and `help`.
2. **The message goes to the standard error output:**

   ```
   agentab: an error of the program: <the fault>
   This is a fault of agentab. It is not a fault of your input. There is no report and no verdict.
   Please report it at https://github.com/txabman42/agentab/issues with the command and the text below.

   <the place in the code where the fault occurred>
   ```

   The text of the fault is made printable before it is shown, as each text from a file is. No fault of the code has text from a file in it today. This rule makes that true for a fault that a later change adds.

3. **The exit code 3 stays one code for all errors:** wrong usage, input that cannot be read, input that is not a comparison, and an error of the program. A program that reads the exit code must do the same thing for each of them: stop, and give the message to a person. The message says which one it is.

## Limits

- **Go cannot catch each fault.** A fault of the Go runtime that is not a panic ends the program at once with exit code 2: no memory left, a stack that is too deep, or all parts of the program blocked. The limits of the plain format ([ADR 0004](0004-the-plain-format.md)) guard against the known ways to use all memory. For such a fault the standard output is empty, because agentab writes its report in one piece at its end. A report of `not known` always has text on the standard output. So a CI job that must be sure can check the two: exit code 2, and a report on the standard output. The JSON output has the verdict as a field.
- **A program that a signal stops** has no exit code of agentab. A shell shows 128 plus the number of the signal.
- The `recover` applies to the one line of execution that the command has. The command starts no second one today. If it gets one, that code needs its own `recover`.

## Evidence

`TestAnErrorOfTheProgramGivesExitCode3` in `cmd/agentab`: the test gives the command an output that has a fault in each write. For `compare` (text and JSON), `noise`, and `version`, the exit code is 3, and the standard error output has the fault, the sentence that it is not a fault of the input, the address for the report, and the place in the code. Before the change, the fault ended the test program.

`TestAnErrorOfTheProgramIsPrintable`: a fault whose text has an escape character gives a message with no control character. `TestAnErrorOfTheProgramShowsNoFolder` and `TestPlace`: the message gives each file without its folder, for a file of the module cache of a user, a file of a build with `-trimpath`, and a file on Windows.

## Consequences

- The address of the project is now in the code. It comes from the module path. If the path of the release is different, the address changes with it.
- The message shows names of functions and files of agentab. It gives each file without its folder. The reason: the message asks the user to post the text, and a build without `-trimpath` (a build with `go install`, for example) has the folders of the machine of the user in each path. The line before a file has the package and the function, so the place can still be found.
