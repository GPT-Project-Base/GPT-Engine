package api

import "testing"

// TestValidate checks how many problems Validate finds in each test file.
func TestValidate(t *testing.T) {
	tests := []struct {
		file string // relative to this folder
		want int    // number of problems Validate should return
	}{
		{"../../testdata/small.json", 0},
		{"../../testdata/baseline.json", 0},
		{"../../testdata/bad-locations.json", 8},
		{"../../testdata/bad-agents.json", 8},
		{"../../testdata/bad-relations.json", 6},
	}

	for _, tc := range tests {
		t.Run(tc.file, func(t *testing.T) {
			in, err := ReadInputFile(tc.file)
			if err != nil {
				t.Fatal(err)
			}

			got := Validate(in)
			if len(got) != tc.want {
				t.Errorf("got %d problems, want %d", len(got), tc.want)
				for _, p := range got {
					t.Log(p)
				}
			}
		})
	}
}
