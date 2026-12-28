// Package input reads result files and gives the runs that are in them.
// A reader converts the file of one runner to runs. It has no statistics.
package input

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
)

// NoNumber is the value of Run.Number when the file gives no number for the run.
const NoNumber = -1

// maxAbsent is the largest number of runs that are not in a file, for one file.
// A file is not trusted: without a limit, a wrong number in a file could make
// agentab use all memory.
const maxAbsent = 1_000_000

// Run is one execution of one task by one version.
type Run struct {
	// Task is the identifier of the task.
	Task string
	// Score is the result of the run, from 0 to 1. It has no meaning when Lost is true.
	Score float64
	// Lost is true when the run has no score.
	Lost bool
	// Absent is true when the run is not in the file: other tasks of the file have
	// a run with this number, or the file says that the run was planned. An absent
	// run is a lost run.
	Absent bool
	// Number is the number of the run of this task in its file, or NoNumber.
	Number int
	// Agent is the stable name of the agent, if the file gives one.
	Agent string
	// Version is the version of the agent that made the run, if the file gives one.
	Version string
}

// The formats that agentab reads.
const (
	// FormatPlain is the plain format: one JSON object for each run, one for each line.
	FormatPlain = "plain"
	// FormatInspect is the JSON log of Inspect AI.
	FormatInspect = "inspect"
)

// File is the content of one result file.
type File struct {
	// Name is the name of the file as the user gave it.
	Name string
	// Format is FormatPlain or FormatInspect.
	Format string
	// Runs are the runs of the file, in the order of the file. Absent runs come last.
	Runs []Run
	// Notes are facts about the file that the user must see, for example that the
	// runner stopped with an error.
	Notes []string
	// Eval is the name of the eval, Model is the name of the model, and Scorer is
	// the name of the scorer, if the file is the file of a runner that gives them.
	// They are used only to find files that are not of the same eval, not of the
	// same version, or not scored in the same way.
	Eval, Model, Scorer string
	// RunIDs are the identifiers that the runner gave to the runs of the file, if
	// it gives them. An identifier is different for each execution of a task, so
	// two files with the same identifier have the same run.
	RunIDs []string
}

// ReadFile reads one result file. It finds the format from the content of the file.
// An error names the file, and the line if it has one.
func ReadFile(name string) (File, error) {
	f, err := os.Open(name)
	if err != nil {
		return File{}, fmt.Errorf("%s: cannot open the file: %w", name, errors.Unwrap(err))
	}
	defer f.Close() //nolint:errcheck // The file is only read.

	file := File{Name: name}
	r := bufio.NewReader(f)
	if err := skipMark(r); err != nil {
		return File{}, fmt.Errorf("%s: %w", name, err)
	}
	// The format is found from the start of the file. The reader then gets the same bytes again.
	var start bytes.Buffer
	file.Format, err = detect(io.TeeReader(r, &start))
	if err != nil {
		return File{}, fmt.Errorf("%s: %w", name, err)
	}
	all := io.MultiReader(&start, r)
	switch file.Format {
	case FormatInspect:
		err = readInspect(all, &file)
	default:
		file.Runs, err = readPlain(all)
	}
	if err != nil {
		return File{}, fmt.Errorf("%s%w", name, err)
	}
	if len(file.Runs) == 0 {
		return File{}, fmt.Errorf("%s: the file has no runs", name)
	}
	return file, nil
}

// SameRuns reports if the two files have the same runs with the same results, in the same order.
// The agent and the version of a run are labels, and they are not compared: a copy
// of a file with a new label is still a copy.
func (f File) SameRuns(g File) bool {
	return slices.EqualFunc(f.Runs, g.Runs, func(a, b Run) bool {
		return a.Task == b.Task && a.Score == b.Score && a.Lost == b.Lost && a.Absent == b.Absent && a.Number == b.Number
	})
}

