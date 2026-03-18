package config

type Config struct {
	Name      string         `json:"name"`
	Topic     string         `json:"topic"`
	Emit      EmitConfig     `json:"emit"`
	Fixtures  []Fixture      `json:"fixtures"`
	Key       KeyConfig      `json:"key"`
	Payload   []PayloadField `json:"payload"`
	Mutations []Mutation     `json:"mutations"`
}

type EmitConfig struct {
	Mode   string `json:"mode"`   // "immediate" or "interval"
	WaitMs int    `json:"waitMs"` // only used for interval
	Count  int    `json:"count"`  // number of events to generate; defaults to len(fixtures) if 0
}

type Fixture map[string]any

type KeyConfig struct {
	Name string `json:"name"`
	Type string `json:"type"` // "int", "string"
	Kind string `json:"kind"` // "fixture"
}

type PayloadField struct {
	Name     string `json:"name"`
	Type     string `json:"type"`     // "int", "float", "string"
	Required bool   `json:"required"` // true/false
	Kind     string `json:"kind"`     // "fixture", "random_string", "static"

	// Optional (only used for static)
	Value any `json:"value,omitempty"`
}

type Mutation struct {
	Type        string  `json:"type"`                  // "duplicate_event", "remove_field"
	Field       string  `json:"field,omitempty"`       // used for remove_field
	Probability float64 `json:"probability,omitempty"` // 0.0 - 1.0
}