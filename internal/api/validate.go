package api

import (
	"cmp"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// - Relationships: observer and observee both exist and differ; each (observer, observee) pair appears once; familiarity in [0, 1]; judgement in [−1, 1].

const (
	maxNameLen     = 100
	maxSeed        = 1<<53 - 1 // largest 64 bit integer
	maxFramesLimit = 100000
	maxTopics      = 10
	maxLabelLen    = 50
	maxNodes       = 200
	maxAgents      = 1000
)

var (
	topicKeyRE = regexp.MustCompile(`^[a-z][a-z0-9_]{0,31}$`)
	nodeTypes  = []string{"home", "workplace", "third_space"}
)

func Validate(in *Input) []string {
	var violations []string

	violations = append(violations, CheckConfig(in)...)
	violations = append(violations, CheckTopics(in)...)
	violations = append(violations, CheckNodes(in)...)
	violations = append(violations, CheckAgents(in)...)
	// violations = append(violations, CheckRelationships(in)...)

	return violations
}

// HELPER FUNCTIONS
// HELPER FUNCTIONS
// HELPER FUNCTIONS
func appendViolation(vs []string, v string) []string {
	if v != "" {
		vs = append(vs, v)
	}
	return vs
}
func inRange[T cmp.Ordered](val, low, high T) bool {
	return val >= low && val <= high
}

// Checks list sizes
func countRange(path string, n, low, high int) string {
	if !inRange(n, low, high) {
		return fmt.Sprintf("%s: must have %d...%d entries, got %d", path, low, high, n)
	}
	return ""
}

// Checks if a number is within a range
func unitRange(path string, n, low, high float64) string {
	if !inRange(n, low, high) {
		return fmt.Sprintf("%s: must be in [%g, %g], got %g", path, low, high, n)
	}
	return ""
}

// Checks the sizes of strings
func textRange(path, s string, low, high int) string {
	if n := utf8.RuneCountInString(s); !inRange(n, low, high) {
		return fmt.Sprintf("%s: must be %d..%d characters, got %d", path, low, high, n)
	}
	return ""
}

// END HELPER FUNCTIONS
// END HELPER FUNCTIONS
// END HELPER FUNCTIONS

func CheckConfig(in *Input) []string {
	var v []string

	// Check name
	v = appendViolation(v, textRange("name", in.Name, 1, maxNameLen))

	// Check seed
	if !inRange(in.Seed, 0, maxSeed) {
		result := fmt.Sprintf("seed: must be 0..%d, got %d", int64(maxSeed), in.Seed)
		v = appendViolation(v, result)
	}

	// Check frames
	v = appendViolation(v, unitRange("max_frames", float64(in.MaxFrames), 1, maxFramesLimit))

	return v
}

func CheckTopics(in *Input) []string {
	var v []string

	// Check count
	v = appendViolation(v, countRange("topics", len(in.Topics), 1, maxTopics))

	// Check keys
	seen := map[string]bool{}
	for i, topic := range in.Topics {
		path := fmt.Sprintf("topics[%d]", i)
		if !topicKeyRE.MatchString(topic.Key) { // Check for valid keys
			result := fmt.Sprintf("%s.key: must match %s, got %q", path, topicKeyRE, topic.Key)
			v = appendViolation(v, result)
		} else if seen[topic.Key] { // Check for duplicate keys
			result := fmt.Sprintf("%s.key: duplicate key %q", path, topic.Key)
			v = appendViolation(v, result)
		} else {
			seen[topic.Key] = true
		}
		// Check for the length of the label
		v = appendViolation(v, textRange(path+".label", topic.Label, 1, maxLabelLen))
	}

	return v
}

func CheckNodes(in *Input) []string {
	var v []string

	// Check count
	v = appendViolation(v, countRange("nodes", len(in.Nodes), 1, maxNodes))

	seenIDs := map[int64]int{}
	for i, node := range in.Nodes {
		path := fmt.Sprintf("nodes[%d]", i)

		// Check node ID size
		if !inRange(node.NodeID, 0, maxSeed) {
			result := fmt.Sprintf("%s.node_id: must be 0..%d, got %d", path, int64(maxSeed), node.NodeID)
			v = appendViolation(v, result)
		}

		// Check ID uniqueness
		if _, dup := seenIDs[node.NodeID]; dup {
			result := fmt.Sprintf("%s.node_id: duplicate id %d", path, node.NodeID)
			v = appendViolation(v, result)
		} else {
			seenIDs[node.NodeID] = i
		}

		// Check node name length
		v = appendViolation(v, textRange(path+".name", node.Name, 1, maxNameLen))

		// Check node type
		if !slices.Contains(nodeTypes, node.Type) {
			result := fmt.Sprintf("%s.type: must be one of %s, got %q", path, strings.Join(nodeTypes, ", "), node.Type)
			v = appendViolation(v, result)
		}

	}
	for i, node := range in.Nodes {
		// Check connections
		seenCons := map[int64]bool{}
		for j, con := range node.Connected {
			conPath := fmt.Sprintf("nodes[%d].connected[%d]", i, j)
			k, known := seenIDs[con]
			switch {
			// Connected to itself
			case con == node.NodeID:
				result := fmt.Sprintf("%s: self-loop: node %d lists itself", conPath, con)
				v = appendViolation(v, result)
			// Duplicate nodes
			case seenCons[con]:
				result := fmt.Sprintf("%s: duplicate neighbour %d", conPath, con)
				v = appendViolation(v, result)
			// Unknown node
			case !known:
				result := fmt.Sprintf("%s: unknown node %d", conPath, con)
				v = appendViolation(v, result)
			// Check both way connections
			case !slices.Contains(in.Nodes[k].Connected, node.NodeID):
				result := fmt.Sprintf("%s: edge %d->%d has no reverse edge", conPath, node.NodeID, con)
				v = appendViolation(v, result)
			}
			seenCons[con] = true
		}
	}
	return v
}

func CheckAgents(in *Input) []string {
	var v []string

	v = appendViolation(v, countRange("agents", len(in.Agents), 1, maxAgents))

	seen := map[int64]bool{}
	nodeIDs := map[int64]bool{}
	for _, node := range in.Nodes {
		nodeIDs[node.NodeID] = true
	}
	topicKeys := map[string]bool{}
	for _, topic := range in.Topics {
		topicKeys[topic.Key] = true
	}
	for i, agent := range in.Agents {
		path := fmt.Sprintf("agents[%d]", i)

		// Check id length
		if !inRange(agent.AgentID, 0, maxSeed) {
			result := fmt.Sprintf("%s.agent_id: must be 0..%d, got %d", path, int64(maxSeed), agent.AgentID)
			v = appendViolation(v, result)
		}

		// Check id uniqueness
		if seen[agent.AgentID] {
			result := fmt.Sprintf("%s.agent_id: duplicate id %d", path, agent.AgentID)
			v = appendViolation(v, result)
		} else {
			seen[agent.AgentID] = true
		}

		// Check name length
		v = appendViolation(v, textRange(path+".name", agent.Name, 1, maxNameLen))

		// Check node existance
		if !nodeIDs[agent.StartNode] {
			result := fmt.Sprintf("%s.start_node: unknown node %d", path, agent.StartNode)
			v = appendViolation(v, result)
		}

		// Check ranges
		v = appendViolation(v, unitRange(path+".willingness", agent.Willingness, 0, 1))
		v = appendViolation(v, unitRange(path+".susceptibility", agent.Susceptibility, 0, 1))

		// Check that all topics have an opinion
		for _, globalTopic := range in.Topics {
			if _, ok := agent.Opinions[globalTopic.Key]; !ok {
				result := fmt.Sprintf("%s.opinions.%s: missing", path, globalTopic.Key)
				v = appendViolation(v, result)
			}
		}

		// Check that all topics are valid and have correct values
		for _, agentTopic := range slices.Sorted(maps.Keys(agent.Opinions)) {
			opinionPath := path + ".opinions." + agentTopic
			if !topicKeys[agentTopic] {
				result := fmt.Sprintf("%s: unknown topic %q", opinionPath, agentTopic)
				v = appendViolation(v, result)
				continue
			}
			opinionValues := agent.Opinions[agentTopic]
			v = appendViolation(v, unitRange(opinionPath+".value", opinionValues.Value, -1, 1))
			v = appendViolation(v, unitRange(opinionPath+".confidence", opinionValues.Confidence, 0, 1))
		}
	}

	return v
}

// func CheckRelationships(in *Input) []string {
// 	var v []string
//
// 	agents := map[int64]bool{}
// 	for _, agent := range in.Agents {
// 		agents[agent.AgentID] = true
// 	}
// 	for i, relation := range in.Relationships {
// 		path := fmt.Sprintf("relationships[%d]", i)
//
// 		// Check if both exist
// 		if agents[relation.ObserveeID] {
// 			result := fmt.Sprintf("%s.observee: unknown agent id %d", path, relation.ObserveeID)
// 			v = appendViolation(v, result)
// 		}
// 		if agents[relation.ObserverID] {
// 			result := fmt.Sprintf("%s.observer: unknown agent id %d", path, relation.ObserverID)
// 			v = appendViolation(v, result)
// 		}
//
// 		// Check if different
// 		if relation.ObserveeID == relation.ObserverID {
// 			result := fmt.Sprintf("%s.observee: must differ from observer (%d)", path, relation.ObserverID)
// 			v = appendViolation(v, result)
// 		}
// 	}
//
// 	return v
// }
