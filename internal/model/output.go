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
			Node:           w.Locations[a.Location].ID,
			Interaction_id: agentInterIDs[i],
		})
	}
	return rows
}

// InteractionRows returns one row per interaction this frame, with both
// agents' relations to each other and their opinions on every topic as they are now
func InteractionRows(w *World, frame int, interactions []Interaction) []api.InteractionRow {
	var apiInteractions []api.InteractionRow
	for _, inter := range interactions {
		apiInteractions = append(apiInteractions, api.InteractionRow{
			Interaction_id: inter.ID,
			Frame:          int64(frame),
			Agent_1:        w.Agents[inter.A].ID,
			Agent_2:        w.Agents[inter.B].ID,
			Topics:         []string{w.Opinions[inter.Opinion]},
			A1_sees_A2:     relationOut(w.Relations[inter.A][inter.B]),
			A2_sees_A1:     relationOut(w.Relations[inter.B][inter.A]),
			A1_opinions:    opinionsOut(w, inter.A),
			A2_opinions:    opinionsOut(w, inter.B),
		})
	}
	return apiInteractions
}

func relationOut(v Relation) api.OutputView {
	return api.OutputView{
		Familiarity: v.Familiarity,
		Judgement:   v.Judgement,
	}
}

// opinionsOut returns agent a's opinions on every topic, keyed by topic key.
func opinionsOut(w *World, a int) map[string]api.OutputOpinion {
	ops := map[string]api.OutputOpinion{}
	for i, o := range w.Opinions {
		ops[o] = api.OutputOpinion{
			Value:      w.Agents[a].Opinions[i].Value,
			Confidence: w.Agents[a].Opinions[i].Confidence,
		}
	}
	return ops
}
