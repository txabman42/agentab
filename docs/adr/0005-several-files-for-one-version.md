# ADR 0005: Several files for one version

Status: proposed (2026-12-28)

## Context

Most runners write one file for each execution, so a user gives agentab more than one file for one version. This makes new mistakes possible: the same file two times, files of different evals, files of different versions. The command must also know the format of each file. This record answers open question 13 of `docs/design.md` for one version, and a part of question 11.

## Decision

**The format comes from the content of the file.** There is no option for it. agentab looks at the names of the fields of the first JSON object: `task`, `score`, `lost`, or `run` mean the plain format, and `eval` or `samples` mean a JSON log of Inspect AI. A file of an unknown format is an error that names the formats that agentab reads. A zip archive is an error that names the command that converts a `.eval` log.

**Files of different formats can be given together.** Each file is read with its own reader. The runs are what counts, not the format.

**The same file two times is an error.** agentab compares the files, not the spelling of the paths. Two different files with the same bytes are not an error, because two executions can give the same lines. agentab counts them as different runs and gives a warning that names the two files.

**A task that is not in all files is not used.** A file "has" a task when it has a run of it, lost runs included. agentab counts the tasks that are not in all files and shows the count. Files with no shared task are an error.

**More than one `version` in the files is an error.** The same is true for `agent`. The message names each value and a file that has it. A run with no `version` or no `agent` is not checked.

## Consequences

- A user who copies a result file and gives the two copies gets a warning, not an error. The numbers of the noise are then too low, and the warning says what to do.
- When a runner does not write a task into a file (for example after a crash), the task is not used. To keep the task, write a line with `"lost": true` for it.
- agentab cannot see that two files are from different versions when the files give no `version`.