// skipMark reads the mark for UTF-8 at the start of a file, if there is one.
// It gives an error for a file that agentab cannot read as text or as JSON.
func skipMark(r *bufio.Reader) error {
	start, err := r.Peek(4)
	if err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("cannot read the file: %w", err)
	}
	switch {
	case bytes.HasPrefix(start, []byte("\xef\xbb\xbf")):
		_, err = r.Discard(3)
		return err
	case bytes.HasPrefix(start, []byte("\xff\xfe")), bytes.HasPrefix(start, []byte("\xfe\xff")):
		return errors.New("the file is UTF-16 text. agentab reads UTF-8 text")
	case bytes.HasPrefix(start, []byte("PK\x03\x04")):
		return errors.New("the file is a zip archive, not a JSON file. If it is a .eval log of Inspect AI, " +
			"convert it first: inspect log convert --to json --output-dir DIR FILE")
	}
	return nil
}

const knownFormats = "agentab reads the plain format (one JSON object for each run, one for each line) " +
	"and the JSON log of Inspect AI"

// detect finds the format of a file from the fields of its first JSON object.
// It reads only as much as is necessary.
func detect(r io.Reader) (string, error) {
	dec := json.NewDecoder(r)
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		if errors.Is(err, io.EOF) {
			return FormatPlain, nil // An empty file. The plain reader gives the error.
		}
		return "", errors.New("the file does not start with a JSON object. " + knownFormats)
	}
	for dec.More() {
		name, err := dec.Token()
		if err != nil {
			return FormatPlain, nil //nolint:nilerr // The plain reader gives the error with the line.
		}
		value, err := dec.Token()
		if err != nil {
			return FormatPlain, nil //nolint:nilerr // The plain reader gives the error with the line.
		}
		switch {
		case name == "task", name == "score", name == "lost", name == "run":
			return FormatPlain, nil
		case name == "eval" && value == json.Delim('{'), name == "samples" && value == json.Delim('['):
			return FormatInspect, nil
		}
		if err := skipRest(dec, value); err != nil {
			return FormatPlain, nil //nolint:nilerr // The plain reader gives the error with the line.
		}
	}
	return "", errors.New("the format of the file is not known. " + knownFormats)
}

// skipRest reads the rest of a JSON value from dec and drops it. first is the
// first token of the value, which the caller read.
func skipRest(dec *json.Decoder, first json.Token) error {
	depth := 0
	for tok := first; ; {
		switch tok {
		case json.Delim('{'), json.Delim('['):
			depth++
		case json.Delim('}'), json.Delim(']'):
			depth--
		}
		if depth == 0 {
			return nil
		}
		var err error
		if tok, err = dec.Token(); err != nil {
			return err
		}
	}
}

// runKey identifies one run of one task in one file.
type runKey struct {
	task   string
	number int
}

// addAbsent adds a lost run for each planned run that is not in runs.
// A run is planned when its task is in tasks or in runs, and its number is in
// numbers or is the number of a run in runs. The order of the result is fixed.
// It gives an error when more than maxAbsent runs are not in runs.
func addAbsent(runs []Run, tasks []string, numbers []int) ([]Run, error) {
	have := make(map[runKey]bool, len(runs))
	seenTask := make(map[string]bool)
	seenNumber := make(map[int]bool)
	var allTasks []string
	var allNumbers []int
	addTask := func(task string) {
		if !seenTask[task] {
			seenTask[task] = true
			allTasks = append(allTasks, task)
		}
	}
	addNumber := func(number int) {
		if !seenNumber[number] {
			seenNumber[number] = true
			allNumbers = append(allNumbers, number)
		}
	}
	for _, run := range runs {
		have[runKey{run.Task, run.Number}] = true
		addTask(run.Task)
		addNumber(run.Number)
	}
	for _, task := range tasks {
		addTask(task)
	}
	for _, number := range numbers {
		addNumber(number)
	}
	// The division makes the comparison safe for large numbers.
	if len(allNumbers) > 0 && len(allTasks) > (maxAbsent+len(have))/len(allNumbers) {
		return nil, fmt.Errorf("%d tasks and %d different run numbers give more than %d runs that are not in the file",
			len(allTasks), len(allNumbers), maxAbsent)
	}
	for _, task := range allTasks {
		for _, number := range allNumbers {
			if !have[runKey{task, number}] {
				runs = append(runs, Run{Task: task, Lost: true, Absent: true, Number: number})
			}
		}
	}
	return runs, nil
}
