package api

// Output is the whole file.
type Output struct {
	LocationStates []LocationState `json:"location_states"`
	OpinionStates  []OpinionState  `json:"opinion_states"`
	RelationStates []RelationState `json:"relation_states"`
}

type LocationState struct {
	AgentID    uint `json:"agent_id"`
	LocationID uint `json:"location_id"`
	Frame      int  `json:"frame"`
}

type OpinionState struct {
	AgentID    uint    `json:"agent_id"`
	OpinionID  uint    `json:"opinion_id"`
	Value      float64 `json:"value"`
	Confidence float64 `json:"confidence"`
	Frame      int     `json:"frame"`
}

type RelationState struct {
	ObserverID  uint    `json:"observer_id"`
	ObserveeID  uint    `json:"observee_id"`
	Frame       int     `json:"frame"`
	Familiarity float64 `json:"familiarity"`
	Judgement   float64 `json:"judgement"`
}
