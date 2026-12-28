package input

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

// inspectVersion is the version of the log format of Inspect AI that this reader reads.
const inspectVersion = 2

// inspectEval is the part of the field "eval" of a log that the reader uses.
type inspectEval struct {
	Task    string `json:"task"`
	Model   string `json:"model"`
	Dataset struct {
		SampleIDs []json.RawMessage `json:"sample_ids"`
	} `json:"dataset"`
	Config struct {
		Epochs int `json:"epochs"`
	} `json:"config"`
}

// inspectSample is the part of one sample of a log that the reader uses.
type inspectSample struct {
	ID     json.RawMessage `json:"id"`
	Epoch  int             `json:"epoch"`
	Scores map[string]struct {
		Value json.RawMessage `json:"value"`
	} `json:"scores"`
}

// readInspect reads the JSON log of Inspect AI into file.
//
// One sample of the log is one run: the identifier of the sample is the task and
// the epoch is the number of the run. A sample with no score is a lost run. A run
// that the eval planned and that is not in the log is also a lost run.
// docs/adr/0008-the-reader-for-inspect-ai.md gives the reasons.
//
// An error starts with ": ", so that the caller can put the name of the file before it.
func readInspect(r io.Reader, file *File) error {
	var (
		version    json.RawMessage
		status     string
		eval       inspectEval
		samples    []inspectSample
		hasSamples bool
	)
	dec := json.NewDecoder(r)
	if _, err := dec.Token(); err != nil {
		return inspectSyntax(err)
	}
	for dec.More() {
		name, err := dec.Token()
		if err != nil {
			return inspectSyntax(err)
		}
		switch name {
		case "version":
			err = dec.Decode(&version)
		case "status":
			err = dec.Decode(&status)
		case "eval":
			err = dec.Decode(&eval)
		case "samples":
			hasSamples = true
			samples, err = inspectSamples(dec)
		default:
			var first json.Token
			if first, err = dec.Token(); err == nil {
				err = skipRest(dec, first)
			}
		}
		if err != nil {
			return inspectSyntax(err)
		}
	}
	if string(version) != strconv.Itoa(inspectVersion) {
		return fmt.Errorf(": the log has the format version %s. agentab reads version %d of the JSON log of Inspect AI",
			orNone(version), inspectVersion)
	}
	if !hasSamples || len(samples) == 0 {
		return errors.New(": the log has no samples. agentab needs the result of each sample. " +
			"A log of an eval that ran with log_samples off, or a log with the header only, cannot be used")
	}

	scorers := make(map[string]bool)
	for _, sample := range samples {
		for scorer := range sample.Scores {
			scorers[scorer] = true
		}
	}
	if len(scorers) > 1 {
		names := make([]string, 0, len(scorers))
		for scorer := range scorers {
			names = append(names, strconv.Quote(scorer))
		}
		sort.Strings(names)
		return fmt.Errorf(": the log has scores of more than one scorer (%s). agentab cannot know which score to use. "+
			"Run the eval with one scorer, or write a plain file with the score that you want", strings.Join(names, ", "))
	}

	seen := make(map[runKey]bool, len(samples))
	runs := make([]Run, 0, len(samples))
	for _, sample := range samples {
		run := Run{Task: inspectID(sample.ID), Number: sample.Epoch, Lost: true}
		if run.Task == "" {
			return errors.New(": a sample of the log has no identifier")
		}
		key := runKey{run.Task, run.Number}
		if seen[key] {
			return fmt.Errorf(": run %d (epoch) of task %q is in the log two times", run.Number, run.Task)
		}
		seen[key] = true
		for _, score := range sample.Scores { // not more than one scorer
			if isNull(score.Value) || len(score.Value) == 0 {
				continue
			}
			value, err := inspectValue(score.Value)
			if err != nil {
				return fmt.Errorf(": task %q, run %d (epoch): %w", run.Task, run.Number, err)
			}
			run.Score, run.Lost = value, false
		}
		runs = append(runs, run)
	}

	// The runs that the eval planned: each sample of the dataset, one time for each epoch.
	// The numbers come from the file, so they are checked before they are used.
	if eval.Config.Epochs < 0 || eval.Config.Epochs > maxAbsent {
		return fmt.Errorf(`: the log has "epochs": %d. The number of epochs must be from 0 to %d`, eval.Config.Epochs, maxAbsent)
	}
	tasks := make([]string, 0, len(eval.Dataset.SampleIDs))
	for _, id := range eval.Dataset.SampleIDs {
		tasks = append(tasks, inspectID(id))
	}
	var numbers []int
	for epoch := 1; epoch <= eval.Config.Epochs; epoch++ {
		numbers = append(numbers, epoch)
	}
	var err error
	if file.Runs, err = addAbsent(runs, tasks, numbers); err != nil {
		return fmt.Errorf(": the samples and the epochs that the log gives for the eval: %w", err)
	}
	file.Eval, file.Model = eval.Task, eval.Model

	absent := len(file.Runs) - len(runs)
	var note []string
	if status != "success" {
		note = append(note, fmt.Sprintf("the log has the status %s, so the eval did not come to its end", strconv.Quote(status)))
	}
	switch {
	case absent == 1:
		note = append(note, "1 run that the eval planned is not in the log. It is counted as a lost run")
	case absent > 1:
		note = append(note, fmt.Sprintf("%d runs that the eval planned are not in the log. They are counted as lost runs", absent))
	}
	if len(note) > 0 {
		file.Notes = []string{strings.Join(note, ". ")}
	}
	return nil
}

