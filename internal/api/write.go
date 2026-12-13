package api

import "errors"

// WriteOutputFile writes the output to path as indented JSON.
func WriteOutputFile(path string, output *Output) error {
	// TODO:
	// 1. Turn output into bytes with json.MarshalIndent.
	// 2. Create the folder the file goes in. os.WriteFile won't do it, and
	//    out/ doesn't exist on a fresh clone. See os.MkdirAll, filepath.Dir.
	// 3. Write the bytes with os.WriteFile.
	// Each of these can fail: return the error, saying what you were doing.
	return errors.New("WriteOutputFile isn't written yet")
}
