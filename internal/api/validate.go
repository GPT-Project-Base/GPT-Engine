package api

import (
	"cmp"
	"fmt"
	"slices"
	"unicode/utf8"
)

const (
	maxNameLen     = 100
	maxID          = 1<<53 - 1 // largest integer a float64 (JS, Godot) holds exactly
	maxFramesLimit = 100000
	maxOpinions    = 10
	maxTopicLen    = 50
	maxLocations   = 200
	maxAgents      = 1000
)

// Validate checks the whole input and returns every problem it finds.
func Validate(in *Input) []string {
	var violations []string

	violations = append(violations, CheckProject(in)...)
	violations = append(violations, CheckOpinions(in)...)
	violations = append(violations, CheckLocations(in)...)
	violations = append(violations, CheckAgents(in)...)
	violations = append(violations, CheckLocationStates(in)...)
	violations = append(violations, CheckOpinionStates(in)...)
	violations = append(violations, CheckRelations(in)...)

	return violations
}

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

// Checks an id is at most maxID
func idRange(path string, id uint) string {
	if id > maxID {
		return fmt.Sprintf("%s: must be at most %d, got %d", path, uint(maxID), id)
	}
	return ""
}

// END HELPER FUNCTIONS

// CheckProject checks the top level: name, seed, max_frames.
func CheckProject(in *Input) []string {
	var v []string

	v = appendViolation(v, textRange("name", in.Name, 1, maxNameLen))
	if !inRange(in.Seed, 0, maxID) {
		v = appendViolation(v, fmt.Sprintf("seed: must be 0..%d, got %d", int64(maxID), in.Seed))
	}
	if !inRange(in.MaxFrames, 1, maxFramesLimit) {
		v = appendViolation(v, fmt.Sprintf("max_frames: must be 1..%d, got %d", maxFramesLimit, in.MaxFrames))
	}

	return v
}

// CheckOpinions checks the opinions (topics): count, ids, topic text.
func CheckOpinions(in *Input) []string {
	var v []string

	v = appendViolation(v, countRange("opinions", len(in.Opinions), 1, maxOpinions))

	seenIDs := map[uint]bool{}
	seenTopics := map[string]bool{}
	for i, op := range in.Opinions {
		path := fmt.Sprintf("opinions[%d]", i)
		v = appendViolation(v, idRange(path+".id", op.ID))
		if seenIDs[op.ID] {
			v = appendViolation(v, fmt.Sprintf("%s.id: duplicate id %d", path, op.ID))
		}
		seenIDs[op.ID] = true

		v = appendViolation(v, textRange(path+".topic", op.Topic, 1, maxTopicLen))
		if op.Topic != "" && seenTopics[op.Topic] {
			v = appendViolation(v, fmt.Sprintf("%s.topic: duplicate topic %q", path, op.Topic))
		}
		seenTopics[op.Topic] = true
	}

	return v
}

// CheckLocations checks the locations: count, ids, and links (no self-links,
// no duplicates, only known locations, and every link goes both ways).
func CheckLocations(in *Input) []string {
	var v []string

	v = appendViolation(v, countRange("locations", len(in.Locations), 1, maxLocations))

	seenIDs := map[uint]int{}
	for i, loc := range in.Locations {
		path := fmt.Sprintf("locations[%d]", i)
		v = appendViolation(v, idRange(path+".id", loc.ID))
		if _, dup := seenIDs[loc.ID]; dup {
			v = appendViolation(v, fmt.Sprintf("%s.id: duplicate id %d", path, loc.ID))
		} else {
			seenIDs[loc.ID] = i
		}
	}

	for i, loc := range in.Locations {
		seenLinks := map[uint]bool{}
		for j, link := range loc.Links {
			linkPath := fmt.Sprintf("locations[%d].links[%d]", i, j)
			k, known := seenIDs[link]
			switch {
			case link == loc.ID:
				v = appendViolation(v, fmt.Sprintf("%s: self-link: location %d lists itself", linkPath, link))
			case seenLinks[link]:
				v = appendViolation(v, fmt.Sprintf("%s: duplicate link %d", linkPath, link))
			case !known:
				v = appendViolation(v, fmt.Sprintf("%s: unknown location %d", linkPath, link))
			case !slices.Contains(in.Locations[k].Links, loc.ID):
				v = appendViolation(v, fmt.Sprintf("%s: link %d->%d has no reverse link", linkPath, loc.ID, link))
			}
			seenLinks[link] = true
		}
	}

	return v
}

// CheckAgents checks the agents: count, ids, names, and the two traits.
func CheckAgents(in *Input) []string {
	var v []string

	v = appendViolation(v, countRange("agents", len(in.Agents), 1, maxAgents))

	seen := map[uint]bool{}
	for i, agent := range in.Agents {
		path := fmt.Sprintf("agents[%d]", i)
		v = appendViolation(v, idRange(path+".id", agent.ID))
		if seen[agent.ID] {
			v = appendViolation(v, fmt.Sprintf("%s.id: duplicate id %d", path, agent.ID))
		}
		seen[agent.ID] = true

		v = appendViolation(v, textRange(path+".name", agent.Name, 1, maxNameLen))
		v = appendViolation(v, unitRange(path+".susceptibility", agent.Susceptibility, 0, 1))
		v = appendViolation(v, unitRange(path+".willingness", agent.Willingness, 0, 1))
	}

	return v
}

