package model

import (
	"engine/internal/api"
	"slices"
)

// clusterGap: in one opinion's sorted values, a step strictly larger than
// this starts a new cluster.
const clusterGap = 0.1

// Metrics summarizes the world as it is at the end of the given frame.
// Sums run in position order, so the result is the same on every run.
func Metrics(w *World, frame, interactions int) api.MetricsRow {
	row := api.MetricsRow{Frame: frame, Interactions: interactions}

	n := len(w.Agents)
	if n > 1 {
		var sumF, sumJ float64
		for i := range n {
			for j := range n {
				if i != j {
					sumF += w.Relations[i][j].Familiarity
					sumJ += w.Relations[i][j].Judgement
				}
			}
		}
		pairs := float64(n * (n - 1))
		row.MeanFamiliarity = sumF / pairs
		row.MeanJudgement = sumJ / pairs
	}

	values := make([]float64, n)
	for o := range w.Opinions {
		for i, a := range w.Agents {
			values[i] = a.Opinions[o].Value
		}
		row.Opinions = append(row.Opinions, opinionMetrics(values))
	}
	return row
}

// opinionMetrics returns the mean, variance, min, max and cluster count of
// the values. Validation guarantees at least one agent.
func opinionMetrics(values []float64) api.OpinionMetrics {
	if len(values) == 0 {
		return api.OpinionMetrics{}
	}

	n := float64(len(values))
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	mean := sum / n

	sq := 0.0
	for _, v := range values {
		d := v - mean
		sq += d * d
	}

	sorted := slices.Clone(values)
	slices.Sort(sorted)
	clusters := 1
	for i := 1; i < len(sorted); i++ {
		if sorted[i]-sorted[i-1] > clusterGap {
			clusters++
		}
	}

	return api.OpinionMetrics{
		Mean:     mean,
		Variance: sq / n,
		Min:      sorted[0],
		Max:      sorted[len(sorted)-1],
		Clusters: clusters,
	}
}
