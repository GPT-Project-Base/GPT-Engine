// Test run commands
// go run . --in testdata/small.json --out out/output.json
// go run . --in testdata/baseline.json --out out/output.json
// go run . --in testdata/bad-locations.json --out out/output.json
// go run . --in testdata/bad-agents.json --out out/output.json
// go run . --in testdata/bad-relations.json --out out/output.json

package main

import (
	"engine/internal/api"
	"engine/internal/model"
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

	violations := api.Validate(input)
	if len(violations) > 0 {
		fmt.Fprintln(stderr, "Validation errors")
		for _, v := range violations {
			fmt.Fprintf(stderr, "\t%s\n", v)
		}
		return fmt.Errorf("input has %d problems", len(violations))
	}

	world := model.BuildWorld(input)
	fmt.Fprintf(stderr, "loaded %q: %d agents, %d locations, %d opinions, %d frames\n",
		world.Name, len(world.Agents), len(world.Locations), len(world.Opinions), world.MaxFrames)

	// Start from empty lists, not nil, so the JSON has [] rather than null.
	output := api.Output{
		LocationStates: []api.LocationState{},
		OpinionStates:  []api.OpinionState{},
		RelationStates: []api.RelationState{},
	}

	rng := model.NewRNG(world.Seed)
	nextID := int64(1) // interactions are still numbered, but stay inside the engine
	for frame := 1; frame <= world.MaxFrames; frame++ {
		done := model.Step(world, rng, nextID)
		nextID += int64(len(done))
		output.LocationStates = append(output.LocationStates, model.LocationStates(world, frame)...)
		output.OpinionStates = append(output.OpinionStates, model.OpinionStates(world, frame)...)
		output.RelationStates = append(output.RelationStates, model.RelationStates(world, frame)...)
	}
	if err := api.WriteOutputFile(*out, &output); err != nil {
		return fmt.Errorf("failed to write to output: %s", err)
	}

	return nil
}