// inspectSamples reads the list of samples of a log. It reads one sample at a
// time, because a log can be large.
func inspectSamples(dec *json.Decoder) ([]inspectSample, error) {
	first, err := dec.Token()
	if err != nil || first == nil { // null: the log has no samples
		return nil, err
	}
	if first != json.Delim('[') {
		return nil, errors.New(`the field "samples" is not a list`)
	}
	var samples []inspectSample
	for dec.More() {
		var sample inspectSample
		if err := dec.Decode(&sample); err != nil {
			return nil, err
		}
		samples = append(samples, sample)
	}
	_, err = dec.Token() // the end of the list
	return samples, err
}

// inspectSyntax makes the error for a log that cannot be read as JSON.
func inspectSyntax(err error) error {
	return fmt.Errorf(": cannot read the file as a JSON log of Inspect AI: %w", err)
}

// inspectID returns the identifier of a sample as a text. The identifier is a
// text or a whole number in the log.
func inspectID(raw json.RawMessage) string {
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		return text
	}
	if isNull(raw) {
		return ""
	}
	return string(bytes.TrimSpace(raw))
}

// inspectValue converts the value of a score of Inspect AI to a score from 0 to 1.
// It uses the values that Inspect AI uses for its own accuracy: "C" (correct) is 1,
// "I" (incorrect) is 0, "P" (partly correct) is 0.5, and "N" (no answer) is 0.
// A number stays as it is, and true and false are 1 and 0.
func inspectValue(raw json.RawMessage) (float64, error) {
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return 0, errors.New("the score cannot be read")
	}
	const known = `agentab reads the values "C" (1), "I" (0), "P" (0.5), and "N" (0) of Inspect AI, a number from 0 to 1, true, and false`
	switch v := value.(type) {
	case bool:
		if v {
			return 1, nil
		}
		return 0, nil
	case float64:
		if v < 0 || v > 1 {
			return 0, fmt.Errorf("the score is %v. A score must be from 0 to 1. "+
				"Divide a score with a different range by its maximum in the scorer, or write a plain file", v)
		}
		return v, nil
	case string:
		switch v {
		case "C":
			return 1, nil
		case "I", "N":
			return 0, nil
		case "P":
			return 0.5, nil
		}
		return 0, fmt.Errorf("the score is the text %q. %s", v, known)
	case []any:
		return 0, errors.New("the score is a list of values. " + known)
	default:
		return 0, errors.New("the score is an object with more than one value. " + known)
	}
}

// orNone returns the text of a JSON value, or "none" if there is no value.
func orNone(raw json.RawMessage) string {
	if len(raw) == 0 {
		return "none"
	}
	return string(raw)
}
