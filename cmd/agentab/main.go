// Command agentab compares two versions of an AI agent on the same tasks.
package main

import (
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strconv"
	"strings"

	"github.com/txabman42/agentab/internal/compare"
	"github.com/txabman42/agentab/internal/input"
	"github.com/txabman42/agentab/internal/noise"
	"github.com/txabman42/agentab/internal/report"
)

// version is the version of a release. The release build sets it. It is empty in
// each other build.
var version string

// Exit codes of the command. docs/design.md gives the full list.
const (
	exitOK       = 0 // better, not different, or a report of the noise command
	exitWorse    = 1
	exitNotKnown = 2
	exitError    = 3
)

const usage = `agentab compares two versions of an AI agent on the same tasks.

Usage:
  agentab compare --baseline FILE... --candidate FILE... [--control FILE...]
                  [--margin POINTS] [--format text|json]
                     Compare the candidate with the baseline on the tasks that
                     the two share, and give a verdict: better, worse,
                     not different, or not known. Each file is one execution of
                     the eval, so more files are more runs for each task.
                     --control   new runs of the baseline, made at the same time
                                 as the runs of the candidate. The verdict then
                                 comes from the candidate against the control.
                     --margin    the smallest difference that is important to
                                 you, in points (3 is 3 points). Without it, the
                                 verdict "not different" is not possible.
                     Exit code: 0 for better or not different, 1 for worse,
                     2 for not known, 3 for an error.
  agentab noise FILE... [--format text|json]
                     Report the noise of one version: how much its results
                     change with no change of the version. Give the result
                     files of two executions or more of one version, or one
                     file with two runs or more for each task.
  agentab version    Print the version. The option --version does the same.
  agentab help       Print this text.
`

const noiseUsage = "Usage: agentab noise FILE... [--format text|json]\n"

const compareUsage = "Usage: agentab compare --baseline FILE... --candidate FILE... [--control FILE...] [--margin POINTS] [--format text|json]\n"

// programError is the message for an error of the program: the fault, and the
// place in the code where it occurred.
const programError = `agentab: an error of the program: %s
This is a fault of agentab. It is not a fault of your input. There is no report and no verdict.
Please report it at https://github.com/txabman42/agentab/issues with the command and the text below.

%s`

