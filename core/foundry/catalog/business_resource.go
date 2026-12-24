package catalog

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"dintal.io/harvest/foundry/datasupply"
	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

const (
	BusinessResourceReady       = "ready"
	BusinessResourcePreparing   = "preparing"
	BusinessResourceUnavailable = "unavailable"
	BusinessResourceError       = "error"
	BusinessResourceDeprecated  = "deprecated"
)

// RuntimeBusinessResource is an observation from a concrete runtime
// registry. Only the composition root may mark an implementation as ready.
type RuntimeBusinessResource struct {
	ID                string
	Name              string
	Description       string
	Type              string
	Subtype           string
	ResourceRef       string
	Version           string
	Status            string
	StatusReason      string
	OwnerRef          string
	AccessMode        string
	LifecycleStage    string
	ImplementationRef string
	ActionRefs        []string
}

// RuntimeBusinessResourceRegistry is populated by the server composition
// root as APIs, MCP tools, operators and SkillPacks are actually registered.
type RuntimeBusinessResourceRegistry struct {
	mu    sync.RWMutex
	items map[string]RuntimeBusinessResource
}

func NewRuntimeBusinessResourceRegistry() *RuntimeBusinessResourceRegistry {
	return &RuntimeBusinessResourceRegistry{items: map[string]RuntimeBusinessResource{}}
}

func (r *RuntimeBusinessResourceRegistry) Upsert(resource RuntimeBusinessResource) {
	if r == nil || strings.TrimSpace(resource.ResourceRef) == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	resource.ActionRefs = append([]string(nil), resource.ActionRefs...)
	r.items[resource.ResourceRef] = resource
}

