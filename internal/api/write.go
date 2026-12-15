package api

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func WriteOutputFile(path string, output *Output) error {
	data, err := json.MarshalIndent(output, "", "    ")
	if err != nil {
		return fmt.Errorf("converting to json: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("creating output directory: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("writing output file: %w", err)
	}
	return nil
}
