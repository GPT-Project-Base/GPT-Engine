package model

import (
	"engine/internal/api"
	"math"
	"testing"
)

func TestOpinionMetrics(t *testing.T) {
	tests := []struct {
		name   string
		values []float64
		want   api.OpinionMetrics
	}{
		{"one agent", []float64{0.3}, api.OpinionMetrics{Mean: 0.3, Variance: 0, Min: 0.3, Max: 0.3, Clusters: 1}},
		{"opposite ends", []float64{1, -1}, api.OpinionMetrics{Mean: 0, Variance: 1, Min: -1, Max: 1, Clusters: 2}},
		// gaps of exactly 0.1 don't split; 0.5 -> 0.8 does
		{"gap rule", []float64{0.8, 0, 0.1, 0.5}, api.OpinionMetrics{Mean: 0.35, Variance: 0.1025, Min: 0, Max: 0.8, Clusters: 3}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := opinionMetrics(tc.values)
			if !near(got.Mean, tc.want.Mean) || !near(got.Variance, tc.want.Variance) ||
				got.Min != tc.want.Min || got.Max != tc.want.Max || got.Clusters != tc.want.Clusters {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestMetricsRelations(t *testing.T) {
	w := &World{
		Agents:    []Agent{{}, {}, {}},
		Relations: [][]Relation{{{}, {0.6, 0.3}, {}}, {{}, {}, {0.3, -0.3}}, {{}, {}, {}}},
	}
	got := Metrics(w, 4, 2)
	// 6 ordered pairs: familiarity (0.6 + 0.3) / 6, judgement (0.3 - 0.3) / 6
	if got.Frame != 4 || got.Interactions != 2 || !near(got.MeanFamiliarity, 0.15) || !near(got.MeanJudgement, 0) {
		t.Errorf("got %+v", got)
	}
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-12 }
