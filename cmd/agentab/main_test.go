package main

import (
	"bytes"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{name: "version", args: []string{"version"}, wantCode: exitOK, wantStdout: "agentab dev\n"},
		{name: "version option", args: []string{"--version"}, wantCode: exitOK, wantStdout: "agentab dev\n"},
		{name: "version option with one more argument", args: []string{"--version", "more"}, wantCode: exitError, wantStderr: "Usage:"},
		{name: "help", args: []string{"help"}, wantCode: exitOK, wantStdout: "Usage:"},
		{name: "help option", args: []string{"--help"}, wantCode: exitOK, wantStdout: "Usage:"},
		{name: "help option of the noise command", args: []string{"noise", "--help"}, wantCode: exitOK, wantStdout: "agentab noise FILE"},
		{name: "short help option of the noise command", args: []string{"noise", "-h"}, wantCode: exitOK, wantStdout: "agentab noise FILE"},
		{name: "no arguments", args: nil, wantCode: exitError, wantStderr: "Usage:"},
		{name: "unknown command", args: []string{"nothing"}, wantCode: exitError, wantStderr: "Usage:"},
		{name: "too many arguments", args: []string{"version", "more"}, wantCode: exitError, wantStderr: "Usage:"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tt.args, &stdout, &stderr)
			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d", code, tt.wantCode)
			}
			checkStream(t, "stdout", stdout.String(), tt.wantStdout)
			checkStream(t, "stderr", stderr.String(), tt.wantStderr)
		})
	}
}

// The version comes from the release build, or from "go install" with a version.
// A test binary has none of the two, so TestRun shows "dev".
func TestVersionText(t *testing.T) {
	module := func(version string) *debug.BuildInfo {
		return &debug.BuildInfo{Main: debug.Module{Path: "github.com/txabman42/agentab", Version: version}}
	}
	tests := []struct {
		name string
		set  string           // the version that a release build sets
		info *debug.BuildInfo // what the Go tool recorded in the binary
		want string
	}{
		{name: "a release build", set: "v1.2.3", info: module("(devel)"), want: "v1.2.3"},
		{name: "a release build wins over the module version", set: "v1.2.3", info: module("v9.9.9"), want: "v1.2.3"},
		{name: "go install with a version", info: module("v1.2.3"), want: "v1.2.3"},
		{name: "go install of a commit with no tag", info: module("v0.0.0-20261230101500-00b5b0f0a1b2"), want: "v0.0.0-20261230101500-00b5b0f0a1b2"},
		{name: "a build with no version of the module", info: module("(devel)"), want: "dev"},
		{name: "an empty version of the module", info: module(""), want: "dev"},
		{name: "no build information", info: nil, want: "dev"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := versionText(tt.set, tt.info); got != tt.want {
				t.Errorf("versionText = %q, want %q", got, tt.want)
			}
		})
	}
}

// checkStream fails the test if got does not contain want.
// An empty want means that the stream must be empty.
func checkStream(t *testing.T, name, got, want string) {
	t.Helper()
	if want == "" {
		if got != "" {
			t.Errorf("%s = %q, want it empty", name, got)
		}
		return
	}
	if !strings.Contains(got, want) {
		t.Errorf("%s = %q, want it to contain %q", name, got, want)
	}
}

// brokenWriter is an output with a fault: each write stops the program with a panic.
type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { panic("the test broke the output") }

// controlWriter is an output with a fault whose text has control characters, as a text
// from a file can have.
type controlWriter struct{}

func (controlWriter) Write([]byte) (int, error) { panic("a fault with \x1b[2J in its text") }

// The text of a fault is made printable, as each text from a file is, so that it
// cannot send control characters to a terminal.
func TestAnErrorOfTheProgramIsPrintable(t *testing.T) {
	var stderr bytes.Buffer
	if code := run([]string{"version"}, controlWriter{}, &stderr); code != exitError {
		t.Errorf("exit code = %d, want %d", code, exitError)
	}
	if strings.ContainsRune(stderr.String(), '\x1b') {
		t.Errorf("stderr = %q, want no control character", stderr.String())
	}
	if want := `agentab: an error of the program: a fault with \x1b[2J in its text`; !strings.Contains(stderr.String(), want) {
		t.Errorf("stderr = %q, want it to contain %q", stderr.String(), want)
	}
}

