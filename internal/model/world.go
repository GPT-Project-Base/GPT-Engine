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
	Topics    []string // topic keys, in the input's order
	Nodes     []Node   // sorted by ID
	Agents    []Agent  // sorted by ID
	Views     [][]View // Views[a][b] is how agent a sees agent b
}

// Node is a place agents can be at.
type Node struct {
	ID         int64 // node_id from the input
	Neighbours []int // positions in World.Nodes
}

// Agent is one member of the population.
type Agent struct {
	ID             int64 // agent_id from the input
	Node           int   // current position in World.Nodes
	Willingness    float64
	Susceptibility float64
	Opinions       []Opinion // one per topic, same order as World.Topics
}

// Opinion is an agent's stance on one topic.
type Opinion struct {
	Value      float64 // -1 to 1
	Confidence float64 // 0 to 1
}

// View is how one agent sees another
type View struct {
	Familiarity float64 // 0 to 1
	Judgement   float64 // -1 to 1
}

// BuildWorld turns a validated Input into the starting World.
func BuildWorld(in *api.Input) *World {
	nodes, nodeIndex := buildNodes(in)
	agents, agentIndex := buildAgents(in, nodeIndex)
	views := buildViews(in, agentIndex)

	return &World{
		Name:      in.Name,
		Seed:      in.Seed,
		MaxFrames: int(in.MaxFrames),
		Topics:    buildTopics(in),
		Nodes:     nodes,
		Agents:    agents,
		Views:     views,
	}
}

// buildTopics returns the topic keys in the input's order.
func buildTopics(in *api.Input) []string {
	var topics []string
	for _, topic := range in.Topics {
		topics = append(topics, topic.Key)
	}
	return topics
}

// buildNodes returns the nodes sorted by id, and a map from node_id to
// position in that slice.
func buildNodes(in *api.Input) ([]Node, map[int64]int) {
	sorted := slices.Clone(in.Nodes)
	slices.SortFunc(sorted, func(a, b api.InputNode) int {
		return cmp.Compare(a.NodeID, b.NodeID)
	})

	// Convert IDs to simplier position
	nodesMap := map[int64]int{}
	for i, node := range sorted {
		nodesMap[node.NodeID] = i
	}

	// Make nodes array matching the map
	var nodes []Node
	for _, sNode := range sorted {
		var neighbours []int
		for _, n := range sNode.Connected {
			neighbours = append(neighbours, nodesMap[n])
		}
		nodes = append(nodes, Node{
			ID:         sNode.NodeID,
			Neighbours: neighbours,
		})
	}

	return nodes, nodesMap
}

// buildAgents returns the agents sorted by id, and a map from agent_id to
// position in that slice.
func buildAgents(in *api.Input, nodeIndex map[int64]int) ([]Agent, map[int64]int) {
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
		var agentOpinions []Opinion
		// Order of opinions preserved in the order of the topics from input
		for _, t := range in.Topics {
			agentOpinions = append(agentOpinions, Opinion{
				Value:      sAgent.Opinions[t.Key].Value,
				Confidence: sAgent.Opinions[t.Key].Confidence,
			})
		}
		agents = append(agents, Agent{
			ID:             sAgent.AgentID,
			Node:           nodeIndex[sAgent.StartNode],
			Willingness:    sAgent.Willingness,
			Susceptibility: sAgent.Susceptibility,
			Opinions:       agentOpinions,
		})
	}
	return agents, agentsMap
}

// buildViews returns an n x n grid of views. Pairs that aren't listed in the
// input are strangers: familiarity 0, judgement 0.
func buildViews(in *api.Input, agentIndex map[int64]int) [][]View {
	// Grid of how everyone sees each other
	n := len(agentIndex)
	views := make([][]View, n)
	for i := range views {
		views[i] = make([]View, n)
	}

	// Add values
	for _, r := range in.Relationships {
		verPos := agentIndex[r.ObserverID]
		veePos := agentIndex[r.ObserveeID]
		views[verPos][veePos] = View{
			Familiarity: r.Familiarity,
			Judgement:   r.Judgement,
		}
	}
	return views
}
