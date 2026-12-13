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

	// TODO (step 6): make the two lists that grow during the run, frame rows and
	// interaction rows. Start interactions as an empty list, not a nil one:
	// nil is written as null, and the file needs [].

	rng := model.NewRNG(world.Seed)
	for frame := 1; frame <= world.MaxFrames; frame++ {
		model.Step(world, rng)
		// TODO (step 6): add this frame's rows (model.FrameRows) to the list.
		// Then delete the printing below, which was only for step 5.
		fmt.Fprintf(stderr, "frame %d:", frame)
		for _, agent := range world.Agents {
			fmt.Fprintf(stderr, " %d@%d", agent.ID, world.Nodes[agent.Node].ID)
		}
		fmt.Fprintln(stderr)
	}

	// TODO (step 6): fill in an api.Output and write it to *out with
	// api.WriteOutputFile. Return its error instead of nil.
	return nil
}
