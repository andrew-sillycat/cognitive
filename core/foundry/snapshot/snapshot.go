// Package snapshot owns published ontology models: activation, atomic
// replacement, model-pack compatibility, import/export, verification and
// snapshot diffing. Other domains consume Provider rather than owning a
// second active-model store.
package snapshot

import (
	"sync/atomic"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

const (
	EngineOntologyVersion = "0.2.0"
	EngineMetamodelEpoch  = "cognitive-center-v0.2"
)

type Provider interface {
	CurrentModel() *schema.OntologyModel
}

type Live struct {
	model atomic.Pointer[schema.OntologyModel]
}

func NewLive(model *schema.OntologyModel) *Live {
	s := &Live{}
	s.model.Store(model)
	return s
}

func (s *Live) CurrentModel() *schema.OntologyModel { return s.model.Load() }

func (s *Live) SetModel(model *schema.OntologyModel) { s.model.Store(model) }

type Static struct{ Model *schema.OntologyModel }

func (s Static) CurrentModel() *schema.OntologyModel { return s.Model }
