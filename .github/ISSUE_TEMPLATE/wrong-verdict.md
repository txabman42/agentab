---
name: A wrong verdict
about: agentab said "better", "worse", or "not different", and you think that this is wrong
title: "Wrong verdict: "
labels: wrong verdict
---

<!--
A report of a wrong verdict is the most valuable report for this project.
Each report becomes a permanent test, with your data if you permit it.

Remove private data before you attach a file. agentab uses only the fields
"task", "score", "lost", "run", "agent", and "version". You can replace each
task identifier with a number: the verdict does not change.
-->

## The command and the output

The version (`agentab --version`):

The command:

```
agentab compare ...
```

The text output:

```
```

The JSON output (the same command with `--format json`):

```json
```

## Why the verdict is wrong

What do you know about the two versions? For example: they are the same version, a larger eval gave a different answer, or the scores have an error.

## The data

One of these two:

- [ ] The result files are attached (or a link to them).
- [ ] I cannot share the files. A script that makes data of the same shape is attached. The shape is: the number of tasks, the number of runs for each task, the kind of score (pass and fail, or a number from 0 to 1), how many tasks change between the versions and by how much, and the number of lost runs.

## Permission

- [ ] The project can use the attached data, or the data of the script, as a test in the repository.
