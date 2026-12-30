// Package agentab has no code at the root of the module. This file tests the README
// and the pages of docs/ that have its details: each output that a page shows, and
// each number that it gives, agrees with a recorded output of the repository. The
// scripts of validation/ compare each recorded output with the output of the binary or
// of the tests (make validate and make prove), so a number of a page cannot change,
// and cannot stay after its source changed, without a test that fails.
package agentab

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/txabman42/agentab/internal/input"
)

// pages are the documents that this file tests. The README is short, and it sends a
// reader to the three pages of docs/ for the details.
var pages = []string{"README.md", "docs/guide.md", "docs/limits.md", "docs/evidence.md"}

// readmeExamples is the recorded output of the commands that the pages show.
// validation/tau2/readme.sh makes it from the public results.
const readmeExamples = "validation/tau2/readme_output.txt"

// block is one fenced block of a page.
type block struct {
	line  int      // the number of the first line of the content
	mark  string   // the name in the mark before the block, or ""
	lines []string // the content
}

var markPattern = regexp.MustCompile(`^<!-- recorded output: (.+) -->$`)

// pageBlocks returns the fenced blocks of a page, and the page without them.
func pageBlocks(t *testing.T, page string) (blocks []block, prose []string) {
	t.Helper()
	data, err := os.ReadFile(page)
	if err != nil {
		t.Fatal(err)
	}
	var current *block
	mark := ""
	for i, line := range strings.Split(string(data), "\n") {
		fence := strings.HasPrefix(strings.TrimSpace(line), "```")
		switch {
		case fence && current == nil:
			current = &block{line: i + 2, mark: mark}
			mark = ""
		case fence:
			blocks = append(blocks, *current)
			current = nil
		case current != nil:
			current.lines = append(current.lines, line)
		default:
			if m := markPattern.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
				mark = m[1]
			} else if strings.TrimSpace(line) != "" {
				mark = ""
			}
			prose = append(prose, line)
		}
	}
	if current != nil {
		t.Fatalf("%s: a fenced block has no end", page)
	}
	return blocks, prose
}

// example is one part of the recorded output: the command and what agentab printed.
type example struct {
	command string
	output  []string
}

// recordedExamples reads the parts of the recorded output. A part starts with a
// line "== NAME" and a line "$ COMMAND", and it ends with a line "exit code N".
func recordedExamples(t *testing.T) map[string]example {
	t.Helper()
	data, err := os.ReadFile(readmeExamples)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]example{}
	lines := strings.Split(string(data), "\n")
	for i := 0; i < len(lines); i++ {
		name, ok := strings.CutPrefix(lines[i], "== ")
		if !ok {
			continue
		}
		e := example{command: strings.TrimPrefix(lines[i+1], "$ ")}
		for i += 2; !strings.HasPrefix(lines[i], "exit code "); i++ {
			e.output = append(e.output, lines[i])
		}
		out[name] = e
	}
	return out
}

// options returns the command of agentab and its options that are not files.
func options(command string) []string {
	fields := strings.Fields(command)
	var out []string
	for i, f := range fields {
		switch {
		case i == 1:
			out = append(out, f) // compare or noise
		case (f == "--margin" || f == "--format") && i+1 < len(fields):
			out = append(out, f+" "+fields[i+1])
		case strings.HasPrefix(f, "--"):
			out = append(out, f)
		}
	}
	slices.Sort(out)
	return out
}

