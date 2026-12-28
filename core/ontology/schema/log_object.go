package schema

// HostObjectTypeDef describes the capabilities the embedding application must
// attest to. It never contains a table name, query or executable accessor.
type HostObjectTypeDef struct {
	Namespace  string                  `yaml:"namespace" json:"namespace"`
	ObjectType string                  `yaml:"object_type" json:"object_type"`
	Properties map[string]HostStateDef `yaml:"properties" json:"properties"`
}

type HostStateDef struct {
	Enum     []string `yaml:"enum" json:"enum"`
	Initial  bool     `yaml:"initial" json:"initial"`
	OnChange bool     `yaml:"on_change" json:"on_change"`
	// Pins the value and evidence of an accepted candidate through retirement.
	Acceptance *AcceptanceDef `yaml:"acceptance,omitempty" json:"acceptance,omitempty"`
}

type AcceptanceDef struct {
	Accepted   string `yaml:"accepted" json:"accepted"`
	Superseded string `yaml:"superseded" json:"superseded"`
}

type LogSource struct {
	Namespace  string `yaml:"namespace" json:"namespace"`
	ObjectType string `yaml:"object_type" json:"object_type"`
	Property   string `yaml:"property" json:"property"`
}
type LogCapture struct {
	Initial  bool `yaml:"initial" json:"initial"`
	OnChange bool `yaml:"on_change" json:"on_change"`
}
type LogTransition struct {
	From string `yaml:"from" json:"from"`
	To   string `yaml:"to" json:"to"`
}
type LogSemantics struct {
	TerminalValues    []string        `yaml:"terminal_values,omitempty" json:"terminal_values,omitempty"`
	ReworkTransitions []LogTransition `yaml:"rework_transitions,omitempty" json:"rework_transitions,omitempty"`
}
type LogObjectTypeDef struct {
	ID             string       `yaml:"id" json:"id"`
	Version        string       `yaml:"version" json:"version"`
	Kind           string       `yaml:"kind" json:"kind"`
	Source         LogSource    `yaml:"source" json:"source"`
	Capture        LogCapture   `yaml:"capture" json:"capture"`
	ReadPolicy     string       `yaml:"read_policy" json:"read_policy"`
	RetentionClass string       `yaml:"retention_class,omitempty" json:"retention_class,omitempty"`
	Semantics      LogSemantics `yaml:"semantics,omitempty" json:"semantics,omitempty"`
}

func (d LogObjectTypeDef) HistoryLink() string { return "history_" + d.ID }