// place returns a stack with the name of each file and without its folder. A build
// without -trimpath (go install, for example) has the folders of the machine of the
// user in the stack, and the message asks the user to post the text. The line before
// a file has the package and the function, so the place can still be found.
func place(stack []byte) string {
	lines := strings.Split(string(stack), "\n")
	for i, line := range lines {
		if file, ok := strings.CutPrefix(line, "\t"); ok {
			lines[i] = "\t" + file[strings.LastIndexAny(file, `/\`)+1:]
		}
	}
	return strings.Join(lines, "\n")
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes the command and returns the exit code.
// It does not call os.Exit, so tests can call it.
func run(args []string, stdout, stderr io.Writer) (code int) {
	// Without this, Go ends the program with exit code 2 after an error of the
	// program, and 2 is the code of "not known" (docs/adr/0023-an-error-of-the-program.md).
	defer func() {
		if fault := recover(); fault != nil {
			// The text of a fault can have text from a file in it, so it is made
			// printable. The stack has no text from a file.
			_, _ = fmt.Fprintf(stderr, programError, report.Printable(fmt.Sprint(fault)), place(debug.Stack()))
			code = exitError
		}
	}()
	if len(args) > 0 && args[0] == "noise" {
		return runNoise(args[1:], stdout, stderr)
	}
	if len(args) > 0 && args[0] == "compare" {
		return runCompare(args[1:], stdout, stderr)
	}
	if len(args) == 1 {
		switch args[0] {
		case "version", "--version":
			info, _ := debug.ReadBuildInfo()
			_, _ = fmt.Fprintln(stdout, "agentab", versionText(version, info))
			return exitOK
		case "help", "-h", "--help":
			_, _ = fmt.Fprint(stdout, usage)
			return exitOK
		}
	}
	_, _ = fmt.Fprint(stderr, usage)
	return exitError
}

// versionText returns the version to show: the version that the release build
// set, or the version of the module that "go install" recorded in the binary, or
// "dev". info is nil when the binary has no build information.
func versionText(set string, info *debug.BuildInfo) string {
	switch {
	case set != "":
		return set
	case info != nil && info.Main.Version != "" && info.Main.Version != "(devel)":
		return info.Main.Version
	}
	return "dev"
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

// compareOptions are the arguments of the compare command.
type compareOptions struct {
	baseline, candidate, control []string
	margin                       float64 // in the unit of the score. 0: no margin
	format                       string
}

// runCompare executes the compare command and returns the exit code.
func runCompare(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		_, _ = fmt.Fprint(stdout, usage)
		return exitOK
	}
	fail := func(err error) int {
		_, _ = fmt.Fprintf(stderr, "agentab compare: %s\n", report.Printable(err.Error()))
		return exitError
	}
	opts, err := compareArgs(args)
	if err != nil {
		code := fail(err)
		_, _ = fmt.Fprint(stderr, compareUsage)
		return code
	}
	baseline, err := input.ReadFiles(opts.baseline)
	if err != nil {
		return fail(fmt.Errorf("the baseline: %w", err))
	}
	candidate, err := input.ReadFiles(opts.candidate)
	if err != nil {
		return fail(fmt.Errorf("the candidate: %w", err))
	}
	var control *input.Results
	if len(opts.control) > 0 {
		results, err := input.ReadFiles(opts.control)
		if err != nil {
			return fail(fmt.Errorf("the control: %w", err))
		}
		control = &results
	}
	rep, err := compare.New(baseline, candidate, control, compare.Options{Margin: opts.margin})
	if err != nil {
		// A warning can give the cause of the error, for example a runner that stopped.
		sides := []*input.Results{&baseline, &candidate, control}
		for _, side := range sides {
			if side == nil {
				continue
			}
			for _, warning := range side.Warnings {
				_, _ = fmt.Fprintf(stderr, "agentab compare: warning: %s\n", report.Printable(warning))
			}
		}
		return fail(err)
	}
	write := report.CompareText
	if opts.format == "json" {
		write = report.CompareJSON
	}
	if err := write(stdout, rep); err != nil {
		_, _ = fmt.Fprintf(stderr, "agentab compare: cannot write the report: %v\n", err)
		return exitError
	}
	switch rep.Verdict {
	case compare.Worse:
		return exitWorse
	case compare.NotKnown:
		return exitNotKnown
	}
	return exitOK
}

// compareArgs reads the arguments of the compare command. The files of a side
// are the arguments after its option, up to the next option.
func compareArgs(args []string) (compareOptions, error) {
	opts := compareOptions{format: "text"}
	var files *[]string // the list that gets the next file
	control := false    // the option --control was given
	margin := false     // the option --margin was given
	for i := 0; i < len(args); i++ {
		arg := args[i]
		name, value, hasValue := strings.Cut(arg, "=")
		// one returns the value of an option that has one value.
		one := func(what string) (string, error) {
			if hasValue {
				return value, nil
			}
			i++
			if i == len(args) {
				return "", fmt.Errorf("the option %s needs a value: %s", name, what)
			}
			return args[i], nil
		}
		switch {
		case name == "--baseline" || name == "--candidate" || name == "--control":
			files = map[string]*[]string{"--baseline": &opts.baseline, "--candidate": &opts.candidate, "--control": &opts.control}[name]
			control = control || name == "--control"
			if hasValue {
				*files = append(*files, value)
			}
		case name == "--format":
			text, err := one("text or json")
			if err != nil {
				return opts, err
			}
			if text != "text" && text != "json" {
				return opts, fmt.Errorf("the format %q is not known. Use --format text or --format json", text)
			}
			opts.format = text
			files = nil
		case name == "--margin":
			text, err := one("a number of points, for example 3")
			if err != nil {
				return opts, err
			}
			points, err := strconv.ParseFloat(text, 64)
			// The condition is written so that it is also false for a value that is not a number.
			if err != nil || !plainNumber(text) || !(points >= 0.1 && points <= 100) {
				return opts, fmt.Errorf("the margin %q is not a number of points from 0.1 to 100, written with digits "+
					"and not more than one decimal place. For a margin of 3 points, use --margin 3", text)
			}
			if margin {
				return opts, fmt.Errorf("the option --margin was given two times. The margin can change the verdict, " +
					"so agentab does not select one. Give --margin one time")
			}
			margin = true
			opts.margin = points / 100
			files = nil
		case strings.HasPrefix(arg, "-") && arg != "-":
			return opts, fmt.Errorf("the option %s is not known", arg)
		case files == nil:
			return opts, fmt.Errorf("the file %s has no option before it. Give each file after --baseline, --candidate, or --control", arg)
		default:
			*files = append(*files, arg)
		}
	}
	switch {
	case len(opts.baseline) == 0:
		return opts, fmt.Errorf("no file of the baseline was given. Use --baseline FILE")
	case len(opts.candidate) == 0:
		return opts, fmt.Errorf("no file of the candidate was given. Use --candidate FILE")
	case control && len(opts.control) == 0:
		// Without this error, a script with an empty list of control files gets the
		// verdict of a different comparison: the candidate against the baseline.
		return opts, fmt.Errorf("the option --control has no file. Give the files of the control, or remove the option")
	}
	return opts, nil
}

// plainNumber reports if text is a number in the form that the report can show
// exactly: digits, and optionally a point and one digit. The number parser of Go
// also accepts forms such as 1e-300 and 0x1p3.
func plainNumber(text string) bool {
	whole, part, point := strings.Cut(text, ".")
	if whole == "" || (point && len(part) != 1) {
		return false
	}
	for _, r := range whole + part {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
