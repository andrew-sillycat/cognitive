// Package semantic is the public name of Cognitive's semantic middle layer.
//
// The implementation currently lives in ontology/fact for compatibility with
// existing adapters. This package is an alias-only facade: it introduces no
// second model or storage. New domain code should import semantic; old fact
// imports remain source-compatible during the migration.
package semantic

import "github.com/andrew-sillycat/cognitive/core/ontology/fact"

type (
	Layer          = fact.Layer
	ValueKind      = fact.ValueKind
	Statement      = fact.Statement
	Assertion      = fact.Assertion
	Change         = fact.Change
	Source         = fact.Source
	Evidence       = fact.Evidence
	EvidenceLink   = fact.EvidenceLink
	Snapshot       = fact.Snapshot
	StatementQuery = fact.StatementQuery
	Store          = fact.Store
	StatementStore = fact.StatementStore
	Lineage        = fact.Lineage
	SnapshotStore  = fact.SnapshotStore
)

const (
	LayerTBox    = fact.LayerTBox
	LayerABox    = fact.LayerABox
	ValueRef     = fact.ValueRef
	ValueLiteral = fact.ValueLiteral
	ValueJSON    = fact.ValueJSON
)
