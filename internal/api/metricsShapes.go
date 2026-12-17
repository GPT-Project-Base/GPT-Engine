package api

// MetricsRow is one frame's line in the metrics CSV.
type MetricsRow struct {
	Frame           int
	Interactions    int              // interactions during this frame
	Opinions        []OpinionMetrics // one per opinion, in the order of the opinions
	MeanFamiliarity float64          // over every ordered pair of different agents
	MeanJudgement   float64
}

// OpinionMetrics summarizes every agent's value on one opinion (topic).
type OpinionMetrics struct {
	Mean     float64
	Variance float64 // population variance (divide by n): the polarization measure
	Min      float64
	Max      float64
	Clusters int // groups of sorted values split by gaps over 0.1
}
