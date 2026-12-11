package main

import (
	"engine/internal/api"
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	err := run(os.Args[1:], os.Stderr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[engine] Error: %s\n", err)
	}
}

func run(args []string, stderr io.Writer) error {
	fs := flag.NewFlagSet("engine", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "usage: engine --in <input.json> --out <output.json>")
		fs.PrintDefaults()
	}
	in := fs.String("in", "", "input JSON file")
	out := fs.String("out", "", "output JSON file")

	if err := fs.Parse(args); err != nil {
		return err
	}
	if *in == "" || *out == "" {
		return fmt.Errorf("--in and --out are required")
	}

	input, err := api.ReadInputFile(*in)
	if err != nil {
		return err
	}

	fmt.Fprintf(stderr, "loaded \"%s\": %d people, %d nodes, %d topics, %d frames\n",
		input.Name, len(input.People), len(input.Nodes), len(input.Topics), input.MaxFrames)

	return nil
}
