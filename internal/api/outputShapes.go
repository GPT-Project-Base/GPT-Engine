package api

// Output is the whole file.
type Output struct {
	Seed               int64            `json:"seed"`
	Status             string           `json:"status"`
	Latest_frame       int64            `json:"latest_frame"`
	Latest_interaction int64            `json:"latest_interaction"`
	Error              *string          `json:"error"`
	Frames             []FrameRow       `json:"frames"`
	Interactions       []InteractionRow `json:"interactions"`
}

type FrameRow struct {
	Frame          int64  `json:"frame"`
	Agent_id       int64  `json:"agent_id"`
	Node           int64  `json:"node"`
	Interaction_id *int64 `json:"interaction_id"`
}

type InteractionRow struct {
	Interaction_id int64                    `json:"interaction_id"`
	Frame          int64                    `json:"frame"`
	Agent_1        int64                    `json:"agent_1"`
	Agent_2        int64                    `json:"agent_2"`
	Topics         []string                 `json:"topics"`
	A1_sees_A2     OutputView               `json:"a1_sees_a2"`
	A2_sees_A1     OutputView               `json:"a2_sees_a1"`
	A1_opinions    map[string]OutputOpinion `json:"a1_opinions"`
	A2_opinions    map[string]OutputOpinion `json:"a2_opinions"`
}

type OutputView struct {
	Familiarity float64 `json:"familiarity"`
	Judgement   float64 `json:"judgement"`
}

type OutputOpinion struct {
	Value      float64 `json:"value"`
	Confidence float64 `json:"confidence"`
}
