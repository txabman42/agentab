package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"unicode"

	"github.com/txabman42/agentab/internal/compare"
	"github.com/txabman42/agentab/internal/input"
)

// The text of a result file (the version, the agent, the name of a file) goes to the
// output of the compare command. It must not control the terminal, and a program must
// still read the same text from the JSON.
func TestCompareOutputHasNoControlCharacters(t *testing.T) {
	side := func(version string) compare.Side {
		return compare.Side{Agent: "refund\x1b[31m", Version: version, Files: []input.FileInfo{{Name: "runs\U000e0001.jsonl"}}}
	}
	control := side("v1\r")
	report := compare.Report{
		Verdict:    compare.NotKnown,
		Cause:      compare.CauseSameRuns,
		SameRunsAs: "baseline",
		Baseline:   side("v1\u009b31m\\"),
		Candidate:  side("v2\x07\nfake line"),
		Control:    &control,
		Warnings:   []string{"a note\u202e"},
	}
	t.Run("text", func(t *testing.T) {
		var out bytes.Buffer
		if err := CompareText(&out, report); err != nil {
			t.Fatal(err)
		}
		for _, wantNot := range []string{"\x1b", "\r", "\x07", "\u009b", "\u202e", "\U000e0001", "\nfake"} {
			if strings.Contains(out.String(), wantNot) {
				t.Errorf("the text contains %q:\n%q", wantNot, out.String())
			}
		}
	})
	t.Run("JSON", func(t *testing.T) {
		var out bytes.Buffer
		if err := CompareJSON(&out, report); err != nil {
			t.Fatal(err)
		}
		for _, r := range out.String() {
			if r != '\n' && !unicode.IsPrint(r) {
				t.Errorf("the JSON output has the character %U, which is not printable:\n%q", r, out.String())
			}
		}
		type sideJSON struct {
			Agent   string `json:"agent"`
			Version string `json:"version"`
			Files   []struct {
				Name string `json:"name"`
			} `json:"files"`
		}
		var got struct {
			Baseline  sideJSON `json:"baseline"`
			Candidate sideJSON `json:"candidate"`
			Control   sideJSON `json:"control"`
			Warnings  []string `json:"warnings"`
		}
		if err := json.Unmarshal(out.Bytes(), &got); err != nil {
			t.Fatalf("the output is not JSON: %v\n%s", err, out.String())
		}
		if got.Baseline.Version != report.Baseline.Version || got.Candidate.Version != report.Candidate.Version ||
			got.Control.Version != control.Version || got.Baseline.Agent != report.Baseline.Agent ||
			len(got.Baseline.Files) != 1 || got.Baseline.Files[0].Name != report.Baseline.Files[0].Name ||
			len(got.Warnings) != 1 || got.Warnings[0] != report.Warnings[0] {
			t.Errorf("a program reads %+v from the JSON, want the text of the report", got)
		}
	})
}

// An end of the interval that is not 0 must not print as 0.0: with the verdict
// better, "0.0 to +12.8" reads as an interval that holds 0.
func TestSignedShowsTheSideOfASmallNumber(t *testing.T) {
	tests := []struct {
		name string
		x    float64
		want string
	}{
		{name: "zero has no sign", x: 0, want: "0.0"},
		{name: "one decimal place is sufficient", x: 0.128, want: "+12.8"},
		{name: "a negative number", x: -0.0349, want: "-3.5"},
		{name: "0.0421 points", x: 0.000421, want: "+0.04"},
		{name: "0.0049 points below 0", x: -0.000049, want: "-0.005"},
		{name: "too small for three decimal places", x: 1e-9, want: "+0.000"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := signed(tt.x); got != tt.want {
				t.Errorf("signed(%v) = %q, want %q", tt.x, got, tt.want)
			}
		})
	}
}
