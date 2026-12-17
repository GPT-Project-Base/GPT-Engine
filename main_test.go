package main

import (
	"bytes"
	"flag"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// update rewrites the saved expected files instead of comparing against them:
//
//	go test -run Saved -update
//
// Use it the first time, and again only when you change the output on
// purpose. Then check the diff before committing.
var update = flag.Bool("update", false, "rewrite the saved expected files")

const (
	smallInput    = "testdata/small.json"
	baselineInput = "testdata/baseline.json"
	smallExpected = "testdata/small.output.json"
	// baseline, not small: small.json has no interactions, so its metrics
	// never change from frame to frame.
	baselineMetrics = "testdata/baseline.metrics.csv"
)

// runToFile runs the engine on the input file and returns the output and
// metrics files it wrote.
func runToFile(t *testing.T, in string) (output, metrics []byte) {
	t.Helper()
	dir := t.TempDir()
	out := filepath.Join(dir, "output.json")

	if err := run([]string{"--in", in, "--out", out}, io.Discard); err != nil {
		t.Fatal(err)
	}

	output, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	metrics, err = os.ReadFile(filepath.Join(dir, "metrics.csv"))
	if err != nil {
		t.Fatal(err)
	}
	return output, metrics
}

// compareSaved checks got against the saved file at path, or rewrites the
// file when -update is set.
func compareSaved(t *testing.T, got []byte, path string) {
	t.Helper()
	if *update {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}

	expected, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (first run? use -update)", err)
	}
	if !bytes.Equal(expected, got) {
		t.Errorf("output differs from %s; to see the diff, run with -update, then git diff", path)
	}
}

// TestSavedOutput checks that small.json still gives exactly the saved output.
func TestSavedOutput(t *testing.T) {
	output, _ := runToFile(t, smallInput)
	compareSaved(t, output, smallExpected)
}

// TestSavedMetrics checks that baseline.json still gives exactly the saved metrics.
func TestSavedMetrics(t *testing.T) {
	_, metrics := runToFile(t, baselineInput)
	compareSaved(t, metrics, baselineMetrics)
}

// TestSameSeedSameOutput runs the same input twice and expects identical bytes.
func TestSameSeedSameOutput(t *testing.T) {
	for _, in := range []string{smallInput, baselineInput} {
		t.Run(filepath.Base(in), func(t *testing.T) {
			firstOut, firstMetrics := runToFile(t, in)
			secondOut, secondMetrics := runToFile(t, in)
			if !bytes.Equal(firstOut, secondOut) {
				t.Error("same input gave different output")
			}
			if !bytes.Equal(firstMetrics, secondMetrics) {
				t.Error("same input gave different metrics")
			}
		})
	}
}
