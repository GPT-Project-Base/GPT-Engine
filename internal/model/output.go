package model

import "engine/internal/api"

// This lives in model, not api, because model already imports api. If api
// imported model back, Go would refuse to compile (import cycle).

// FrameRows returns one row per agent: where everyone is right now, at the
// end of the given frame.
func FrameRows(w *World, frame int) []api.FrameRow {
	// TODO: loop over w.Agents and build one row each.
	// - Agent.Node is a position in w.Nodes. The file needs the node's ID.
	// - Agents are already sorted by ID, so the rows are too.
	// - No interactions yet, so leave interaction_id as null.
	return nil
}
