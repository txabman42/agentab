// Command agentab compares two versions of an AI agent on the same tasks.
package main

import (
	"fmt"
	"io"
	"os"
)

// version is the release version. The release build sets it.
var version = "dev"

// Exit codes of the command. docs/design.md gives the full list.
const (
	exitOK    = 0
	exitError = 3
)

const usage = `agentab compares two versions of an AI agent on the same tasks.

Usage:
  agentab version    Print the version.
  agentab help       Print this text.

No comparison command is available in this version. See README.md for the status.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes the command and returns the exit code.
// It does not call os.Exit, so tests can call it.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 {
		switch args[0] {
		case "version":
			_, _ = fmt.Fprintln(stdout, "agentab", version)
			return exitOK
		case "help", "-h", "--help":
			_, _ = fmt.Fprint(stdout, usage)
			return exitOK
		}
	}
	_, _ = fmt.Fprint(stderr, usage)
	return exitError
}
