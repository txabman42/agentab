package input

import (
	"errors"
	"io"
)

// readInspect reads the JSON log of Inspect AI.
func readInspect(_ io.Reader) ([]Run, []string, error) {
	return nil, nil, errors.New(": the reader for Inspect AI is not written yet")
}
