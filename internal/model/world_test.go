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

        if got, want := w.Nodes[0].Neighbours, []int{2, 4}; !slices.Equal(got, want) {
                t.Errorf("node 10 neighbours = %v, want %v", got, want)
        }
        if got, want := w.Agents[2].Node, 1; got != want {
                t.Errorf("agent 104 node = %d, want %d", got, want)
        }
        if got, want := w.Agents[0].Opinions[0], (Opinion{Value: 0.6, Confidence: 0.8}); got != want {
                t.Errorf("agent 101 economy = %v, want %v", got, want)
        }
        if got, want := w.Views[0][1], (View{Familiarity: 0.9, Judgement: 0.6}); got != want {
                t.Errorf("view 101->102 = %v, want %v", got, want)
        }
}
