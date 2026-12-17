package model

import "math/rand/v2"

// The numbers behind the rules. Changing one changes every result.
const (
	moveChance      = 0.5
	basePairWeight  = 0.1 // so strangers can still be picked as partners
	familiarityGain = 0.1 // step 8: how much closer each interaction brings two agents
	judgementRate   = 0.2 // step 8: how fast judgement moves toward similarity
)

// For reproducability for random numbers
func NewRNG(seed int64) *rand.Rand {
	return rand.New(rand.NewPCG(uint64(seed), 0))
}

// Step advances the world by one frame. nextID is the id the frame's first
// interaction gets. It returns the frame's interactions, in pairing order.
func Step(w *World, rng *rand.Rand, nextID int64) []Interaction {
	pairs := pairAgents(w, rng)
	interactions := decideInteractions(w, rng, pairs, nextID)

	for _, inter := range interactions {
		applyInteraction(w, inter)
	}

	// Don't move if in interaction
	busy := make([]bool, len(w.Agents))
	for _, inter := range interactions {
		busy[inter.A] = true
		busy[inter.B] = true
	}
	moveAgents(w, rng, busy)

	return interactions
}

func moveAgents(w *World, rng *rand.Rand, busy []bool) {
	movements := make([]int, len(w.Agents))

	// Decide where to move
	for i := range w.Agents {
		if busy[i] {
			movements[i] = w.Agents[i].Node
			continue
		}
		movements[i] = chooseMove(w, rng, i)
	}

	// Move
	for i := range w.Agents {
		w.Agents[i].Node = movements[i]
	}
}

func chooseMove(w *World, rng *rand.Rand, a int) int {
	here := w.Agents[a].Node
	neighbours := w.Nodes[here].Neighbours
	if rng.Float64() < moveChance && len(neighbours) > 0 {
		return neighbours[rng.IntN(len(neighbours))]
	}
	return here
}
