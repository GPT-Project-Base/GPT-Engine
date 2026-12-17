package model

import "math"

// Opinons in.Topic move toward each other, and their views of each other drift.
// Every formula uses the values from BEFORE the interaction, for both agents.
func applyInteraction(w *World, in Interaction) {
	oldO1 := w.Agents[in.A].Opinions[in.Topic]
	oldO2 := w.Agents[in.B].Opinions[in.Topic]
	s1 := w.Agents[in.A].Susceptibility
	s2 := w.Agents[in.B].Susceptibility

	newO1Value := newOpinion(oldO1, oldO2.Value, s1)
	newO2Value := newOpinion(oldO2, oldO1.Value, s2)

	similarity := 1 - math.Abs(oldO1.Value-oldO2.Value)

	w.Agents[in.A].Opinions[in.Topic].Value = newO1Value
	w.Agents[in.B].Opinions[in.Topic].Value = newO2Value

	w.Views[in.A][in.B] = updateView(w.Views[in.A][in.B], similarity)
	w.Views[in.B][in.A] = updateView(w.Views[in.B][in.A], similarity)
}

func newOpinion(own Opinion, other, susceptibility float64) float64 {
	newValue := own.Value + susceptibility*(1-own.Confidence)*(other-own.Value)
	return clamp(newValue, -1, 1)
}

func updateView(v View, similarity float64) View {
	// familiarityGain and judgementRate come from step.go
	v = View{
		Familiarity: v.Familiarity + familiarityGain*(1-v.Familiarity),
		Judgement:   v.Judgement + judgementRate*(similarity-v.Judgement),
	}
	return v
}

func clamp(x, lo, hi float64) float64 {
	x = max(x, lo)
	x = min(x, hi)
	return x
}
