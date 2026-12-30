# Security

## Report a problem

Do not open a public issue for a security problem. Use the private report form of GitHub: open the tab "Security" of the repository, and select "Report a vulnerability". Only the maintainers see the report.

Give the version (`agentab --version`), the command, and a file that shows the problem, or a script that makes such a file.

A fix is made for the latest release only.

## What agentab does with a file

agentab reads the result files that you name on the command line, and it writes a report to the standard output. These facts set what a security problem can be:

- It reads a file as data. It does not run a part of a file, and it does not start a different program.
- It makes no network connection.
- It writes no file.
- It needs no special permission.

A result file can come from a source that you do not trust, for example the log of an eval that a different team ran. These are security problems of agentab:

- A file that makes agentab use much more memory than the size of the file, or run with no end. The readers have two limits against this: the length of a line of a plain file, and the number of runs that a log says are not in it.
- A file that makes agentab write control characters to a terminal. agentab makes each text from a file printable before it shows the text.
- A file that makes agentab stop with an error of the program.

A wrong verdict is not a security problem. It is the most important type of report: use the issue form "A wrong verdict".

## The scripts in `validation/`

The scripts in `validation/` download public results of benchmarks with `curl` and read them with `python3 -I`. They are for the checks of the project. They are not a part of the tool, and the binary does not use them. Run them only if you accept the download.
