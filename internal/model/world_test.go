package model

import (
	"engine/internal/api"
	"slices"
	"testing"
)

func TestBuildWorld(t *testing.T) {
	in, err := api.ReadInputFile("../../testdata/baseline.json")
	if err != nil {
		t.Fatal(err)
	}
	w := BuildWorld(in)

	if got, want := w.Locations[0].Links, []int{2, 4}; !slices.Equal(got, want) {
		t.Errorf("location 10 links = %v, want %v", got, want)
	}
	if got, want := w.Agents[2].Location, 1; got != want {
		t.Errorf("agent 104 location = %d, want %d", got, want)
	}
	if got, want := w.Agents[0].Opinions[0], (OpinionState{Value: 0.6, Confidence: 0.8}); got != want {
		t.Errorf("agent 101 economy = %v, want %v", got, want)
	}
	if got, want := w.Relations[0][1], (Relation{Familiarity: 0.9, Judgement: 0.6}); got != want {
		t.Errorf("relation 101->102 = %v, want %v", got, want)
	}
}
