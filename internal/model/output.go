package model

import "engine/internal/api"

// FrameRows returns one row per agent: where everyone is right now, at the
// end of the given frame. Agents in one of this frame's interactions get its id.
func FrameRows(w *World, frame int, interactions []Interaction) []api.FrameRow {
	agentInterIDs := make([]*int64, len(w.Agents))
	for _, inter := range interactions {
		id := inter.ID
		agentInterIDs[inter.A] = &id
		agentInterIDs[inter.B] = &id
	}

	var rows []api.FrameRow
	for i, a := range w.Agents {
		rows = append(rows, api.FrameRow{
			Frame:          int64(frame),
			Agent_id:       a.ID,
			Node:           w.Nodes[a.Node].ID,
			Interaction_id: agentInterIDs[i],
		})
	}
	return rows
}

// InteractionRows returns one row per interaction this frame, with both
// agents' views of each other and their opinions on every topic as they are now
func InteractionRows(w *World, frame int, interactions []Interaction) []api.InteractionRow {
	// TODO (step 7):
	// 1. For each interaction, build an api.InteractionRow:
	//    Interaction_id, Frame, Agent_1 and Agent_2 (the original ids,
	//    w.Agents[in.A].ID, not the positions), and Topics (a one-item list
	//    holding the topic's key from w.Topics).
	var apiInterations []api.InteractionRow
	for _, inter := range interactions {
		apiInterations = append(apiInterations, api.InteractionRow{
			Interaction_id: inter.ID,
			Frame:          int64(frame),
			Agent_1:        w.Agents[inter.A].ID,
			Agent_2:        w.Agents[inter.B].ID,
			Topics:         []string{w.Topics[inter.Topic]},
			A1_sees_A2: api.OutputView{
				Familiarity: w.Views[inter.A][inter.B].Familiarity,
				Judgement:   w.Views[inter.A][inter.B].Judgement,
			},
			A2_sees_A1: api.OutputView{
				Familiarity: w.Views[inter.B][inter.A].Familiarity,
				Judgement:   w.Views[inter.B][inter.A].Judgement,
			},
		})
	}
	// 2. A1_sees_A2 is w.Views[A][B], A2_sees_A1 is w.Views[B][A]; use viewOut.
	// 3. A1_opinions and A2_opinions: use opinionsOut.
	return nil
}

// viewOut converts a View to its output shape.
func viewOut(v View) api.OutputView {
	// TODO (step 7): copy the two fields.
	return api.OutputView{}
}

// opinionsOut returns agent a's opinions on every topic, keyed by topic key.
func opinionsOut(w *World, a int) map[string]api.OutputOpinion {
	// TODO (step 7): one entry per topic. Opinions[i] goes with w.Topics[i].
	return nil
}
