package main

import (
	"bytes"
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
