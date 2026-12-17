package model

import "engine/internal/api"

// The three functions below each return one frame's rows, built from the
// world as it is at the end of that frame. Loop in position order (agents,
// then opinions or observees) so the output is always in the same order.
// Rows use ids (Agent.ID, Location.ID, Opinion.ID), never positions.

// LocationStates returns one row per agent: where they are now.
func LocationStates(w *World, frame int) []api.LocationState {
	var rows []api.LocationState
	for _, a := range w.Agents {
		rows = append(rows, api.LocationState{
			AgentID:    a.ID,
			LocationID: w.Locations[a.Location].ID,
			Frame:      frame,
		})
	}
	return rows
}

// OpinionStates returns one row per agent per opinion: their value and
// confidence on it now.
func OpinionStates(w *World, frame int) []api.OpinionState {
	var rows []api.OpinionState
	for _, a := range w.Agents {
		for i, o := range a.Opinions {
			rows = append(rows, api.OpinionState{
				AgentID:    a.ID,
				OpinionID:  w.Opinions[i].ID,
				Value:      o.Value,
				Confidence: o.Confidence,
				Frame:      frame,
			})
		}
	}
	return rows
}

func RelationStates(w *World, frame int) []api.RelationState {
	var rows []api.RelationState
	for i := range w.Agents {
		for j := range w.Agents {
			if i == j {
				continue
			}
			rows = append(rows, api.RelationState{
				Observer:    w.Agents[i].ID,
				Observee:    w.Agents[j].ID,
				Frame:       frame,
				Familiarity: w.Relations[i][j].Familiarity,
				Judgement:   w.Relations[i][j].Judgement,
			})
		}
	}
	return rows
}