func (r *RuntimeBusinessResourceRegistry) List() []RuntimeBusinessResource {
	if r == nil {
		return []RuntimeBusinessResource{}
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	items := make([]RuntimeBusinessResource, 0, len(r.items))
	for _, item := range r.items {
		item.ActionRefs = append([]string(nil), item.ActionRefs...)
		items = append(items, item)
	}
	return items
}

type BusinessResourceCatalogItem struct {
	ID                string   `json:"id"`
	DataSourceID      string   `json:"data_source_id,omitempty"`
	Name              string   `json:"name"`
	Description       string   `json:"description,omitempty"`
	Type              string   `json:"type"`
	Subtype           string   `json:"subtype,omitempty"`
	ResourceRef       string   `json:"resource_ref"`
	Version           string   `json:"version,omitempty"`
	Status            string   `json:"status"`
	StatusReason      string   `json:"status_reason,omitempty"`
	LifecycleStage    string   `json:"lifecycle_stage,omitempty"`
	OwnerRef          string   `json:"owner_ref,omitempty"`
	AccessMode        string   `json:"access_mode,omitempty"`
	AccessRoles       []string `json:"access_roles"`
	ConnectorRef      string   `json:"connector_ref,omitempty"`
	ImplementationRef string   `json:"implementation_ref,omitempty"`
	ActionRefs        []string `json:"action_refs"`
	Sources           []string `json:"sources"`
	Location          string   `json:"location,omitempty"`
	ObjectCount       int      `json:"object_count"`
	FieldCount        int      `json:"field_count"`
	MappedCount       int      `json:"mapped_count"`
	UpdatedAt         string   `json:"updated_at,omitempty"`
}

type BusinessResourceCatalogSource struct {
	Key     string `json:"key"`
	Ready   bool   `json:"ready"`
	Count   int    `json:"count"`
	Message string `json:"message,omitempty"`
}

type BusinessResourceCatalogResponse struct {
	Items        []BusinessResourceCatalogItem   `json:"items"`
	Total        int                             `json:"total"`
	TypeCounts   map[string]int                  `json:"type_counts"`
	StatusCounts map[string]int                  `json:"status_counts"`
	Sources      []BusinessResourceCatalogSource `json:"sources"`
}

type BusinessResourceSummaryResponse struct {
	Total        int                             `json:"total"`
	TypeCounts   map[string]int                  `json:"type_counts"`
	StatusCounts map[string]int                  `json:"status_counts"`
	Sources      []BusinessResourceCatalogSource `json:"sources"`
}

type BusinessResourceListRequest struct {
	Type   string
	Status string
	Query  string
}

type BusinessResourceService struct {
	data     datasupply.DataSupplyStore
	snapshot snapshot.Provider
	runtime  *RuntimeBusinessResourceRegistry
}

func NewBusinessResourceService(data datasupply.DataSupplyStore, snapshot snapshot.Provider, runtime *RuntimeBusinessResourceRegistry) *BusinessResourceService {
	return &BusinessResourceService{data: data, snapshot: snapshot, runtime: runtime}
}

func (s *BusinessResourceService) List(ctx context.Context, request BusinessResourceListRequest) (*BusinessResourceCatalogResponse, error) {
	merged := map[string]BusinessResourceCatalogItem{}
	sources := make([]BusinessResourceCatalogSource, 0, 3)

	model := s.currentModel()
	ontologyCount := 0
	if model != nil {
		ontologyCount = len(model.BusinessResources)
		for _, declaration := range model.BusinessResources {
			item := catalogItemFromDeclaration(declaration)
			merged[item.ResourceRef] = item
		}
	}
	sources = append(sources, BusinessResourceCatalogSource{Key: "ontology", Ready: model != nil, Count: ontologyCount, Message: sourceMessage(model != nil, "ontology snapshot is unavailable")})

	dataCount := 0
	if s.data != nil {
		records, err := s.data.ListAll(ctx)
		if err != nil {
			return nil, err
		}
		dataCount = len(records)
		for _, record := range records {
			if record == nil {
				continue
			}
			mergeCatalogItem(merged, catalogItemFromDataSource(record))
		}
	}
	sources = append(sources, BusinessResourceCatalogSource{Key: "data_registry", Ready: s.data != nil, Count: dataCount, Message: sourceMessage(s.data != nil, "data source registry is unavailable")})

	runtimeItems := s.runtime.List()
	for _, runtime := range runtimeItems {
		mergeCatalogItem(merged, catalogItemFromRuntime(runtime))
	}
	sources = append(sources, BusinessResourceCatalogSource{Key: "runtime", Ready: s.runtime != nil, Count: len(runtimeItems), Message: sourceMessage(s.runtime != nil, "runtime registry is unavailable")})

	all := make([]BusinessResourceCatalogItem, 0, len(merged))
	for _, item := range merged {
		item.Sources = uniqueSortedStrings(item.Sources)
		item.AccessRoles = uniqueSortedStrings(item.AccessRoles)
		item.ActionRefs = uniqueSortedStrings(item.ActionRefs)
		all = append(all, item)
	}
	sortBusinessResources(all)

	typeCounts := initializedResourceCounts()
	statusCounts := map[string]int{}
	for _, item := range all {
		typeCounts[item.Type]++
		statusCounts[item.Status]++
	}

	items := filterBusinessResources(all, request)
	return &BusinessResourceCatalogResponse{
		Items: items, Total: len(items), TypeCounts: typeCounts, StatusCounts: statusCounts, Sources: sources,
	}, nil
}

func (s *BusinessResourceService) Summary(ctx context.Context) (*BusinessResourceSummaryResponse, error) {
	response, err := s.List(ctx, BusinessResourceListRequest{})
	if err != nil {
		return nil, err
	}
	return &BusinessResourceSummaryResponse{
		Total: response.Total, TypeCounts: response.TypeCounts, StatusCounts: response.StatusCounts, Sources: response.Sources,
	}, nil
}

func (s *BusinessResourceService) currentModel() *schema.OntologyModel {
	if s == nil || s.snapshot == nil {
		return nil
	}
	return s.snapshot.CurrentModel()
}

func catalogItemFromDeclaration(resource schema.BusinessResourceDef) BusinessResourceCatalogItem {
	status := BusinessResourceUnavailable
	reason := "declared in ontology but no runtime implementation is registered"
	switch resource.Status {
	case schema.BusinessResourceStatusDraft:
		status, reason = BusinessResourcePreparing, "ontology declaration is draft"
	case schema.BusinessResourceStatusDeprecated:
		status, reason = BusinessResourceDeprecated, "ontology declaration is deprecated"
	case schema.BusinessResourceStatusBlocked:
		status, reason = BusinessResourceUnavailable, "ontology declaration is blocked"
	}
	return BusinessResourceCatalogItem{
		ID: resource.ID, Name: resource.Name, Description: resource.Description, Type: resource.Type,
		ResourceRef: resource.ResourceRef, Version: resource.Version, Status: status, StatusReason: reason,
		LifecycleStage: resource.LifecycleStage, OwnerRef: resource.OwnerRef, AccessMode: resource.Access.Mode,
		AccessRoles: append([]string(nil), resource.Access.Roles...), ConnectorRef: resource.ConnectorRef,
		ImplementationRef: resource.ImplementationRef, ActionRefs: append([]string(nil), resource.ActionRefs...),
		Sources: []string{"ontology"},
	}
}

func catalogItemFromDataSource(record *datasupply.DataSourceRecord) BusinessResourceCatalogItem {
	fieldCount, mappedCount := countDataSourceFields(record)
	status := BusinessResourcePreparing
	reason := "data source is registered and waiting for readiness checks"
	switch record.Status {
	case "ok":
		status, reason = BusinessResourceReady, ""
	case "err":
		status, reason = BusinessResourceError, "data source registry reports a connection error"
	}
	version := ""
	updatedAt := ""
	if !record.UpdatedAt.IsZero() {
		version = record.UpdatedAt.UTC().Format(time.RFC3339Nano)
		updatedAt = record.UpdatedAt.UTC().Format(time.RFC3339)
	}
	return BusinessResourceCatalogItem{
		ID: "data-" + record.ID, DataSourceID: record.ID, Name: record.Name, Type: schema.BusinessResourceTypeData,
		Subtype: record.Category, ResourceRef: "datasource://" + record.ID, Version: version, Status: status,
		StatusReason: reason, LifecycleStage: schema.BusinessResourceStageRegister, AccessMode: record.Level,
		ConnectorRef: record.ConnectorRef, Sources: []string{"data_registry"}, Location: dataSourceHost(record.Connection),
		ObjectCount: len(record.Objects), FieldCount: fieldCount, MappedCount: mappedCount, UpdatedAt: updatedAt,
		AccessRoles: []string{}, ActionRefs: []string{},
	}
}

func catalogItemFromRuntime(resource RuntimeBusinessResource) BusinessResourceCatalogItem {
	status := resource.Status
	if status == "" {
		status = BusinessResourceReady
	}
	return BusinessResourceCatalogItem{
		ID: resource.ID, Name: resource.Name, Description: resource.Description, Type: resource.Type,
		Subtype: resource.Subtype, ResourceRef: resource.ResourceRef, Version: resource.Version, Status: status,
		StatusReason: resource.StatusReason, LifecycleStage: resource.LifecycleStage, OwnerRef: resource.OwnerRef,
		AccessMode: resource.AccessMode, ImplementationRef: resource.ImplementationRef,
		ActionRefs: append([]string(nil), resource.ActionRefs...), Sources: []string{"runtime"},
		AccessRoles: []string{},
	}
}

func mergeCatalogItem(items map[string]BusinessResourceCatalogItem, incoming BusinessResourceCatalogItem) {
	existing, found := items[incoming.ResourceRef]
	if !found {
		items[incoming.ResourceRef] = incoming
		return
	}
	existing.Sources = append(existing.Sources, incoming.Sources...)
	existing.AccessRoles = append(existing.AccessRoles, incoming.AccessRoles...)
	existing.ActionRefs = append(existing.ActionRefs, incoming.ActionRefs...)
	copyNonEmptyCatalogFields(&existing, incoming)
	items[incoming.ResourceRef] = existing
}

func copyNonEmptyCatalogFields(target *BusinessResourceCatalogItem, source BusinessResourceCatalogItem) {
	if source.ID != "" {
		target.ID = source.ID
	}
	if source.DataSourceID != "" {
		target.DataSourceID = source.DataSourceID
	}
	if source.Name != "" {
		target.Name = source.Name
	}
	if source.Description != "" {
		target.Description = source.Description
	}
	if source.Type != "" {
		target.Type = source.Type
	}
	if source.Subtype != "" {
		target.Subtype = source.Subtype
	}
	if source.Version != "" {
		target.Version = source.Version
	}
	if source.Status != "" {
		target.Status = source.Status
		target.StatusReason = source.StatusReason
	}
	if source.LifecycleStage != "" {
		target.LifecycleStage = source.LifecycleStage
	}
	if source.OwnerRef != "" {
		target.OwnerRef = source.OwnerRef
	}
	if source.AccessMode != "" {
		// Runtime registration may prove availability, but it must never relax
		// the access boundary declared by Ontology.
		if accessModeRank(source.AccessMode) >= accessModeRank(target.AccessMode) {
			target.AccessMode = source.AccessMode
		}
	}
	if source.ConnectorRef != "" {
		target.ConnectorRef = source.ConnectorRef
	}
	if source.ImplementationRef != "" {
		target.ImplementationRef = source.ImplementationRef
	}
	if source.Location != "" {
		target.Location = source.Location
	}
	if source.UpdatedAt != "" {
		target.UpdatedAt = source.UpdatedAt
	}
	if source.ObjectCount != 0 {
		target.ObjectCount = source.ObjectCount
	}
	if source.FieldCount != 0 {
		target.FieldCount = source.FieldCount
	}
	if source.MappedCount != 0 {
		target.MappedCount = source.MappedCount
	}
}

func accessModeRank(mode string) int {
	switch mode {
	case schema.BusinessResourceAccessRestricted:
		return 3
	case schema.BusinessResourceAccessInternal:
		return 2
	case schema.BusinessResourceAccessPublic:
		return 1
	case "readwrite":
		return 3
	case "read", "schema":
		return 2
	default:
		return 0
	}
}

func filterBusinessResources(items []BusinessResourceCatalogItem, request BusinessResourceListRequest) []BusinessResourceCatalogItem {
	query := strings.ToLower(strings.TrimSpace(request.Query))
	filtered := make([]BusinessResourceCatalogItem, 0, len(items))
	for _, item := range items {
		if request.Type != "" && request.Type != "all" && item.Type != request.Type {
			continue
		}
		if request.Status != "" && request.Status != "all" && item.Status != request.Status {
			continue
		}
		if query != "" {
			haystack := strings.ToLower(strings.Join([]string{
				item.Name, item.Description, item.ResourceRef, item.Type, item.Subtype,
				item.Version, item.OwnerRef, item.ImplementationRef, item.ConnectorRef,
			}, " "))
			if !strings.Contains(haystack, query) {
				continue
			}
		}
		filtered = append(filtered, item)
	}
	return filtered
}

func sortBusinessResources(items []BusinessResourceCatalogItem) {
	order := map[string]int{"data": 0, "api": 1, "mcp": 2, "tool": 3, "skill": 4}
	sort.Slice(items, func(i, j int) bool {
		if order[items[i].Type] != order[items[j].Type] {
			return order[items[i].Type] < order[items[j].Type]
		}
		if items[i].Name != items[j].Name {
			return items[i].Name < items[j].Name
		}
		return items[i].ResourceRef < items[j].ResourceRef
	})
}

func initializedResourceCounts() map[string]int {
	return map[string]int{"data": 0, "api": 0, "mcp": 0, "tool": 0, "skill": 0}
}

func uniqueSortedStrings(items []string) []string {
	seen := map[string]struct{}{}
	result := make([]string, 0, len(items))
	for _, item := range items {
		if item == "" {
			continue
		}
		if _, duplicate := seen[item]; duplicate {
			continue
		}
		seen[item] = struct{}{}
		result = append(result, item)
	}
	sort.Strings(result)
	return result
}

func sourceMessage(ready bool, unavailable string) string {
	if ready {
		return ""
	}
	return unavailable
}

func countDataSourceFields(record *datasupply.DataSourceRecord) (total, mapped int) {
	if record == nil {
		return 0, 0
	}
	for _, object := range record.Objects {
		total += len(object.Fields)
		for _, field := range object.Fields {
			if field.MappedTo != nil {
				mapped++
			}
		}
	}
	return total, mapped
}

func dataSourceHost(conn map[string]any) string {
	if conn == nil {
		return ""
	}
	if host, ok := conn["host"]; ok {
		value := fmt.Sprintf("%v", host)
		if port, ok := conn["port"]; ok {
			value += fmt.Sprintf(":%v", port)
		}
		return value
	}
	for _, key := range []string{"base_url", "broker", "path"} {
		if value, ok := conn[key]; ok {
			return fmt.Sprintf("%v", value)
		}
	}
	return ""
}
