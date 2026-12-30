package main

import (
	"bytes"
	"path/filepath"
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
