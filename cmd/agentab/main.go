// Command agentab compares two versions of an AI agent on the same tasks.
package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/txabman42/agentab/internal/input"
	"github.com/txabman42/agentab/internal/noise"
	"github.com/txabman42/agentab/internal/report"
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
  agentab noise FILE... [--format text|json]
                     Report the noise of one version: how much its results
                     change with no change of the version. Give the result
                     files of two executions or more of one version, or one
                     file with two runs or more for each task.
  agentab version    Print the version.
  agentab help       Print this text.

The compare command is not available in this version. See README.md for the status.
`

const noiseUsage = "Usage: agentab noise FILE... [--format text|json]\n"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes the command and returns the exit code.
// It does not call os.Exit, so tests can call it.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "noise" {
		return runNoise(args[1:], stdout, stderr)
	}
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

// runNoise executes the noise command and returns the exit code.
func runNoise(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		_, _ = fmt.Fprint(stdout, usage)
		return exitOK
	}
	files, format, err := noiseArgs(args)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "agentab noise: %s\n%s", report.Printable(err.Error()), noiseUsage)
		return exitError
	}
	results, err := input.ReadFiles(files)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "agentab noise: %s\n", report.Printable(err.Error()))
		return exitError
	}
	rep, err := noise.New(results)
	if err != nil {
		// A warning can give the cause of the error, for example a runner that stopped.
		for _, warning := range results.Warnings {
			_, _ = fmt.Fprintf(stderr, "agentab noise: warning: %s\n", report.Printable(warning))
		}
		_, _ = fmt.Fprintf(stderr, "agentab noise: %s\n", report.Printable(err.Error()))
		return exitError
	}
	write := report.NoiseText
	if format == "json" {
		write = report.NoiseJSON
	}
	if err := write(stdout, rep); err != nil {
		_, _ = fmt.Fprintf(stderr, "agentab noise: cannot write the report: %v\n", err)
		return exitError
	}
	return exitOK
}

// noiseArgs reads the arguments of the noise command: the files and the format.
// The option can be before, between, or after the files.
func noiseArgs(args []string) (files []string, format string, err error) {
	format = "text"
	for i := 0; i < len(args); i++ {
		arg := args[i]
		name, value, hasValue := strings.Cut(arg, "=")
		switch {
		case arg == "--":
			files = append(files, args[i+1:]...)
			i = len(args)
		case name == "--format" || name == "-format":
			if !hasValue {
				i++
				if i == len(args) {
					return nil, "", fmt.Errorf("the option %s needs a value: text or json", name)
				}
				value = args[i]
			}
			if value != "text" && value != "json" {
				return nil, "", fmt.Errorf("the format %q is not known. Use --format text or --format json", value)
			}
			format = value
		case strings.HasPrefix(arg, "-") && arg != "-":
			return nil, "", fmt.Errorf("the option %s is not known", arg)
		default:
			files = append(files, arg)
		}
	}
	if len(files) == 0 {
		return nil, "", fmt.Errorf("no file was given")
	}
	return files, format, nil
}
