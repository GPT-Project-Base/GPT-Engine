# GPT-Engine

An opinion-dynamics simulation engine in Go. You give it a world: places (nodes), agents with opinions on some topics, and a random seed. It runs the world frame by frame. In each frame, agents at the same place may pair up and talk, and agents who don't talk may walk to a neighbouring place. It writes the whole history to one JSON file.

The same input file and seed always give the same output, byte for byte.

## Requirements

- Go 1.27 or newer (see `go.mod`). No other dependencies.

## Quick start

```sh
go run . --in testdata/small.json --out out/output.json
```

It prints one line to stderr and writes `out/output.json` (the `out/` folder is created if it's missing):

```
loaded "small-3": 2 agents, 3 nodes, 2 topics, 3 frames
```

To build a binary instead:

```sh
go build -o engine.exe .
./engine.exe --in testdata/baseline.json --out out/baseline.json
```

## Command line

```
usage: engine --in <input.json> --out <output.json>
  -in string    input JSON file
  -out string   output JSON file
```

Both flags are required. Messages go to stderr:

| Situation | What you see |
|---|---|
| Success | `loaded "<name>": N agents, N nodes, N topics, N frames` |
| Missing flag | `[engine] Error: --in and --out are required` |
| File can't be opened or isn't valid JSON | `[engine] Error: error reading input ...` |
| Input fails the checks | `Validation errors`, one line per problem, then `[engine] Error: input has N problems` |

The program currently exits with code 0 even when there's an error, so scripts should check for the `[engine] Error:` line or for the output file, not the exit code.

## Input file

One JSON object. Unknown keys and anything after the closing `}` are errors.

```json
{
  "name": "small-3",
  "seed": 424242,
  "max_frames": 3,
  "topics": [
    {"key": "economy", "label": "Economy"},
    {"key": "climate", "label": "Climate"}
  ],
  "nodes": [
    {"node_id": 0, "name": "Home A", "type": "home",        "connected": [2]},
    {"node_id": 1, "name": "Office", "type": "workplace",   "connected": [2]},
    {"node_id": 2, "name": "Cafe",   "type": "third_space", "connected": [0, 1]}
  ],
  "agents": [
    {
      "agent_id": 0, "name": "Ana", "start_node": 2,
      "willingness": 0.7, "susceptibility": 0.2,
      "opinions": {
        "economy": {"value": 0.5,  "confidence": 0.9},
        "climate": {"value": -0.2, "confidence": 0.4}
      }
    }
  ],
  "relationships": [
    {"observer": 0, "observee": 1, "familiarity": 0.3, "judgement": 0.1}
  ]
}
```

### Fields and limits

Every problem in the file is reported at once, with its path (e.g. `agents[3].opinions.climate.value`).

**Top level**

| Field | Type | Rule |
|---|---|---|
| `name` | string | 1–100 characters |
| `seed` | integer | 0 to 2^53 − 1 |
| `max_frames` | integer | 1–100,000 |
| `topics` | list | 1–10 entries |
| `nodes` | list | 1–200 entries |
| `agents` | list | 1–1000 entries |
| `relationships` | list | optional, see below |

**Topic**

| Field | Rule |
|---|---|
| `key` | lowercase letter, then lowercase letters, digits or `_`; at most 32 characters; unique |
| `label` | 1–50 characters |

**Node**

| Field | Rule |
|---|---|
| `node_id` | integer 0 to 2^53 − 1, unique |
| `name` | 1–100 characters |
| `type` | `home`, `workplace` or `third_space` (stored but not used by the rules yet) |
| `connected` | ids of neighbouring nodes. Each must exist, not be the node itself, appear once, and list this node back (edges go both ways) |

**Agent**

| Field | Rule |
|---|---|
| `agent_id` | integer 0 to 2^53 − 1, unique |
| `name` | 1–100 characters |
| `start_node` | an existing `node_id` |
| `willingness` | 0–1: how likely the agent is to talk when paired |
| `susceptibility` | 0–1: how much the agent is moved by others |
| `opinions` | exactly one entry per topic key: `value` in −1…1, `confidence` in 0…1 |

**Relationship** (how `observer` sees `observee`; one direction only)

| Field | Meaning |
|---|---|
| `observer`, `observee` | agent ids |
| `familiarity` | 0–1 |
| `judgement` | −1–1 |

Any pair not listed starts as strangers (familiarity 0, judgement 0). **Relationships are not checked yet**, so make sure the ids exist and the values are in range. An unknown agent id silently changes the agent with the lowest id instead.

## Output file

```json
{
  "seed": 424242,
  "status": "completed",
  "latest_frame": 3,
  "latest_interaction": 1,
  "error": null,
  "frames": [
    {"frame": 1, "agent_id": 0, "node": 2, "interaction_id": 1},
    {"frame": 1, "agent_id": 1, "node": 2, "interaction_id": 1}
  ],
  "interactions": [
    {
      "interaction_id": 1,
      "frame": 1,
      "agent_1": 0,
      "agent_2": 1,
      "topics": ["climate"],
      "a1_sees_a2": {"familiarity": 0.3, "judgement": 0.1},
      "a2_sees_a1": {"familiarity": 0,   "judgement": 0},
      "a1_opinions": {"economy": {"value": 0.5, "confidence": 0.9}, "climate": {"value": -0.2, "confidence": 0.4}},
      "a2_opinions": {"economy": {"value": -0.3, "confidence": 0.6}, "climate": {"value": 0.4, "confidence": 0.5}}
    }
  ]
}
```

(The values above show the layout. They aren't a real run of `small.json`.)

| Key | Meaning |
|---|---|
| `seed` | the seed from the input |
| `status` | always `"completed"` for now |
| `latest_frame` | the last frame run (= `max_frames`) |
| `latest_interaction` | the highest interaction id, 0 if there were none |
| `error` | always `null` for now |
| `frames` | one row per agent per frame, frames 1…`max_frames`, sorted by frame then `agent_id`. `node` is where the agent is at the **end** of the frame. `interaction_id` is the interaction they were in that frame, or `null` |
| `interactions` | one row per interaction, in id order (`[]` if none). `agent_1` is the agent who chose the partner. `topics` is the one topic they talked about. Views and opinions (every topic) are recorded after the interaction |

All ids in the output are the original ids from the input file.

## How a frame works

Each frame runs these steps in order, using one random generator seeded from `seed` (PCG, from `math/rand/v2`):

1. **Group** agents by the node they're at.
2. **Pair up.** At each node with 2+ agents, shuffle them. The first agent picks a partner from the rest with a weighted random pick: weight = `0.1 + (familiarity a→b + familiarity b→a) / 2`, so familiar agents are likelier but strangers can still be picked. Both leave the pool; repeat while 2+ remain. With an odd count, one agent is left out.
3. **Talk or not.** Each pair interacts with chance `willingness_a × willingness_b`, on one topic picked at random. Interaction ids start at 1 and count up across the whole run.
4. **Move.** Every agent who didn't interact moves with chance 0.5 to a random neighbouring node (if there is one). All moves are decided first and then applied together.

The fixed numbers (`moveChance`, `basePairWeight`) are at the top of `internal/model/step.go`. Changing one changes every result.

**Not in the code yet:** the interaction doesn't change opinions or views. Interaction rows currently show the agents' unchanged values. The planned rules (step 8 in the project notes):

- opinion on the topic: `a' = a + susceptibility_a × (1 − confidence_a) × (b − a)`, clamped to −1…1 (same for `b`)
- familiarity, both directions: `f' = f + 0.1 × (1 − f)`
- judgement, both directions: `J' = J + 0.2 × (similarity − J)`, where `similarity = 1 − |a − b|`

## Code layout

```
main.go                      run(): flags → read → validate → build world → step each frame → write output
internal/api/
  inputShapes.go             Input structs (JSON input format)
  read.go                    ReadInputFile / ReadInput: strict JSON decoding
  validate.go                Validate: returns a list of every problem found
  outputShapes.go            Output, FrameRow, InteractionRow (JSON output format)
  write.go                   WriteOutputFile: indented JSON, creates the folder
internal/model/
  world.go                   World, Node, Agent, Opinion, View; BuildWorld
  step.go                    NewRNG, Step (one frame), movement
  pairing.go                 grouping, pairing, partner choice, interaction decisions
  output.go                  turns the world into output rows
  world_test.go              TestBuildWorld
testdata/
  small.json                 2 agents, 3 nodes, 3 frames: quick check
  baseline.json              10 agents, 5 nodes, 200 frames
  bad-nodes.json             invalid on purpose: 8 errors
  bad-agents.json            invalid on purpose: 8 errors
```

Inside the model, nodes and agents are sorted by id and referred to by their **position** in `World.Nodes` / `World.Agents`, not by id. `Agent.Opinions` follows the order of `World.Topics`, and `Views[a][b]` is how agent `a` sees agent `b`. Ids are turned back into the original ones only when writing output.

### Using it from Go

The packages are `internal`, so they can only be imported from inside this module. The pipeline `main.go` runs:

```go
input, err := api.ReadInputFile("testdata/small.json")
problems := api.Validate(input)          // []string, empty if valid
world := model.BuildWorld(input)         // only call on valid input
rng := model.NewRNG(world.Seed)
nextID := int64(1)
for frame := 1; frame <= world.MaxFrames; frame++ {
    done := model.Step(world, rng, nextID) // mutates world, returns this frame's interactions
    nextID += int64(len(done))
    // model.FrameRows(world, frame, done), model.InteractionRows(world, frame, done)
}
```

## Tests

```sh
go test ./...
```

So far there is one test, `TestBuildWorld`, which checks the world built from `baseline.json`. Golden-output, determinism and validation tests are next.

## Known limitations

- Interactions don't change opinions or views yet (see above).
- Relationships in the input aren't validated.
- Errors don't set a non-zero exit code.
- `status` is always `completed` and `error` is always `null`; a failed run writes no file at all.
- No metrics file, and no `schema_version` or engine version in the output yet.
