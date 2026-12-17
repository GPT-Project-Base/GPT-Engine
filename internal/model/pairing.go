package model

import (
	"math/rand/v2"
	"slices"
)

type Interaction struct {
	ID      int64
	A       int
	B       int
	Opinion int
}

// groupByLocation returns, for each location position, the positions of the agents
// standing there, in position order. Locations with nobody there get an empty list.
func groupByLocation(w *World) [][]int {
	agentsAt := make([][]int, len(w.Locations))

	for i, a := range w.Agents {
		agentsAt[a.Location] = append(agentsAt[a.Location], i)
	}

	return agentsAt
}

// pairAgents pairs up agents who share a location. Each pair is {chooser, partner}.
// With an odd number at a location, one agent is left out.
func pairAgents(w *World, rng *rand.Rand) [][2]int {
	var pairs [][2]int
	groups := groupByLocation(w)
	for _, group := range groups {
		if len(group) < 2 {
			continue
		}
		rng.Shuffle(len(group), func(i, j int) {
			group[i], group[j] = group[j], group[i]
		})
		for len(group) >= 2 {
			chooser := group[0]
			group = group[1:]
			partnerPos := pickPartner(w, rng, chooser, group)
			partner := group[partnerPos]
			group = slices.Delete(group, partnerPos, partnerPos+1)
			pairs = append(pairs, [2]int{chooser, partner})
		}
	}
	return pairs
}

// pickPartner chooses one of candidates for agent a with a weighted random
// pick, and returns its index in candidates (not the agent's position).
func pickPartner(w *World, rng *rand.Rand, a int, candidates []int) int {
	// Think of all of this as making a wheel of fortune, where each canidate
	// have a section of the wheel, with some having bigger than others, and
	// choosing a random point from that wheel (target)
	weights := make([]float64, len(candidates))
	total := 0.0
	for i, c := range candidates {
		weights[i] = basePairWeight +
			(w.Relations[a][c].Familiarity+w.Relations[c][a].Familiarity)/2
		total += weights[i]
	}

	target := rng.Float64() * total

	sum := 0.0
	for i := range candidates {
		sum += weights[i]
		if target < sum {
			return i
		}
	}

	return len(candidates) - 1
}

// decideInteractions decides which pairs talk and what about. Ids are handed
// out in pair order, starting at nextID.
func decideInteractions(w *World, rng *rand.Rand, pairs [][2]int, nextID int64) []Interaction {
	var interactions []Interaction

	for _, p := range pairs {
		if rng.Float64() < w.Agents[p[0]].Willingness*w.Agents[p[1]].Willingness {
			interactions = append(interactions, Interaction{
				ID:      nextID,
				A:       p[0],
				B:       p[1],
				Opinion: rng.IntN(len(w.Opinions)),
			})
			nextID++
		}
	}

	return interactions
}
