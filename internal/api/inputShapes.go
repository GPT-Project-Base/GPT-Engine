package api

// Input is the setup the engine starts from: the API's init response
// (for now read from a file with --in).
type Input struct {
	Name           string          `json:"name"`
	Seed           int64           `json:"seed"`
	MaxFrames      uint            `json:"max_frames"`
	Opinions       []InputOpinion  `json:"opinions"`
	OpinionStates  []OpinionState  `json:"opinion_states"` // each agent's starting value and confidence per opinion
	Locations      []InputLocation `json:"locations"`
	LocationStates []LocationState `json:"location_states"` // each agent's starting location
	Agents         []InputAgent    `json:"agents"`
	Relations      []RelationState `json:"relation_states"`
}

// InputOpinion is one topic agents hold opinions on.
type InputOpinion struct {
	ID    uint   `json:"id"`
	Topic string `json:"topic"`
}

// InputLocation is a place agents move between. Links are location ids.
type InputLocation struct {
	ID    uint   `json:"id"`
	Links []uint `json:"links"`
}

// InputAgent is one individual.
type InputAgent struct {
	ID             uint    `json:"id"`
	Name           string  `json:"name"`
	Susceptibility float64 `json:"susceptibility"`
	Willingness    float64 `json:"willingness"`
}