// The message for an error of the program asks the user to post its text. A build
// without -trimpath (go install, for example) has the folders of the machine of the
// user in the stack, so the message gives each file without its folder.
func TestAnErrorOfTheProgramShowsNoFolder(t *testing.T) {
	var stderr bytes.Buffer
	if code := run([]string{"version"}, brokenWriter{}, &stderr); code != exitError {
		t.Errorf("exit code = %d, want %d", code, exitError)
	}
	for _, line := range strings.Split(stderr.String(), "\n") {
		if strings.HasPrefix(line, "\t") && strings.ContainsAny(line, `/\`) {
			t.Errorf("the line %q has a folder", line)
		}
	}
	// The name of the file and the line stay, so that the place can be found.
	if want := "\tmain_test.go:"; !strings.Contains(stderr.String(), want) {
		t.Errorf("stderr = %q, want it to contain %q", stderr.String(), want)
	}
}

func TestPlace(t *testing.T) {
	tests := []struct {
		name  string
		stack string
		want  string
	}{
		{
			name:  "a file in the module cache of a user",
			stack: "main.run.func1()\n\t/Users/someone/go/pkg/mod/github.com/txabman42/agentab@v0.1.0/cmd/agentab/main.go:81 +0x64\n",
			want:  "main.run.func1()\n\tmain.go:81 +0x64\n",
		},
		{
			name:  "a file of a build with -trimpath",
			stack: "runtime/debug.Stack()\n\truntime/debug/stack.go:26 +0x64\n",
			want:  "runtime/debug.Stack()\n\tstack.go:26 +0x64\n",
		},
		{
			name:  "a file on Windows",
			stack: "main.run.func1()\n\tC:\\Users\\someone\\agentab\\cmd\\agentab\\main.go:81 +0x64\n",
			want:  "main.run.func1()\n\tmain.go:81 +0x64\n",
		},
		{
			name:  "lines that are not files do not change",
			stack: "goroutine 1 [running]:\ngithub.com/txabman42/agentab/internal/compare.Compare(...)\ncreated by testing.(*T).Run in goroutine 1\n",
			want:  "goroutine 1 [running]:\ngithub.com/txabman42/agentab/internal/compare.Compare(...)\ncreated by testing.(*T).Run in goroutine 1\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := place([]byte(tt.stack)); got != tt.want {
				t.Errorf("place(%q) = %q, want %q", tt.stack, got, tt.want)
			}
		})
	}
}

// An error of the program must not look like a verdict. Without a recover, Go ends the
// program with exit code 2 after a panic, and 2 is the code of "not known"
// (docs/adr/0023-an-error-of-the-program.md).
func TestAnErrorOfTheProgramGivesExitCode3(t *testing.T) {
	compareFiles := []string{"--baseline", "base1.jsonl", "base2.jsonl", "--candidate", "cand1.jsonl", "cand2.jsonl"}
	tests := []struct {
		name string
		dir  string // a folder in testdata
		args []string
	}{
		{name: "compare with the verdict not known", dir: "compare/not-known", args: append([]string{"compare", "--margin", "20"}, compareFiles...)},
		{name: "compare with the verdict better", dir: "compare/better", args: append([]string{"compare", "--format", "json"}, compareFiles...)},
		{name: "noise", dir: "noise/normal", args: []string{"noise", "run1.jsonl", "run2.jsonl"}},
		{name: "version", dir: "noise/normal", args: []string{"version"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(filepath.Join("testdata", tt.dir))
			// The files are correct: with an output that works, the command gives a report.
			var stdout, stderr bytes.Buffer
			if code := run(tt.args, &stdout, &stderr); code == exitError || stdout.Len() == 0 {
				t.Fatalf("with an output that works: exit code = %d, stdout = %q, stderr = %q, want a report", code, stdout.String(), stderr.String())
			}
			stderr.Reset()
			code := run(tt.args, brokenWriter{}, &stderr)
			if code != exitError {
				t.Errorf("exit code = %d, want %d", code, exitError)
			}
			for _, want := range []string{"agentab: an error of the program: the test broke the output", "It is not a fault of your input", "https://github.com/txabman42/agentab/issues", "goroutine "} {
				if !strings.Contains(stderr.String(), want) {
					t.Errorf("stderr = %q, want it to contain %q", stderr.String(), want)
				}
			}
		})
	}
}
