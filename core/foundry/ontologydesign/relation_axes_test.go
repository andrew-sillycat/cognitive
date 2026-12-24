package ontologydesign

import (
	"testing"

	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestRelationSourceAndAdjudicationRoundTrip(t *testing.T) {
	m := exampleModel()
	m.Governance = &schema.GovernanceDef{RiskTier: schema.RiskTierOperational}
	s := openStore(t, ":memory:", snapshot.NewLive(m))
	d := read(t, s, "a")
	if !d.RelationAxes || !d.RelationPolicyEnabled {
		t.Fatal("missing relation_axes flag")
	}
	c := membership()
	c.Mapping = &schema.RelationMappingDef{Mode: "manual"}
	c.AdjudicationMode = relationText("human_confirm")
	d = change(t, s, d, c)
	c.Action = "update"
	c.Mapping = nil
	c.AdjudicationMode = nil
	c.Label = "现任职务"
	d = change(t, s, d, c)
	if r := d.Relations[0]; r.Mapping == nil || r.Mapping.Mode != "manual" || r.AdjudicationMode != "human_confirm" || r.StructureLock != "" {
		t.Fatalf("legacy rename changed the draft or locked an unpublished policy: %+v", r)
	}
	c.Mapping = &schema.RelationMappingDef{Mode: "api"}
	c.AdjudicationMode = relationText("human_only")
	d = change(t, s, d, c)
	raw, err := s.Export(t.Context(), "a", d.Base, d.Revision)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := loader.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	r := loaded.Relations[0]
	if r.Mapping == nil || r.Mapping.Mode != "api" || !loaded.IsHumanOnlyRelation("membership") || r.Discovery.Mode != "" {
		t.Fatalf("lost independent source or policy: %+v", r)
	}
	// A draft policy is editable, but after publication the existing policy lock applies.
	live := openStore(t, ":memory:", snapshot.NewLive(loaded))
	liveDraft := read(t, live, "a")
	if liveDraft.Relations[0].StructureLock == "" {
		t.Fatal("published policy became editable")
	}
	c.Mapping = &schema.RelationMappingDef{Mode: "unconfigured"}
	c.AdjudicationMode = relationText("unconfigured")
	reject(t, live, liveDraft, c, ErrInvalid)
	d = change(t, s, d, c)
	if r := d.Relations[0]; r.Mapping != nil || r.AdjudicationMode != "" || r.StructureLock != "" {
		t.Fatalf("explicit clear failed: %+v", r)
	}
	c.Mapping = nil
	c.AdjudicationMode = relationText("auto_if_anchored")
	d = change(t, s, d, c)
	if d.Relations[0].AdjudicationMode != "auto_if_anchored" || d.Relations[0].Mapping != nil {
		t.Fatal("invented source or lost policy")
	}
	for _, mode := range []string{"", "automatic", " auto_if_anchored ", "explicit_human_only"} {
		c.AdjudicationMode = relationText(mode)
		reject(t, s, d, c, ErrInvalid)
	}
	c.AdjudicationMode = nil
	for _, mode := range []string{"manual", "api", "unconfigured"} {
		c.Mapping = &schema.RelationMappingDef{Mode: mode, Dataset: "unused"}
		reject(t, s, d, c, ErrInvalid)
	}
	reject(t, s, d, Change{Action: "update", Kind: "entity", Key: "User", AdjudicationMode: relationText("human_only")}, ErrInvalid)
}

func TestHumanOnlySourceIsNotInferred(t *testing.T) {
	for _, kind := range []string{"discovery", "truth", "operational"} {
		t.Run(kind, func(t *testing.T) {
			m := exampleModel()
			m.Governance = &schema.GovernanceDef{RiskTier: schema.RiskTierOperational}
			r := schema.RelationDef{Type: "membership", Alias: "任职", SourceEntity: "User", TargetEntity: "Company", Direction: "directed", Cardinality: "M:N", ForwardLabel: "任职于", ReverseLabel: "聘任"}
			switch kind {
			case "discovery":
				r.Discovery.Mode = "explicit_human_only"
			case "truth":
				r.TruthPolicy = &schema.TruthPolicyDef{AdjudicationMode: "human_only", RequireFiveAnchors: true}
			case "operational":
				m.Operational = &schema.OperationalSpecDef{}
				m.Operational.ProposalPolicy.HumanOnlyRelations = []string{"membership"}
			}
			m.Relations = []schema.RelationDef{r}
			s := openStore(t, ":memory:", snapshot.NewLive(m))
			d := read(t, s, "a")
			if v := d.Relations[0]; v.AdjudicationMode != "human_only" || v.Mapping != nil || v.StructureLock == "" {
				t.Fatalf("inferred a source or lost manual decision: %+v", v)
			}
			c := membership()
			c.Action = "update"
			c.AdjudicationMode = relationText("auto_if_anchored")
			reject(t, s, d, c, ErrInvalid)
			c.AdjudicationMode = nil
			c.Mapping = &schema.RelationMappingDef{Mode: "manual"}
			reject(t, s, d, c, ErrInvalid)
			c.Mapping = nil
			c.Label = "任职关系"
			d = change(t, s, d, c)
			if d.Relations[0].Mapping != nil || d.Relations[0].AdjudicationMode != "human_only" {
				t.Fatal("rename lost policy")
			}
		})
	}
}
