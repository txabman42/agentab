package input

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"unicode/utf8"
)

// maxLine is the largest number of bytes in one line of a plain file. A line
// with one run is short. The limit keeps a file with no line ends from using all memory.
const maxLine = 1 << 20

// readPlain reads the plain format: one JSON object for each run, one for each line.
// An error starts with ", line N: " or ": ", so that the caller can put the name of
// the file before it.
func readPlain(r io.Reader) ([]Run, error) {
	var (
		runs       []Run
		firstLine  = make(map[runKey]int) // the line of each run that has a number
		numbered   bool                   // the lines of the file have the field "run"
		lineNumber int
		lines      = bufio.NewScanner(r)
	)
	lines.Buffer(make([]byte, 0, 64<<10), maxLine)
	for lines.Scan() {
		line := lines.Bytes()
		lineNumber++
		if len(bytes.TrimSpace(line)) > 0 {
			// The JSON decoder reads each byte that is not UTF-8 as the same character.
			// Two different tasks would then become one task.
			if !utf8.Valid(line) {
				return nil, fmt.Errorf(", line %d: the line is not UTF-8 text. agentab reads UTF-8 text", lineNumber)
			}
			run, err := parseLine(line)
			if err != nil {
				return nil, fmt.Errorf(", line %d: %w", lineNumber, err)
			}
			if len(runs) == 0 {
				numbered = run.Number != NoNumber
			}
			if numbered != (run.Number != NoNumber) {
				return nil, fmt.Errorf(`, line %d: some lines have the field "run" and some do not. `+
					`Give "run" on all lines of a file or on none`, lineNumber)
			}
			if numbered {
				key := runKey{run.Task, run.Number}
				if first, ok := firstLine[key]; ok {
					return nil, fmt.Errorf(", line %d: run %d of task %q is in the file two times (the first time on line %d)",
						lineNumber, run.Number, run.Task, first)
				}
				firstLine[key] = lineNumber
			}
			runs = append(runs, run)
		}
	}
	if err := lines.Err(); errors.Is(err, bufio.ErrTooLong) {
		return nil, fmt.Errorf(", line %d: the line is longer than %d bytes. A plain file has one short JSON object for each line",
			lineNumber+1, maxLine)
	} else if err != nil {
		return nil, fmt.Errorf(": cannot read the file: %w", err)
	}
	if numbered {
		var err error
		if runs, err = addAbsent(runs, nil, nil); err != nil {
			return nil, fmt.Errorf(`: %w. The field "run" must be the number of the run of a task in this file `+
				`(0, 1, 2, and so on), not the number of the line. If the file has no such number, remove "run"`, err)
		}
	}
	return runs, nil
}

// parseLine reads one line of the plain format.
func parseLine(line []byte) (Run, error) {
	dec := json.NewDecoder(bytes.NewReader(line))
	var fields map[string]json.RawMessage
	if err := dec.Decode(&fields); err != nil || fields == nil {
		return Run{}, errors.New("the line is not a JSON object")
	}
	if len(bytes.TrimSpace(line[dec.InputOffset():])) > 0 {
		return Run{}, errors.New("the line has text after the JSON object. Write one JSON object for each line")
	}
	if key, ok := repeatedKey(line); ok {
		return Run{}, fmt.Errorf("the field %q is on the line two times. agentab cannot tell which value is correct. "+
			"Write each field one time", key)
	}

	run := Run{Number: NoNumber}
	var err error
	if run.Task, err = textField(fields, "task"); err != nil {
		return Run{}, err
	}
	if _, ok := fields["task"]; !ok {
		return Run{}, errors.New(`the field "task" is missing`)
	}
	if run.Task == "" {
		return Run{}, errors.New(`the field "task" is empty`)
	}
	if run.Agent, err = textField(fields, "agent"); err != nil {
		return Run{}, err
	}
	if run.Version, err = textField(fields, "version"); err != nil {
		return Run{}, err
	}
	if raw, ok := fields["lost"]; ok {
		if err := json.Unmarshal(raw, &run.Lost); err != nil || isNull(raw) {
			return Run{}, errors.New(`the field "lost" must be true or false`)
		}
	}
	if raw, ok := fields["run"]; ok {
		var number float64
		if err := json.Unmarshal(raw, &number); err != nil || isNull(raw) ||
			number < 0 || number != math.Trunc(number) || number > math.MaxInt32 {
			return Run{}, errors.New(`the field "run" must be a whole number, 0 or larger`)
		}
		run.Number = int(number)
	}

	raw, hasScore := fields["score"]
	hasScore = hasScore && !isNull(raw)
	switch {
	case run.Lost && hasScore:
		return Run{}, errors.New(`the line has a "score" and also "lost": true. A lost run has no score. ` +
			`If the run has a score, remove "lost"`)
	case run.Lost:
		return run, nil
	case !hasScore:
		return Run{}, errors.New(`the field "score" is missing. A line needs a "score", or "lost": true`)
	}
	if err := json.Unmarshal(raw, &run.Score); err != nil {
		return Run{}, errors.New(`the field "score" must be a number`)
	}
	if run.Score < 0 || run.Score > 1 {
		return Run{}, fmt.Errorf(`the field "score" is %v. A score must be from 0 to 1. `+
			`Use 1 and 0 for pass and fail, and divide a score with a different range by its maximum`, run.Score)
	}
	return run, nil
}

// repeatedKey returns the first key that a line has two times or more. The line
// must be a JSON object. A JSON reader takes the last value of such a key, or the
// first, and says nothing. A key in a value of the line is not a key of the line.
func repeatedKey(line []byte) (string, bool) {
	dec := json.NewDecoder(bytes.NewReader(line))
	if _, err := dec.Token(); err != nil { // the start of the object
		return "", false
	}
	seen := make(map[string]bool)
	for dec.More() {
		token, err := dec.Token()
		key, ok := token.(string)
		if err != nil || !ok {
			return "", false
		}
		if seen[key] {
			return key, true
		}
		seen[key] = true
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return "", false
		}
	}
	return "", false
}

// textField returns the value of a field that must be a text, or "" if the line does not have the field.
func textField(fields map[string]json.RawMessage, name string) (string, error) {
	raw, ok := fields[name]
	if !ok {
		return "", nil
	}
	var text string
	if err := json.Unmarshal(raw, &text); err != nil || isNull(raw) {
		return "", fmt.Errorf("the field %q must be a text in quotation marks", name)
	}
	return text, nil
}

// isNull reports if a JSON value is null.
func isNull(raw json.RawMessage) bool {
	return bytes.Equal(bytes.TrimSpace(raw), []byte("null"))
}
