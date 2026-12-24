package factingestion

import (
	"encoding/json"
	"fmt"
	"time"

	"dintal.io/harvest/foundry/supplyruntime"
	"github.com/andrew-sillycat/cognitive/core/ontology/provenance"
)

func MapProvenance(entityID, propertyName string, ctx supplyruntime.ProvenanceContext, createdAt time.Time) (*provenance.Provenance, error) {
	loc, err := json.Marshal(ctx.Origin.EvidenceLocation)
	if err != nil {
		return nil, fmt.Errorf("encode evidence location: %w", err)
	}
	return &provenance.Provenance{
		EntityID:     entityID,
		PropertyName: propertyName,
		Origin: provenance.Origin{
			SourceID:        ctx.Origin.SourceID,
			RawItemID:       ctx.Origin.RawItemID,
			OSSPath:         ctx.Origin.OSSPath,
			EvidenceLocator: string(loc),
			CollectedAt:     ctx.Origin.CollectedAt,
		},
		Derivation: provenance.Derivation{
			Pipeline:         ctx.Derivation.Pipeline,
			ExtractorVersion: ctx.Derivation.ExtractorVersion,
			ModelID:          ctx.Derivation.ModelID,
			PromptHash:       ctx.Derivation.PromptHash,
			Confidence:       ctx.Derivation.Confidence,
			TraceID:          ctx.Derivation.TraceID,
			DerivedAt:        ctx.Derivation.DerivedAt,
		},
		CreatedAt: createdAt,
	}, nil
}
