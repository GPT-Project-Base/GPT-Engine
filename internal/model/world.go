package model

import (
	"cmp"
	"engine/internal/api"
	"slices"
)

// World is the whole simulation state.
type World struct {
	Name      string
	Seed      int64
	MaxFrames int
	Opinions  []Opinion    // all the topics that agents can hold an opinion for
	Locations []Location   // sorted by ID
	Agents    []Agent      // sorted by ID
	Relations [][]Relation // Relations[a][b] is how agent a sees agent b
}

type Opinion struct {
	ID    uint
	Topic string
}

// Location is a place agents can be at.
type Location struct {
	ID    uint  // node_id from the input (renamed in step 12)
	Links []int // positions in World.Locations
}

// Agent is one member of the population.
type Agent struct {
	ID             uint // agent_id from the input
	Name           string
	Location       int // current position in World.Locations
	Willingness    float64
	Susceptibility float64
	Opinions       []OpinionState // one per topic, same order as World.Opinions
}

// OpinionState is an agent's stance on one topic.
type OpinionState struct {
	Value      float64 // -1 to 1
	Confidence float64 // 0 to 1
}

// Relation is how one agent sees another
type Relation struct {
	Familiarity float64 // 0 to 1
	Judgement   float64 // -1 to 1
}

// BuildWorld turns a validated Input into the starting World.
func BuildWorld(in *api.Input) *World {
	opinions, opinionIndex := buildOpinions(in)
	locations, locationIndex := buildLocations(in)
	agents, agentIndex := buildAgents(in, locationIndex, opinionIndex)
	relations := buildRelations(in, agentIndex)

	return &World{
		Name:      in.Name,
		Seed:      in.Seed,
		MaxFrames: int(in.MaxFrames),
		Opinions:  opinions,
		Locations: locations,
		Agents:    agents,
		Relations: relations,
	}
}

// buildOpinions returns the opinions in the input's order, and a map from
// opinion id to position in that slice.
func buildOpinions(in *api.Input) ([]Opinion, map[uint]int) {
	var opinions []Opinion
	opinionIndex := map[uint]int{}
	for i, op := range in.Opinions {
		opinions = append(opinions, Opinion{ID: op.ID, Topic: op.Topic})
		opinionIndex[op.ID] = i
	}
	return opinions, opinionIndex
}

// buildLocations returns the locations sorted by id, and a map from location
// id to position in that slice.
func buildLocations(in *api.Input) ([]Location, map[uint]int) {
	sorted := slices.Clone(in.Locations)
	slices.SortFunc(sorted, func(a, b api.InputLocation) int {
		return cmp.Compare(a.ID, b.ID)
	})

	locationIndex := map[uint]int{}
	for i, loc := range sorted {
		locationIndex[loc.ID] = i
	}

	var locations []Location
	for _, loc := range sorted {
		var links []int
		for _, id := range loc.Links {
			links = append(links, locationIndex[id])
		}
		locations = append(locations, Location{ID: loc.ID, Links: links})
	}
	return locations, locationIndex
}

// buildAgents returns the agents sorted by id, and a map from agent id to
// position in that slice. Starting locations come from location_states, and
// starting opinions from opinion_states, in the order of World.Opinions.
func buildAgents(in *api.Input, locationIndex, opinionIndex map[uint]int) ([]Agent, map[uint]int) {
	sorted := slices.Clone(in.Agents)
	slices.SortFunc(sorted, func(a, b api.InputAgent) int {
		return cmp.Compare(a.ID, b.ID)
	})

	agentIndex := map[uint]int{}
	var agents []Agent
	for i, a := range sorted {
		agentIndex[a.ID] = i
		agents = append(agents, Agent{
			ID:             a.ID,
			Name:           a.Name,
			Willingness:    a.Willingness,
			Susceptibility: a.Susceptibility,
			Opinions:       make([]OpinionState, len(in.Opinions)),
		})
	}

	for _, s := range in.LocationStates {
		agents[agentIndex[s.AgentID]].Location = locationIndex[s.LocationID]
	}
	for _, s := range in.OpinionStates {
		agents[agentIndex[s.AgentID]].Opinions[opinionIndex[s.OpinionID]] = OpinionState{
			Value:      s.Value,
			Confidence: s.Confidence,
		}
	}
	return agents, agentIndex
}

// buildRelations returns an n x n grid of relations. Pairs that aren't listed
// in the input are strangers: familiarity 0, judgement 0.
func buildRelations(in *api.Input, agentIndex map[uint]int) [][]Relation {
	n := len(agentIndex)
	relations := make([][]Relation, n)
	for i := range relations {
		relations[i] = make([]Relation, n)
	}

	for _, r := range in.Relations {
		relations[agentIndex[r.ObserverID]][agentIndex[r.ObserveeID]] = Relation{
			Familiarity: r.Familiarity,
			Judgement:   r.Judgement,
		}
	}
	return relations
}
