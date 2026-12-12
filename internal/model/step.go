package model

import "math/rand/v2"

// The numbers behind the rules. Changing one changes every result.
const (
	moveChance = 0.5
)

// For reproducability for random numbers
func NewRNG(seed int64) *rand.Rand {
	return rand.New(rand.NewPCG(uint64(seed), 0))
}

// Step advances the world by one frame.
func Step(w *World, rng *rand.Rand) {
	moveAgents(w, rng)
}

func moveAgents(w *World, rng *rand.Rand) {
	movements := make([]int, len(w.Agents))

	// Decide where to move
	for i := range w.Agents {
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