// trim removes the empty lines at the end.
func trim(lines []string) []string {
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// Each block of a page that shows a command of agentab is the recorded output of that
// command. A line "  ..." in the block stands for lines that the block leaves out.
// Each recorded command is shown in a page, and the first one is shown in the README.
func TestReadmeOutputs(t *testing.T) {
	recorded := recordedExamples(t)
	used := map[string]bool{}
	for _, page := range pages {
		blocks, _ := pageBlocks(t, page)
		checkOutputs(t, page, blocks, recorded, used)
		if page == "README.md" && !used["compare"] {
			t.Errorf("README.md does not show the part %q of %s", "compare", readmeExamples)
		}
	}
	for name := range recorded {
		if !used[name] {
			t.Errorf("%s: no page shows the part %q. Remove it from the script, or show it", readmeExamples, name)
		}
	}
}

// checkOutputs compares the blocks of one page with the recorded outputs, and it
// records in used each part that the page shows.
func checkOutputs(t *testing.T, page string, blocks []block, recorded map[string]example, used map[string]bool) {
	t.Helper()
	for _, b := range blocks {
		if len(b.lines) == 0 || !strings.HasPrefix(b.lines[0], "$ agentab ") {
			if b.mark != "" {
				t.Errorf("%s, line %d: the block has the mark %q and does not start with a command of agentab", page, b.line, b.mark)
			}
			continue
		}
		e, ok := recorded[b.mark]
		if !ok {
			t.Errorf("%s, line %d: the block shows a command of agentab, and the line before it does not name a part of %s (mark %q)",
				page, b.line, readmeExamples, b.mark)
			continue
		}
		used[b.mark] = true
		// The command can continue on the next lines.
		command, rest := strings.TrimPrefix(b.lines[0], "$ "), b.lines[1:]
		for strings.HasSuffix(command, `\`) && len(rest) > 0 {
			command, rest = strings.TrimSuffix(command, `\`)+" "+rest[0], rest[1:]
		}
		if got, want := options(command), options("agentab "+strings.TrimPrefix(e.command, "agentab ")); !slices.Equal(got, want) {
			t.Errorf("%s, line %d: the command has %v, and the recorded command has %v", page, b.line, got, want)
		}
		want, at := trim(e.output), 0
		shown := trim(rest)
		for i := 0; i < len(shown); i++ {
			if shown[i] == "  ..." {
				// Go to the place of the next line that the block shows.
				if i+1 == len(shown) {
					at = len(want)
					break
				}
				next := slices.Index(want[at:], shown[i+1])
				if next < 0 {
					t.Errorf("%s, line %d: the line %q is not in the recorded output after the lines before it", page, b.line+i+2, shown[i+1])
					break
				}
				at += next
				continue
			}
			if at >= len(want) || shown[i] != want[at] {
				recordedLine := "no more lines"
				if at < len(want) {
					recordedLine = want[at]
				}
				t.Errorf("%s, line %d: the block has\n  %q\nand the recorded output of %q has\n  %q", page, b.line+i+1, shown[i], b.mark, recordedLine)
				break
			}
			at++
		}
		if !t.Failed() && at != len(want) {
			t.Errorf("%s, line %d: the block ends before the recorded output of %q ends, and it has no line \"  ...\" there", page, b.line, b.mark)
		}
	}
}

// source is a text that a recorded output has. The spaces between its words are not
// compared, so a text can come from a table.
type source struct {
	file string
	text string
}

// number is one number of a page, or some numbers of one sentence, with the recorded
// outputs that they come from. More than one page can have the same text.
type number struct {
	text    string   // the text of the page
	sources []source // each text must be in its file
	// derive calculates the text of the page from recorded outputs. It is for a
	// number that is the lowest or the highest of a column.
	derive func(t *testing.T) string
}

const (
	sim     = "validation/simulation/summary_output.txt"
	tau     = "validation/tau2/"
	swe     = "validation/swebench/"
	term    = "validation/terminalbench/"
	command = "cmd/agentab/main.go"
)

// readmeNumbers has each number of the pages that is not in an output block.
func readmeNumbers() []number {
	noise := []string{tau + "noise_output.txt", swe + "noise_output.txt", term + "noise_output.txt"}
	return []number{
		// The verdicts and the exit codes.
		{text: "| `better` | 0 |", sources: []source{{command, "exitOK = 0 // better, not different, or a report of the noise command"}}},
		{text: "| `not different` | 0 |", sources: []source{{command, "exitOK = 0 // better, not different, or a report of the noise command"}}},
		{text: "| `worse` | 1 |", sources: []source{{command, "exitWorse = 1"}}},
		{text: "| `not known` | 2 |", sources: []source{{command, "exitNotKnown = 2"}}},
		{text: "exit code 3 and no report", sources: []source{{command, "exitError = 3"}}},
		{text: "exit code 2 and no report, and 2 is also the code of `not known`", sources: []source{
			{"docs/adr/0023-an-error-of-the-program.md", "ends the program at once with exit code 2"},
		}},
		{text: "before version 1.0", sources: []source{{"CHANGELOG.md", "can change before version 1.0"}}},

		// Why you need it.
		{text: "with 36 agent versions", sources: []source{
			{noise[0], "Versions: 17."}, {noise[1], "Versions: 12."}, {noise[2], "Versions: 7."},
		}},
		{text: "| 10% to 24% |", derive: func(t *testing.T) string {
			low, high := span(t, "differ", noise...)
			return percentRange("| %s to %s |", low, high)
		}},
		{text: "on about 90 tasks: the pass rates differ by 3 points or more | in 42% to 60% of the comparisons |", derive: func(t *testing.T) string {
			// The two data sets with 86 to 97 tasks for each version.
			if low, high := span(t, "tasks", noise[0], noise[2]); low < 85 || high > 97 {
				t.Errorf("the versions have %v to %v tasks, and the README says about 90", low, high)
			}
			low, high := span(t, ">=3", noise[0], noise[2])
			return percentRange("on about 90 tasks: the pass rates differ by 3 points or more | in %s to %s of the comparisons |", low, high)
		}},
		{text: "the score moves by 3 points", sources: []source{{"internal/stats/noise.go", "0.03"}}},

		// Why you can trust it: three methods on the same eight comparisons.
		{text: "in not more than 5% of the comparisons (the planned rate)", sources: []source{{"docs/design.md", "gives `better` or `worse` in about 5% of the cases. This is the planned false alarm rate."}}},
		{text: "Each method did 5,000 comparisons of each case", sources: []source{
			{tau + "unit_check.py", "COMPARISONS = 5000"},
			{tau + "compare_check_output.txt", "5000 comparisons in each line"},
		}},
		{text: "The highest rate for one pair is 5.3%, with 500 tasks", derive: func(t *testing.T) string {
			rate, tasks, name := highestRealRate(t, tau+"invariant_output.txt", swe+"invariant_output.txt", term+"invariant_output.txt")
			if !strings.Contains(name, " and ") {
				t.Errorf("the highest rate is for %q, and the README says that it is for one pair", name)
			}
			return fmt.Sprintf("The highest rate for one pair is %.1f%%, with %d tasks", rate, tasks)
		}},
		{text: "where the mean difference is 0 by construction", sources: []source{
			{tau + "unit_check_output.txt", "(the mean difference is 0 by construction)"},
			{tau + "compare_check_output.txt", "the mean difference is 0 by construction"},
		}},
		{text: "| Each pair of runs counts as a new task | in 4.5% to 18.9% of the comparisons |", derive: func(t *testing.T) string {
			low, high, _ := percentSpan(t, tau+"unit_check_output.txt", "run pair as unit", 1)
			return fmt.Sprintf("| Each pair of runs counts as a new task | in %.1f%% to %.1f%% of the comparisons |", low, high)
		}},
		{text: "| One difference for each task, with a simple interval | in 4.3% to 6.5% of the comparisons |", derive: func(t *testing.T) string {
			low, high, _ := percentSpan(t, tau+"compare_check_output.txt", "Part 3.", 1)
			return fmt.Sprintf("| One difference for each task, with a simple interval | in %.1f%% to %.1f%% of the comparisons |", low, high)
		}},
		{text: "| agentab | in 0.6% to 3.4% of the comparisons |", derive: func(t *testing.T) string {
			// The README says that the three methods ran on the same eight comparisons:
			// four versions against themselves, and four real pairs, exchanged.
			_, _, unit := percentSpan(t, tau+"unit_check_output.txt", "run pair as unit", 1)
			low, high, names := percentSpan(t, tau+"compare_check_output.txt", "Part 3.", 0)
			itself, exchanged := 0, 0
			for _, name := range names {
				switch {
				case strings.HasSuffix(name, "against itself"):
					itself++
				case strings.HasSuffix(name, ", exchanged"):
					exchanged++
				}
			}
			if !slices.Equal(unit, names) || itself != 4 || exchanged != 4 {
				t.Errorf("the comparisons of the two recorded outputs are %q and %q, and the README says that they are the same eight", unit, names)
			}
			return fmt.Sprintf("| agentab | in %.1f%% to %.1f%% of the comparisons |", low, high)
		}},

		// The way to the result files.
		{text: "Inspect AI 0.3.298", sources: []source{{"internal/input/testdata/inspect/Dockerfile", `pip install "inspect-ai==0.3.298"`}}},

		// Install and run.
		{text: "Go 1.25 or later", sources: []source{{"go.mod", "go 1.25"}}},
		{text: "(amd64 and arm64)", sources: []source{{"scripts/release.sh", `systems="linux/amd64 linux/arm64 darwin/amd64 darwin/arm64"`}}},
		{text: "a file `checksums.txt` with the SHA-256 of each archive", sources: []source{{"scripts/release.sh", `(cd "$out" && $sum agentab_*.tar.gz > checksums.txt)`}}},
		{text: "(`--margin 3` is 3 points)", sources: []source{{command, "you, in points (3 is 3 points)"}}},
		{text: "a number from 0.1 to 100", sources: []source{{command, "is not a number of points from 0.1 to 100"}}},

		// Limits.
		{text: "the planned 5% of false alarms", sources: []source{{"docs/design.md", "gives `better` or `worse` in about 5% of the cases. This is the planned false alarm rate."}}},
		{text: "in 1.3% to 3.9% of the comparisons on public results (the limit of the tests is 6.0%)", sources: []source{
			{tau + "invariant_output.txt", "all comparisons of a version against itself 1.79% 1.39% 1.79% 5.35% inside the limit of 6.0%"},
			{tau + "invariant_output.txt", "all comparisons of a real pair, exchanged 2.36% 1.48% 2.36% 5.27% inside the limit of 6.0%"},
			{swe + "invariant_output.txt", "all comparisons of a version against itself 2.94% 1.46% 2.94% 5.09% inside the limit of 6.0%"},
			{swe + "invariant_output.txt", "all comparisons of a real pair, exchanged 3.90% 2.62% 3.90% 5.08% inside the limit of 6.0%"},
			{term + "invariant_output.txt", "all comparisons of a version against itself 1.29% 0.21% 1.29% 5.14% inside the limit of 6.0%"},
			{term + "invariant_output.txt", "all comparisons of a real pair, exchanged 2.48% 0.57% 2.48% 5.22% inside the limit of 6.0%"},
		}},
		// The range is for the pairs with the verdict "not known" only, and a pair with
		// lost runs uses fewer tasks or runs than its data set has. The sentence must say
		// the two things: a review found a form of it that did not.
		{text: "for the pairs of versions with the verdict `not known`, the smallest change that the data can show is 9.8 to 16.5 points in a data set with 97 tasks and 4 runs for each task (40 of 65 pairs)", sources: []source{
			{tau + "readme_output.txt", "97 shared by the baseline and the candidate, 4 runs for each task"},
			{tau + "pairs_output.txt", "Part 5. What is missing, for the pairs with the verdict not known (no margin)"},
			{tau + "pairs_output.txt", "The smallest change that the data can show, in points: 9.8 to 16.5 (median 13.2), 40 pairs."},
			{tau + "pairs_output.txt", "second implementation (second.py), 65 pairs"},
		}},
		{text: "and 2.3 to 4.5 points in a data set with 500 tasks and 10 runs for each task (8 of 66 pairs)", sources: []source{
			{swe + "to_plain_output.txt", "nano-agent-Qwen_Qwen3-32B 500 tasks, 10 runs"},
			{swe + "pairs_output.txt", "Part 5. What is missing, for the pairs with the verdict not known (no margin)"},
			{swe + "pairs_output.txt", "The smallest change that the data can show, in points: 2.3 to 4.5 (median 2.6), 8 pairs."},
			{swe + "pairs_output.txt", "second implementation (second.py), 66 pairs"},
		}},
		{text: "Most of the pairs have lost runs, so a pair can use fewer tasks or fewer runs than its data set has", sources: []source{
			{tau + "pairs_output.txt", "Pairs with a lost run in a shared task: 37 of 65."},
			{swe + "pairs_output.txt", "Pairs with a lost run in a shared task: 66 of 66."},
		}},
		{text: "between 0 and 1 with almost no noise, a third to a half of the tasks go from 1 to 0", sources: []source{
			{"docs/testing.md", "Each task goes from 1 to 0 with a probability `q`, and each other task goes from 0 to `q / (1 - q)`"},
		}},
		{text: "a true difference of 10 points, it says `better` or `worse` in 73.1% of the comparisons with 100 tasks, in 33.0% with 50 tasks, and in 2.5% with 20 tasks", sources: []source{
			{sim, "100 tasks: no difference on average, better or worse with no margin in 1.9% (the mean of 140 main cells). A true difference of 0.10, better or worse in 73.1% (the mean of 70 cells)"},
			{sim, "50 tasks: no difference on average, better or worse with no margin in 1.1% (the mean of 140 main cells). A true difference of 0.10, better or worse in 33.0% (the mean of 70 cells)"},
			{sim, "20 tasks: no difference on average, better or worse with no margin in 0.3% (the mean of 140 main cells). A true difference of 0.10, better or worse in 2.5% (the mean of 70 cells)"},
		}},
		{text: "each number of tasks from 10 to 110 gives a rate of `better` or `worse` above 6.0% for 32 of these 101 numbers of tasks. The highest rate is 7.08%. The 14 shapes of this type in the simulation give 5.73% to 7.61%, and the limit of the tests for this shape is 8.0%", sources: []source{
			{sim, "the known shape, exact: 32 of the 101 numbers of tasks from 10 to 110 are above 6.0%, the largest is 103 tasks, and the highest rate is 7.08% (20 tasks)"},
			{sim, "no difference on average, the set known: 14 cells, better or worse with no margin in 5.73% to 7.61%"},
			{"internal/compare/sim_test.go", "limitKnown = 0.080"},
		}},
		{text: "scores between 0 and 1, repeated runs, and a license", sources: []source{{"docs/adr/0004-the-plain-format.md", "A number from 0 to 1."}}},
		{text: "real data with scores between 0 and 1", sources: []source{{"docs/adr/0004-the-plain-format.md", "A number from 0 to 1."}}},

		// The noise report and the input.
		{text: "only when 3 or more tasks have different results", sources: []source{{"internal/stats/noise.go", "minMixedTasks = 3"}}},
		{text: "The share \"3 points or more\"", sources: []source{{"internal/stats/noise.go", "0.03"}}},
		{text: "the size of 95% of the differences", sources: []source{{"internal/stats/noise.go", "Size95 is the size that 95% of the differences are not larger than."}}},
		{text: "an interval that does not hold 0", sources: []source{{"docs/design.md", "An interval that does not hold 0 must also pass an exact test"}}},
		{text: "a `score` from 0 to 1", sources: []source{{"docs/adr/0004-the-plain-format.md", "A number from 0 to 1."}}},
		{text: "fewer than 10 tasks", sources: []source{{"internal/compare/compare.go", "const MinTasks = 10"}}},
		{text: "When the interval does not hold 0", sources: []source{{"docs/design.md", "An interval that does not hold 0 must also pass an exact test"}}},
		{text: "If that is more than 5%, the verdict is `not known`", sources: []source{{"internal/stats/difference.go", "const exchangeLimit = 0.05"}}},
		{text: "and 5% or more of the tasks of one version that the other version does not have", sources: []source{
			{"internal/compare/compare.go", "const lostWarning = 0.05"},
			{"internal/compare/compare.go", "float64(count)/float64(total) < lostWarning-1e-12"},
		}},

		// Why you can trust a verdict.
		{text: "A simulation with 2,280 shapes of data", sources: []source{{sim, "the grid has 2280 cells, each with 10000 comparisons"}}},
		{text: "More than half of the shapes have no difference on average", derive: func(t *testing.T) string {
			data, err := os.ReadFile(sim)
			if err != nil {
				t.Fatal(err)
			}
			count := func(pattern string) int {
				m := regexp.MustCompile(pattern).FindStringSubmatch(string(data))
				if m == nil {
					t.Fatalf("%s: no line agrees with %q", sim, pattern)
				}
				n, _ := strconv.Atoi(m[1])
				return n
			}
			all := count(`the grid has (\d+) cells`)
			none := count(`all sets but the known shape: (\d+) cells`) + count(`the set known: (\d+) cells`)
			if 2*none <= all {
				t.Errorf("%d of %d cells have no difference on average, and the README says more than half", none, all)
			}
			return "More than half of the shapes have no difference on average"
		}},
		{text: "the rate is not more than 4.93%", sources: []source{
			{sim, "no difference on average, all sets but the known shape: 1216 cells, better or worse with no margin in not more than 4.93%"},
		}},
		{text: "36 agent versions and 152 pairs of versions", sources: []source{
			{noise[0], "Versions: 17."},
			{noise[1], "Versions: 12."},
			{noise[2], "Versions: 7."},
			{tau + "pairs_output.txt", "Pairs: 65."},
			{swe + "pairs_output.txt", "Pairs: 66."},
			{term + "pairs_output.txt", "Pairs: 21."},
		}},
		{text: "in up to 18.9% of the comparisons", sources: []source{
			{tau + "unit_check_output.txt", "claude-opus-4-8 and claude-opus-5, exchanged 97 5.9% 18.9%"},
		}},
		{text: "For each of the 152 pairs, agentab gives the same", sources: []source{
			{tau + "pairs_output.txt", "Pairs: 65. Pairs with a number or a verdict that is different from second.py: 0."},
			{swe + "pairs_output.txt", "Pairs: 66. Pairs with a number or a verdict that is different from second.py: 0."},
			{term + "pairs_output.txt", "Pairs: 21. Pairs with a number or a verdict that is different from second.py: 0."},
		}},

		// What real results show.
		{text: "| Measured difference | 97 tasks, 4 runs (65 pairs) | 89 tasks, 5 runs (21 pairs) | 500 tasks, 10 runs (66 pairs) |", sources: []source{
			{tau + "prepare_output.txt", "Versions: 17. Tasks of the data set: 97."},
			{tau + "readme_output.txt", "97 shared by the baseline and the candidate, 4 runs for each task"},
			{tau + "pairs_output.txt", "second implementation (second.py), 65 pairs"},
			{term + "to_plain_output.txt", "Terminus2__Claude-Opus-4.6 89 tasks, 5 runs"},
			{term + "pairs_output.txt", "second implementation (second.py), 21 pairs"},
			{swe + "to_plain_output.txt", "nano-agent-Qwen_Qwen3-32B 500 tasks, 10 runs"},
			{swe + "pairs_output.txt", "second implementation (second.py), 66 pairs"},
		}},
		{text: "| below 5 points | 0 of 26 | 0 of 4 | 10 of 18 |", sources: []source{
			{tau + "pairs_output.txt", "below 5 points 26 | 0 |"}, {term + "pairs_output.txt", "below 5 points 4 | 0 |"}, {swe + "pairs_output.txt", "below 5 points 18 | 10 |"},
		}},
		{text: "| 5 to 10 points | 5 of 18 | 0 of 4 | 6 of 6 |", sources: []source{
			{tau + "pairs_output.txt", "5 to 10 points 18 | 5 |"}, {term + "pairs_output.txt", "5 to 10 points 4 | 0 |"}, {swe + "pairs_output.txt", "5 to 10 points 6 | 6 |"},
		}},
		{text: "| 10 points or more | 20 of 21 | 12 of 13 | 42 of 42 |", sources: []source{
			{tau + "pairs_output.txt", "10 points or more 21 | 20 |"}, {term + "pairs_output.txt", "10 points or more 13 | 12 |"}, {swe + "pairs_output.txt", "10 points or more 42 | 42 |"},
		}},
		{text: "With about 90 tasks and 4 or 5 runs, agentab found a difference of 10 points or more for almost all of these pairs, and a difference below 5 points for none of them", sources: []source{
			{tau + "pairs_output.txt", "10 points or more 21 | 20 |"},
			{term + "pairs_output.txt", "10 points or more 13 | 12 |"},
			{tau + "pairs_output.txt", "below 5 points 26 | 0 |"},
			{term + "pairs_output.txt", "below 5 points 4 | 0 |"},
		}},

		// Reproduce the numbers.
		{text: "Python 3", sources: []source{{"validation/validate.sh", "It needs go, python3, and curl"}}},
		{text: "`sh validation/tau2/readme.sh`", sources: []source{{"validation/validate.sh", "tau2/readme.sh"}}},
		{text: "`validation/tau2/out/readme/`", sources: []source{{"validation/tau2/readme.sh", `out="$here/out/readme"`}}},
		{text: "Apache License 2.0", sources: []source{{"LICENSE", "Apache License Version 2.0, January 2004"}}},
	}
}

// span returns the lowest and the highest number of one column of the recorded tables
// that validation/checks/noise.py writes. Each row has one version.
func span(t *testing.T, column string, files ...string) (low, high float64) {
	t.Helper()
	low, high = 1e9, -1e9
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		at, width, rows := -1, 0, 0
		for _, line := range strings.Split(string(data), "\n") {
			fields := strings.Fields(line)
			if len(fields) > 0 && fields[0] == "version" {
				at, width = slices.Index(fields, column), len(fields)
				continue
			}
			if at < 0 || len(fields) != width {
				continue
			}
			value, err := strconv.ParseFloat(fields[at], 64)
			if err != nil {
				continue
			}
			low, high, rows = min(low, value), max(high, value), rows+1
		}
		if rows == 0 {
			t.Fatalf("%s: no row with the column %q", file, column)
		}
	}
	return low, high
}

// percentSpan returns the lowest and the highest percentage of one column of a
// recorded table, and the name of each row. It reads the lines after the first line
// that has the text after. A row is a line that ends with a number of tasks and two
// percentages: column 0 is the first percentage, and column 1 is the second.
func percentSpan(t *testing.T, file, after string, column int) (low, high float64, names []string) {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	low, high = 1e9, -1e9
	started := false
	for _, line := range strings.Split(string(data), "\n") {
		if !started {
			started = strings.Contains(line, after)
			continue
		}
		fields := strings.Fields(line)
		n := len(fields)
		if n < 4 || !strings.HasSuffix(fields[n-1], "%") || !strings.HasSuffix(fields[n-2], "%") {
			continue
		}
		value, err := strconv.ParseFloat(strings.TrimSuffix(fields[n-2+column], "%"), 64)
		if _, errTasks := strconv.Atoi(fields[n-3]); err != nil || errTasks != nil {
			continue
		}
		low, high = min(low, value), max(high, value)
		names = append(names, strings.Join(fields[:n-3], " "))
	}
	if len(names) == 0 {
		t.Fatalf("%s: no row after the line with %q", file, after)
	}
	return low, high, names
}

// highestRealRate reads the invariant on real results of each data set. It returns
// the highest rate of agentab in one line (the column "before", which the limit is
// for), with the number of tasks and the name of that line.
func highestRealRate(t *testing.T, files ...string) (rate float64, tasks int, name string) {
	t.Helper()
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		lines := 0
		for _, line := range strings.Split(string(data), "\n") {
			fields := strings.Fields(line)
			n := len(fields)
			if n < 6 || fields[0] == "all" || !strings.HasSuffix(fields[n-1], "%") || !strings.HasSuffix(fields[n-4], "%") {
				continue
			}
			value, err := strconv.ParseFloat(strings.TrimSuffix(fields[n-4], "%"), 64)
			if err != nil {
				t.Fatalf("%s: %q: %v", file, line, err)
			}
			lines++
			if value <= rate {
				continue
			}
			for i, field := range fields {
				if count, err := strconv.Atoi(field); err == nil {
					rate, tasks, name = value, count, strings.Join(fields[:i], " ")
					break
				}
			}
		}
		if lines == 0 {
			t.Fatalf("%s: no line with a rate", file)
		}
	}
	return rate, tasks, name
}

// percentRange writes a range of two percentages with no decimal place.
func percentRange(format string, low, high float64) string {
	return fmt.Sprintf(format, fmt.Sprintf("%.0f%%", low), fmt.Sprintf("%.0f%%", high))
}

// words returns the text with one space between its words.
func words(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

var (
	listMarker = regexp.MustCompile(`(?m)^ *[0-9]+\. `)
	linkTarget = regexp.MustCompile(`\]\([^)]*\)`)
	recordName = regexp.MustCompile(`ADR [0-9]{4}`)
	digit      = regexp.MustCompile(`[0-9]`)
)

// Each number of a page has a source, and the source has that number. A number that is
// not in the table of readmeNumbers fails the test, and so does a text of the table
// that no page has.
func TestReadmeNumbers(t *testing.T) {
	// The number of a list item, the address of a link, and the number of a decision
	// record are not numbers of the tool.
	prose := map[string]string{}
	for _, page := range pages {
		_, lines := pageBlocks(t, page)
		text := words(listMarker.ReplaceAllString(strings.Join(lines, "\n"), ""))
		prose[page] = recordName.ReplaceAllString(linkTarget.ReplaceAllString(text, "]"), "ADR")
	}
	numbers := readmeNumbers()
	files := map[string]string{}
	for _, n := range numbers {
		for _, s := range n.sources {
			if _, ok := files[s.file]; !ok {
				data, err := os.ReadFile(s.file)
				if err != nil {
					t.Fatal(err)
				}
				files[s.file] = words(string(data))
			}
			if !strings.Contains(files[s.file], words(s.text)) {
				t.Errorf("%s does not have the text %q, which is the source of %q in a page", s.file, s.text, n.text)
			}
		}
		if n.derive != nil {
			if got := n.derive(t); got != n.text {
				t.Errorf("a page has %q, and the recorded outputs give %q", n.text, got)
			}
		}
		if len(n.sources) == 0 && n.derive == nil {
			t.Errorf("%q has no source", n.text)
		}
		if !slices.ContainsFunc(pages, func(page string) bool { return strings.Contains(prose[page], words(n.text)) }) {
			t.Errorf("no page has the text %q. Correct the table of the test, or the page", n.text)
		}
	}
	// The longest texts first, so that a text that is a part of a longer one is not removed too early.
	slices.SortFunc(numbers, func(a, b number) int { return len(b.text) - len(a.text) })
	for _, page := range pages {
		rest := prose[page]
		for _, n := range numbers {
			rest = strings.ReplaceAll(rest, words(n.text), "")
		}
		for _, sentence := range strings.SplitAfter(rest, ". ") {
			if digit.MatchString(sentence) {
				t.Errorf("%s has a number with no source in the table of the test: %q", page, strings.TrimSpace(sentence))
			}
		}
	}
}

// Each example of a plain file in a page is a file that agentab reads, and the README
// has the example with three runs, one of them lost.
func TestReadmeInputExample(t *testing.T) {
	found := false
	for _, page := range pages {
		blocks, _ := pageBlocks(t, page)
		for _, b := range blocks {
			if len(b.lines) == 0 || !strings.Contains(b.lines[0], `"task"`) {
				continue
			}
			path := t.TempDir() + "/example.jsonl"
			if err := os.WriteFile(path, []byte(strings.Join(b.lines, "\n")+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			file, err := input.ReadFile(path)
			if err != nil {
				t.Errorf("%s, line %d: agentab cannot read the example: %v", page, b.line, err)
				continue
			}
			if page != "README.md" {
				continue
			}
			found = true
			lost := 0
			for _, run := range file.Runs {
				if run.Lost {
					lost++
				}
			}
			if len(file.Runs) != 3 || lost != 1 {
				t.Errorf("README.md, line %d: the example has %d runs and %d lost runs, want 3 and 1", b.line, len(file.Runs), lost)
			}
		}
	}
	if !found {
		t.Error("README.md has no example of a plain file")
	}
}

var badgeAddress = regexp.MustCompile(`\(([^()]+)\)`)

// The badges at the start of the README name this module, a workflow that exists,
// and files that exist. An outside service draws each badge, so this test cannot see
// what a badge shows.
func TestReadmeBadges(t *testing.T) {
	data, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	module := strings.Fields(string(data))[1]
	repository := strings.TrimPrefix(module, "github.com/")
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	badges := 0
	for i, line := range strings.Split(string(readme), "\n") {
		if !strings.HasPrefix(line, "[![") {
			continue
		}
		badges++
		for _, m := range badgeAddress.FindAllStringSubmatch(line, -1) {
			address := m[1]
			if !strings.HasPrefix(address, "https://") {
				if _, err := os.Stat(address); err != nil {
					t.Errorf("README.md, line %d: the badge links to the file %q, which does not exist", i+1, address)
				}
				continue
			}
			if !strings.Contains(address, repository) {
				t.Errorf("README.md, line %d: the address %q of a badge does not name the module %s of go.mod", i+1, address, module)
			}
			if _, name, ok := strings.Cut(address, "/actions/workflows/"); ok {
				name, _, _ = strings.Cut(name, "/")
				if _, err := os.Stat(".github/workflows/" + name); err != nil {
					t.Errorf("README.md, line %d: the badge names the workflow %q, which does not exist", i+1, name)
				}
			}
		}
	}
	if badges == 0 {
		t.Error("README.md has no badge")
	}
}

var examplePath = regexp.MustCompile(`examples/[^ \\]+`)

// A command in a page that names files of examples/ names files that exist. The
// quick start of the README starts with such a command, and examples/quickstart/test.sh
// runs it and compares the report with a recorded report.
func TestReadmeExampleFiles(t *testing.T) {
	inReadme := 0
	for _, page := range pages {
		blocks, _ := pageBlocks(t, page)
		for _, b := range blocks {
			for i, line := range b.lines {
				for _, pattern := range examplePath.FindAllString(line, -1) {
					if page == "README.md" {
						inReadme++
					}
					if files, err := filepath.Glob(pattern); err != nil || len(files) == 0 {
						t.Errorf("%s, line %d: no file agrees with %q", page, b.line+i, pattern)
					}
				}
			}
		}
	}
	if inReadme == 0 {
		t.Error("README.md has no command that uses the files of examples/")
	}
}
