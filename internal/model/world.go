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
	Opinions  []string     // the topic of each opinion (input keys), in the input's order
	Locations []Location   // sorted by ID
	Agents    []Agent      // sorted by ID
	Relations [][]Relation // Relations[a][b] is how agent a sees agent b
}

// Location is a place agents can be at.
type Location struct {
	ID    int64 // node_id from the input (renamed in step 12)
	Links []int // positions in World.Locations
}

// Agent is one member of the population.
type Agent struct {
	ID             int64 // agent_id from the input
	Location       int   // current position in World.Locations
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
	locations, locationIndex := buildLocations(in)
	agents, agentIndex := buildAgents(in, locationIndex)
	relations := buildRelations(in, agentIndex)

	return &World{
		Name:      in.Name,
		Seed:      in.Seed,
		MaxFrames: int(in.MaxFrames),
		Opinions:  buildOpinions(in),
		Locations: locations,
		Agents:    agents,
		Relations: relations,
	}
}

// buildOpinions returns each opinion's topic key in the input's order.
func buildOpinions(in *api.Input) []string {
	var opinions []string
	for _, topic := range in.Topics {
		opinions = append(opinions, topic.Key)
	}
	return opinions
}

// buildLocations returns the locations sorted by id, and a map from node_id to
// position in that slice.
func buildLocations(in *api.Input) ([]Location, map[int64]int) {
	sorted := slices.Clone(in.Nodes)
	slices.SortFunc(sorted, func(a, b api.InputNode) int {
		return cmp.Compare(a.NodeID, b.NodeID)
	})

	// Convert IDs to simplier position
	locationsMap := map[int64]int{}
	for i, node := range sorted {
		locationsMap[node.NodeID] = i
	}

	// Make locations array matching the map
	var locations []Location
	for _, sNode := range sorted {
		var links []int
		for _, n := range sNode.Connected {
			links = append(links, locationsMap[n])
		}
		locations = append(locations, Location{
			ID:    sNode.NodeID,
			Links: links,
		})
	}

	return locations, locationsMap
}

// buildAgents returns the agents sorted by id, and a map from agent_id to
// position in that slice.
func buildAgents(in *api.Input, locationIndex map[int64]int) ([]Agent, map[int64]int) {
	sorted := slices.Clone(in.Agents)
	slices.SortFunc(sorted, func(a, b api.InputAgent) int {
		return cmp.Compare(a.AgentID, b.AgentID)
	})

	// Convert IDs to positions
	agentsMap := map[int64]int{}
	for i, agent := range sorted {
		agentsMap[agent.AgentID] = i
	}

	var agents []Agent
	for _, sAgent := range sorted {
		var agentOpinions []OpinionState
		// Order of opinions preserved in the order of the opinions from input
		for _, t := range in.Topics {
			agentOpinions = append(agentOpinions, OpinionState{
				Value:      sAgent.Opinions[t.Key].Value,
				Confidence: sAgent.Opinions[t.Key].Confidence,
			})
		}
		agents = append(agents, Agent{
			ID:             sAgent.AgentID,
			Location:       locationIndex[sAgent.StartNode],
			Willingness:    sAgent.Willingness,
			Susceptibility: sAgent.Susceptibility,
			Opinions:       agentOpinions,
		})
	}
	return agents, agentsMap
}

// buildRelations returns an n x n grid of relations. Pairs that aren't listed in the
// input are strangers: familiarity 0, judgement 0.
func buildRelations(in *api.Input, agentIndex map[int64]int) [][]Relation {
	// Grid of how everyone sees each other
	n := len(agentIndex)
	relations := make([][]Relation, n)
	for i := range relations {
		relations[i] = make([]Relation, n)
	}

	// Add values
	for _, r := range in.Relationships {
		verPos := agentIndex[r.ObserverID]
		veePos := agentIndex[r.ObserveeID]
		relations[verPos][veePos] = Relation{
			Familiarity: r.Familiarity,
			Judgement:   r.Judgement,
		}
	}
	return relations
}
