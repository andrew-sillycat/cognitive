package entityworkbench

import (
	"context"
	"testing"

	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type captureEntityTypeProposalStore struct {
	proposal *EntityTypeProposal
}

func (s *captureEntityTypeProposalStore) CreateProposal(_ context.Context, proposal *EntityTypeProposal) (string, error) {
	s.proposal = proposal
	return "approval-captured", nil
}

func TestCreateEntityTypeAcceptsObjectShellWithoutSourceBinding(t *testing.T) {
	service := NewEntityWorkbenchService(
		snapshot.Static{Model: &schema.OntologyModel{Version: "r1", Domain: "operations", EntityTypes: map[string]schema.EntityTypeDef{}}},
		nil, nil, nil, nil,
	)
	service.SetEntityTypeProposalStore(NewMemEntityTypeProposalStore())

	request := CreateEntityTypeRequest{
		Key:            "Device",
		Label:          "设备",
		Domain:         "operations",
		Description:    "可被统一识别和治理的设备",
		LifecycleState: "Experimental",
		PrimaryKey: &ObjectPrimaryKeyDef{
			Key: "device_id", Label: "设备编号", Type: "string", Description: "设备在企业范围内的稳定编号",
		},
	}
	response, err := service.CreateEntityType(context.Background(), request)
	if err != nil {
		t.Fatalf("CreateEntityType: %v", err)
	}
	if response.EntityType != "Device" || response.Key != "Device" || response.Status != "pending_approval" {
		t.Fatalf("response = %+v", response)
	}

	validated, err := service.ValidateEntityType(context.Background(), request)
	if err != nil {
		t.Fatalf("ValidateEntityType: %v", err)
	}
	if !validated.Valid || len(validated.Errors) != 0 {
		t.Fatalf("object shell validation = %+v", validated)
	}
}

func TestCreateEntityTypeKeepsLegacySourceBindingGate(t *testing.T) {
	service := NewEntityWorkbenchService(
		snapshot.Static{Model: &schema.OntologyModel{Version: "r1", Domain: "operations", EntityTypes: map[string]schema.EntityTypeDef{}}},
		nil, nil, nil, nil,
	)
	service.SetEntityTypeProposalStore(NewMemEntityTypeProposalStore())

	_, err := service.CreateEntityType(context.Background(), CreateEntityTypeRequest{
		Name: "LegacyDevice", Alias: "旧设备", Domain: "operations", Description: "legacy",
		IdentityField: IdentityFieldDef{GovKey: "device_id", Type: "string"},
	})
	if err == nil {
		t.Fatal("legacy request without source mapping should remain gated")
	}
	if validation, ok := err.(*ValidationError); !ok || validation.Field != "source_mappings" {
		t.Fatalf("error = %v, want source_mappings validation", err)
	}
}

func TestCreateEntityTypePreservesObjectAndIdentitySynonyms(t *testing.T) {
	service := NewEntityWorkbenchService(
		snapshot.Static{Model: &schema.OntologyModel{Version: "r1", Domain: "operations", EntityTypes: map[string]schema.EntityTypeDef{}}},
		nil, nil, nil, nil,
	)
	store := &captureEntityTypeProposalStore{}
	service.SetEntityTypeProposalStore(store)

	_, err := service.CreateEntityType(context.Background(), CreateEntityTypeRequest{
		Key:         "Device",
		Label:       "设备",
		Synonyms:    []string{"资产设备", " 生产设备 ", "资产设备", ""},
		Domain:      "operations",
		Description: "可被统一识别和治理的设备",
		PrimaryKey: &ObjectPrimaryKeyDef{
			Key: "device_id", Label: "设备编号", Type: "string", Description: "企业范围内的稳定编号",
			Synonyms: []string{"资产编号", " 设备编码 ", "资产编号"},
		},
	})
	if err != nil {
		t.Fatalf("CreateEntityType: %v", err)
	}
	if store.proposal == nil {
		t.Fatal("entity type proposal was not captured")
	}
	request := store.proposal.Request
	if len(request.Synonyms) != 2 || request.Synonyms[0] != "资产设备" || request.Synonyms[1] != "生产设备" {
		t.Fatalf("object synonyms = %#v", request.Synonyms)
	}
	if request.PrimaryKey == nil || len(request.PrimaryKey.Synonyms) != 2 || request.PrimaryKey.Synonyms[0] != "资产编号" || request.PrimaryKey.Synonyms[1] != "设备编码" {
		t.Fatalf("primary key synonyms = %#v", request.PrimaryKey)
	}
}
