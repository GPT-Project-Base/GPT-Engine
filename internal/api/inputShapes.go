package api

type Input struct {
	Name          string              `json:"name"`
	Seed          int64               `json:"seed"`
	Topics        []InputTopic        `json:"topics"`
	Nodes         []InputNode         `json:"nodes"`
	People        []InputPerson       `json:"people"`
	Relationships []InputRelationship `json:"relationships"`
}

type InputTopic struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

type InputNode struct {
	NodeID    int64        `json:"node_id"`
	Name      string       `json:"name"`
	Type      string       `json:"type"`
	Connected []int64      `json:"connected"`
}

type InputPerson struct {
	PersonID        int64                   `json:"person_id"`
	Name            string                  `json:"name"`
	StartNode       int64                   `json:"start_node"`
	Characteristics Characteristics         `json:"characteristics"`
	Opinions        map[string]InputOpinion `json:"opinions"`
}

type Characteristics struct {
	Willingness    float64 `json:"willingness"`
	Susceptibility float64 `json:"susceptibility"`
}

type InputOpinion struct {
	Value      float64 `json:"value"`
	Confidence float64 `json:"confidence"`
}

type InputRelationship struct {
	ObserverID  int64   `json:"observer"`
	ObserveeID  int64   `json:"observee"`
	Familiarity float64 `json:"familiarity"`
	Judgement   float64 `json:"judgement"`
}
