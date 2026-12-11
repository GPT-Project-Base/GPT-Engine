package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
)

func ReadInput(r io.Reader) (*Input, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("error reading input: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var in Input
	if err := dec.Decode(&in); err == io.EOF {
		return nil, fmt.Errorf("no data to read")
	} else if err != nil {
		return nil, fmt.Errorf("error decoding input: %w", err)
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf("unexpected data after input")
		} else {
			return nil, fmt.Errorf("unexpected data after input: %w", err)
		}
	}

	// Validate decoded data here

	return &in, nil
}

func ReadInputFile(path string) (*Input, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("error opening file %s: %w", path, err)
	}
	defer file.Close()
	in, err := ReadInput(file)
	if err != nil {
		return nil, fmt.Errorf("error reading input %s: %w", path, err)
	}
	return in, nil
}
