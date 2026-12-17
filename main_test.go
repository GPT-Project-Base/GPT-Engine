package main

import (
	"bytes"
	"flag"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// update rewrites the saved expected output instead of comparing against it:
//
//	go test -run SavedOutput -update
//
// Use it the first time, and again only when you change the output on
// purpose. Then check the diff before committing.
var update = flag.Bool("update", false, "rewrite the saved expected output")

const (
	smallInput    = "testdata/small.json"
	baselineInput = "testdata/baseline.json"
	smallExpected = "testdata/small.output.json"
)

// runToFile runs the engine on the input file and returns the bytes it wrote.
func runToFile(t *testing.T, in string) []byte {
	t.Helper()
	out := filepath.Join(t.TempDir(), "output.json")

	if err := run([]string{"--in", in, "--out", out}, io.Discard); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// TestSavedOutput checks that small.json still gives exactly the saved output.
func TestSavedOutput(t *testing.T) {
	got := runToFile(t, smallInput)
	if *update {
		if err := os.WriteFile(smallExpected, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}

	expected, err := os.ReadFile(smallExpected)
	if err != nil {
		t.Fatalf("%v (first run? use -update)", err)
	}
	if !bytes.Equal(expected, got) {
		t.Errorf("output differs from %s; to see the diff, run with -update, then git diff", smallExpected)
	}
}

// TestSameSeedSameOutput runs the same input twice and expects identical bytes.
func TestSameSeedSameOutput(t *testing.T) {
	for _, in := range []string{smallInput, baselineInput} {
		t.Run(filepath.Base(in), func(t *testing.T) {
			first := runToFile(t, in)
			second := runToFile(t, in)
			if !bytes.Equal(first, second) {
				t.Error("same input gave different output")
			}
		})
	}
}
