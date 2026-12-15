// Test run commands
// go run . --in testdata/small.json --out out/output.json
// go run . --in testdata/baseline.json --out out/output.json
// go run . --in testdata/bad-nodes.json --out out/output.json
// go run . --in testdata/bad-agents.json --out out/output.json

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
	fmt.Fprintf(stderr, "loaded %q: %d agents, %d nodes, %d topics, %d frames\n",
		world.Name, len(world.Agents), len(world.Nodes), len(world.Topics), world.MaxFrames)

	frames := []api.FrameRow{}
	interactions := []api.InteractionRow{}

	rng := model.NewRNG(world.Seed)
	nextID := int64(1)
	for frame := 1; frame <= world.MaxFrames; frame++ {
		done := model.Step(world, rng, nextID)
		// TODO (step 7):
		// 1. Move nextID past the ids this frame used.
		// 2. Append this frame's model.InteractionRows to interactions.
		frames = append(frames, model.FrameRows(world, frame, done)...)
	}
	// 3. TODO (step 7): Latest_interaction below should be the last id handed
	//    out (nextID - 1), not a count.

	output := api.Output{
		Seed:               world.Seed,
		Status:             "completed",
		Latest_frame:       int64(world.MaxFrames),
		Latest_interaction: int64(len(interactions)),
		Error:              nil,
		Frames:             frames,
		Interactions:       interactions,
	}
	if err := api.WriteOutputFile(*out, &output); err != nil {
		return fmt.Errorf("failed to write to output: %s", err)
	}

	return nil
}
