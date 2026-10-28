// Package statemachine interprets declarative lifecycle state machines.
package statemachine

import "fmt"

type Definition struct {
	ID          string       `json:"id" yaml:"id"`
	Initial     string       `json:"initial" yaml:"initial"`
	States      []string     `json:"states" yaml:"states"`
	Transitions []Transition `json:"transitions" yaml:"transitions"`
	Terminal    []string     `json:"terminal,omitempty" yaml:"terminal,omitempty"`
}

type Transition struct {
	From   string `json:"from" yaml:"from"`
	On     string `json:"on" yaml:"on"`
	To     string `json:"to" yaml:"to"`
	Effect string `json:"effect,omitempty" yaml:"effect,omitempty"`
}

const EventAuto = "auto"

type EffectFunc func(payload any) error

type Engine struct{ effects map[string]EffectFunc }

func NewEngine() *Engine { return &Engine{effects: make(map[string]EffectFunc)} }

func (e *Engine) RegisterEffect(name string, fn EffectFunc) { e.effects[name] = fn }

type TransitionResult struct {
	From    string `json:"from"`
	To      string `json:"to"`
	Event   string `json:"event"`
	Effect  string `json:"effect,omitempty"`
	Chained bool   `json:"chained,omitempty"`
}

func (e *Engine) Apply(sm *Definition, current, event string, payload any) (*TransitionResult, error) {
	if sm == nil {
		return nil, fmt.Errorf("state_machine: nil definition")
	}
	tr := findTransition(sm, current, event)
	if tr == nil {
		return nil, fmt.Errorf("state machine %q: illegal transition from %q on %q", sm.ID, current, event)
	}
	if tr.Effect != "" {
		fn, ok := e.effects[tr.Effect]
		if !ok {
			return nil, fmt.Errorf("state machine %q: effect %q not registered", sm.ID, tr.Effect)
		}
		if err := fn(payload); err != nil {
			return nil, fmt.Errorf("state machine %q: effect %q failed: %w", sm.ID, tr.Effect, err)
		}
	}
	result := &TransitionResult{From: current, To: tr.To, Event: event, Effect: tr.Effect}
	if auto := findTransition(sm, tr.To, EventAuto); auto != nil {
		chained, err := e.Apply(sm, tr.To, EventAuto, payload)
		if err != nil {
			return nil, err
		}
		result.To = chained.To
		result.Chained = true
	}
	return result, nil
}

func (sm *Definition) IsTerminal(state string) bool {
	for _, terminal := range sm.Terminal {
		if terminal == state {
			return true
		}
	}
	return false
}

func findTransition(sm *Definition, from, on string) *Transition {
	for i := range sm.Transitions {
		if sm.Transitions[i].From == from && sm.Transitions[i].On == on {
			return &sm.Transitions[i]
		}
	}
	return nil
}