// agentIDs returns the set of agent ids, so each check can look them up.
func agentIDs(in *Input) map[uint]bool {
	ids := map[uint]bool{}
	for _, a := range in.Agents {
		ids[a.ID] = true
	}
	return ids
}

// CheckLocationStates checks that every agent starts at exactly one known
// location.
func CheckLocationStates(in *Input) []string {
	var v []string

	agents := agentIDs(in)
	locations := map[uint]bool{}
	for _, loc := range in.Locations {
		locations[loc.ID] = true
	}

	count := map[uint]int{}
	for i, s := range in.LocationStates {
		path := fmt.Sprintf("location_states[%d]", i)
		if !agents[s.AgentID] {
			v = appendViolation(v, fmt.Sprintf("%s.agent_id: unknown agent %d", path, s.AgentID))
		}
		if !locations[s.LocationID] {
			v = appendViolation(v, fmt.Sprintf("%s.location_id: unknown location %d", path, s.LocationID))
		}
		count[s.AgentID]++
		if count[s.AgentID] == 2 {
			v = appendViolation(v, fmt.Sprintf("%s.agent_id: agent %d has more than one starting location", path, s.AgentID))
		}
	}

	seen := map[uint]bool{}
	for i, a := range in.Agents {
		if !seen[a.ID] && count[a.ID] == 0 {
			v = appendViolation(v, fmt.Sprintf("agents[%d]: agent %d has no starting location", i, a.ID))
		}
		seen[a.ID] = true
	}

	return v
}

// CheckOpinionStates checks the starting opinions: known agent and opinion,
// value and confidence in range, and exactly one state per agent per opinion.
func CheckOpinionStates(in *Input) []string {
	var v []string

	agents := agentIDs(in)
	opinions := map[uint]bool{}
	for _, op := range in.Opinions {
		opinions[op.ID] = true
	}

	type key struct{ agent, opinion uint }
	have := map[key]bool{}
	for i, s := range in.OpinionStates {
		path := fmt.Sprintf("opinion_states[%d]", i)
		if !agents[s.AgentID] {
			v = appendViolation(v, fmt.Sprintf("%s.agent_id: unknown agent %d", path, s.AgentID))
		}
		if !opinions[s.OpinionID] {
			v = appendViolation(v, fmt.Sprintf("%s.opinion_id: unknown opinion %d", path, s.OpinionID))
		}
		k := key{s.AgentID, s.OpinionID}
		if have[k] {
			v = appendViolation(v, fmt.Sprintf("%s: duplicate state for agent %d, opinion %d", path, s.AgentID, s.OpinionID))
		}
		have[k] = true
		v = appendViolation(v, unitRange(path+".value", s.Value, -1, 1))
		v = appendViolation(v, unitRange(path+".confidence", s.Confidence, 0, 1))
	}

	seen := map[uint]bool{}
	for i, a := range in.Agents {
		if seen[a.ID] {
			continue
		}
		seen[a.ID] = true
		for _, op := range in.Opinions {
			if !have[key{a.ID, op.ID}] {
				v = appendViolation(v, fmt.Sprintf("agents[%d]: agent %d has no opinion state for opinion %d", i, a.ID, op.ID))
			}
		}
	}

	return v
}

// CheckRelations checks the starting relations: known and different agents,
// each (observer, observee) pair once, values in range.
func CheckRelations(in *Input) []string {
	var v []string

	agents := agentIDs(in)
	type pair struct{ observer, observee uint }
	seen := map[pair]bool{}
	for i, r := range in.Relations {
		path := fmt.Sprintf("relations[%d]", i)
		if !agents[r.ObserverID] {
			v = appendViolation(v, fmt.Sprintf("%s.observer_id: unknown agent %d", path, r.ObserverID))
		}
		if !agents[r.ObserveeID] {
			v = appendViolation(v, fmt.Sprintf("%s.observee_id: unknown agent %d", path, r.ObserveeID))
		}
		if r.ObserverID == r.ObserveeID {
			v = appendViolation(v, fmt.Sprintf("%s.observee_id: must differ from observer_id (%d)", path, r.ObserverID))
		}
		p := pair{r.ObserverID, r.ObserveeID}
		if seen[p] {
			v = appendViolation(v, fmt.Sprintf("%s: duplicate relation %d->%d", path, r.ObserverID, r.ObserveeID))
		}
		seen[p] = true
		v = appendViolation(v, unitRange(path+".familiarity", r.Familiarity, 0, 1))
		v = appendViolation(v, unitRange(path+".judgement", r.Judgement, -1, 1))
	}

	return v
}
