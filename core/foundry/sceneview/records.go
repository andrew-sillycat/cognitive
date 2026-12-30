package sceneview

import (
	"cmp"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"slices"
	"strconv"
	"strings"
	"time"

	"dintal.io/harvest/foundry/instances"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	sets "github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

var ErrQuery = errors.New("筛选条件或分页凭证无效")

type Published struct {
	caseOps           *operational.Coordinator
	canReadAction     func(action, kind, id string) bool
	Base              string   `json:"base"`
	View              View     `json:"view"`
	Entity            Entity   `json:"entity"`
	Entities          []Entity `json:"entities"`
	CanExecuteActions bool     `json:"can_execute_actions"`
	service           *Service
	scope             Scope
	catalog           *Catalog
	model             *schema.OntologyModel
}

func (s *Service) Published(ctx context.Context, scope Scope, base, id string, revision int) (*Published, error) {
	if base == "" || revision < 1 || !validID.MatchString(id) {
		return nil, ErrInvalid
	}
	model := s.snap.CurrentModel()
	catalog, _, err := s.load(ctx, scope, model)
	if err != nil {
		return nil, err
	}
	if catalog.Base != base {
		return nil, ErrConflict
	}
	view, ok := catalog.find(id)
	if !ok || view.PublishedRevision == 0 {
		return nil, ErrNotFound
	}
	view = view.published()
	if view.Revision != revision || catalog.validate(view) != nil || (view.Source != "instances" && !(catalog.sample && view.Source == "sample")) {
		return nil, ErrConflict
	}
	if len(view.Checks)+len(view.Actions) > 0 {
		if err = s.addChecks(ctx, scope, catalog); err != nil {
			return nil, err
		}
	}
	result := &Published{Base: base, View: view, service: s, scope: scope, catalog: catalog, model: model, Entities: []Entity{}}
	links := view.links()
	for _, entity := range catalog.Entities {
		visible := []string{}
		filtered := Entity{Key: entity.Key, Label: entity.Label, Fields: []Field{}, Relations: []EntityRelationOption{}, AvailableChecks: []CheckOption{}, AvailableActions: []ActionOption{}}
		if entity.Key == view.Entity {
			visible = append(visible, view.Fields...)
			for _, action := range entity.AvailableActions {
				if slices.Contains(view.Actions, action.ID) {
					filtered.AvailableActions = append(filtered.AvailableActions, action)
				}
			}
			for _, check := range view.Checks {
				if option, ok := entity.check(check.Kind, check.Ref); ok {
					filtered.AvailableChecks = append(filtered.AvailableChecks, option)
				}
			}
		}
		for _, link := range links {
			if link.TargetEntity == entity.Key {
				visible = append(visible, link.Fields...)
			}
			if entity.Key == view.Entity {
				filtered.Relations = append(filtered.Relations, EntityRelationOption{Relation: link.Relation, Label: link.Label, Direction: link.Direction, TargetEntity: link.TargetEntity})
			}
		}
		if len(visible) == 0 {
			continue
		}
		for _, field := range entity.Fields {
			if slices.Contains(visible, field.Path) {
				filtered.Fields = append(filtered.Fields, field)
			}
		}
		if entity.Key == view.Entity {
			result.Entity = filtered
		}
		result.Entities = append(result.Entities, filtered)
	}
	return result, nil
}

func (pub *Published) source(ctx context.Context) (string, string, error) {
	if pub.View.Source == "sample" {
		return "", "sample", nil
	}
	scope := pub.scope
	if scope.DemoTenant != "" && strings.HasPrefix(scope.Tenant, "local-demo:") && pub.service.reader != nil {
		var exists bool
		if err := pub.service.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM entity WHERE tenant_id=? AND lifecycle_state='active')`, scope.Tenant).Scan(&exists); err != nil {
			return "", "", err
		}
		if !exists {
			return scope.DemoTenant, "synthetic_seed", nil
		}
	}
	return scope.Tenant, "tenant_instances", nil
}

type Query struct {
	Set       *sets.ObjectSet
	Executor  sets.Executor
	Keyword   string
	Controls  map[string]string
	Limit     int
	PageToken string
}

func (s *Service) sign(values ...any) string {
	mac := hmac.New(sha256.New, s.secret)
	_ = json.NewEncoder(mac).Encode(values)
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (query Query) matches(record Record) bool {
	for key, want := range query.Controls {
		if record.Values[key] == nil || fmt.Sprint(record.Values[key]) != want {
			return false
		}
	}
	if query.Keyword == "" {
		return true
	}
	for _, value := range record.Values {
		if value != nil && strings.Contains(strings.ToLower(fmt.Sprint(value)), query.Keyword) {
			return true
		}
	}
	return false
}

func (pub *Published) Records(ctx context.Context, query Query) (Projection, error) {
	tenant, kind, err := pub.source(ctx)
	out := Projection{Records: []Record{}, Sample: kind == "sample", SourceKind: kind}
	if err != nil {
		return out, err
	}
	view, queue := pub.View, pub.View.Queue
	query.Limit = cmp.Or(query.Limit, 50)
	query.Keyword = strings.ToLower(strings.TrimSpace(query.Keyword))
	if query.Limit < 1 || query.Limit > 100 {
		return out, ErrQuery
	}
	for path := range query.Controls {
		if queue == nil || !slices.Contains(queue.Controls, path) || !slices.Contains(view.Fields, path) {
			return out, ErrQuery
		}
	}
	token := func(offset int) string {
		signature := pub.service.sign("page", pub.scope.Tenant, pub.scope.Org, tenant, pub.Base, view.ID, view.Revision, query.Keyword, query.Controls, query.Set, query.Limit, offset)
		return strconv.Itoa(offset) + "." + signature
	}
	offset := 0
	if query.PageToken != "" {
		value, _, _ := strings.Cut(query.PageToken, ".")
		offset, err = strconv.Atoi(value)
		if err != nil || offset <= 0 || !hmac.Equal([]byte(query.PageToken), []byte(token(offset))) {
			return out, ErrQuery
		}
	}
	sorted := queue != nil && queue.SortField != ""
	add := func(record Record) {
		visible := project(record, view.Fields, pub.Entity)
		if query.matches(visible) {
			out.Records = append(out.Records, visible)
		}
	}
	if query.Set != nil && (out.Sample || pub.service.reader == nil || tenant != query.Executor.Tenant) {
		return out, ErrQuery
	}
	if out.Sample {
		for _, record := range sampleRecords(view.Entity) {
			add(record)
		}
	} else if reader := pub.service.reader; reader != nil {
		const maxScannedInstances = 10000
		scanned := 0
		selection := instances.Selection{Set: query.Set, Executor: query.Executor, Tenant: tenant, Types: []string{view.Entity}, Limit: 100}
		for {
			objects, err := reader.Select(ctx, selection)
			if err != nil {
				return out, err
			}
			scanned += len(objects)
			if scanned > maxScannedInstances {
				return out, ErrQuery
			}
			for _, obj := range objects {
				add(instanceRecord(obj))
			}
			if len(objects) < selection.Limit || !sorted && len(out.Records) > offset+query.Limit {
				break
			}
			selection.After = objects[len(objects)-1].ID
		}
	}
	if sorted {
		slices.SortStableFunc(out.Records, func(left, right Record) int {
			first, second := left.Values[queue.SortField], right.Values[queue.SortField]
			if first == nil || second == nil {
				if first == second {
					return 0
				}
				if first == nil {
					return 1
				}
				return -1
			}
			if queue.SortDir == "desc" {
				first, second = second, first
			}
			switch number := first.(type) {
			case int64:
				if other, ok := second.(int64); ok {
					return cmp.Compare(number, other)
				}
			case int:
				if other, ok := second.(int); ok {
					return cmp.Compare(number, other)
				}
			case float64:
				if other, ok := second.(float64); ok {
					return cmp.Compare(number, other)
				}
			}
			return strings.Compare(fmt.Sprint(first), fmt.Sprint(second))
		})
	}
	offset = min(offset, len(out.Records))
	out.TotalLoaded = min(offset+query.Limit, len(out.Records))
	out.HasMore = len(out.Records) > out.TotalLoaded
	if out.HasMore {
		out.NextPageToken = token(out.TotalLoaded)
	}
	out.Records = out.Records[offset:out.TotalLoaded]
	return out, nil
}

func instanceRecord(obj instances.ScopedObject) Record {
	return Record{ID: obj.ID, Label: obj.ID, Values: obj.Properties}
}

type LinkedSectionData struct {
	ID           string   `json:"id"`
	Label        string   `json:"label"`
	Relation     string   `json:"relation"`
	Direction    string   `json:"direction"`
	TargetEntity string   `json:"target_entity"`
	Aggregate    string   `json:"aggregate"`
	Records      []Record `json:"records"`
	Count        int      `json:"count"`
	Truncated    bool     `json:"truncated"`
}
type Detail struct {
	Record       Record                       `json:"record"`
	Linked       map[string]LinkedSectionData `json:"linked"`
	CheckResults []CheckResult                `json:"check_results"`
	SourceKind   string                       `json:"source_kind"`
	tenant       string
	raw          Record
}

func (pub *Published) facts(ctx context.Context, view View, id string) (Detail, error) {
	tenant, kind, err := pub.source(ctx)
	detail := Detail{tenant: tenant, SourceKind: kind, Linked: map[string]LinkedSectionData{}, CheckResults: []CheckResult{}}
	if err != nil {
		return detail, err
	}
	if id == "" {
		return detail, ErrNotFound
	}
	reader := pub.service.reader
	if kind == "sample" {
		for _, record := range sampleRecords(view.Entity) {
			if record.ID == id {
				detail.raw = record
				break
			}
		}
	} else if reader != nil {
		objects, err := reader.Select(ctx, instances.Selection{Tenant: tenant, Types: []string{view.Entity}, ID: id, Limit: 1})
		if err != nil {
			return detail, err
		}
		if len(objects) > 0 {
			detail.raw = instanceRecord(objects[0])
		}
	}
	if detail.raw.ID == "" {
		return detail, ErrNotFound
	}
	detail.Record = project(detail.raw, view.Fields, pub.Entity)
	links := view.links()
	var members sets.Executor
	if kind != "sample" && len(links) > 0 {
		members = sets.Executor{Tenant: tenant, Catalog: oag.GraphCatalog(pub.model, tenant, nil), AsOf: time.Now().UTC()}
	}
	for _, link := range links {
		data := LinkedSectionData{ID: link.ID, Label: link.Label, Relation: link.Relation, Direction: link.Direction, TargetEntity: link.TargetEntity, Aggregate: "none", Records: []Record{}}
		target := pub.catalog.entity(link.TargetEntity)
		if kind == "sample" {
			for _, peer := range sampleRecords(link.TargetEntity) {
				from, to := id, peer.ID
				if link.Direction == "inverse" {
					from, to = to, from
				}
				if link.Relation == "facility_mitigation" && from == "DD-001" && to == "FAC-001" || link.Relation == "credit_obligation" && from == "ORG-001" && to == "FAC-001" {
					data.Records = append(data.Records, project(peer, link.Fields, target))
				}
			}
		} else {
			rows, err := reader.Select(ctx, instances.Selection{Tenant: tenant, Executor: members, Types: []string{link.TargetEntity}, Relation: link.Relation, Reverse: link.Direction == "inverse", StartType: view.Entity, StartID: id, Limit: 101})
			if err != nil {
				return detail, err
			}
			data.Truncated = len(rows) > 100
			for _, obj := range rows[:min(100, len(rows))] {
				data.Records = append(data.Records, project(instanceRecord(obj), link.Fields, target))
			}
		}
		data.Count = len(data.Records)
		detail.Linked[link.ID] = data
	}
	return detail, nil
}

// ProjectFacts reads the published projection without running any checks.
func (pub *Published) ProjectFacts(ctx context.Context, id string) (Detail, error) {
	return pub.facts(ctx, pub.View, id)
}

func (pub *Published) Detail(ctx context.Context, id, perspective string) (View, Detail, error) {
	view := pub.View
	if perspective != "" {
		index := slices.IndexFunc(view.Perspectives, func(item Perspective) bool { return item.ID == perspective })
		if index < 0 {
			return View{}, Detail{}, ErrNotFound
		}
		view.Perspectives = view.Perspectives[index : index+1]
		view.Fields = view.Perspectives[0].Fields
	}
	detail, err := pub.facts(ctx, view, id)
	if err != nil {
		return View{}, Detail{}, err
	}
	for _, check := range view.Checks {
		option, _ := pub.Entity.check(check.Kind, check.Ref)
		if perspective != "" && !check.visible(view, option) {
			continue
		}
		detail.CheckResults = append(detail.CheckResults, detail.evaluate(ctx, pub.scope, check, option))
	}
	if pub.caseOps != nil && pub.CanExecuteActions && detail.tenant == pub.scope.Tenant && len(view.Actions) > 0 {
		choices, err := pub.caseChoices(ctx, id)
		if err != nil {
			return View{}, Detail{}, err
		}
		detail.Record.Cases = &choices
	}
	return view, detail, nil
}

func (s *Service) Resolve(ctx context.Context, scope Scope, base, id string, revision int, recordID string) (View, Record, error) {
	pub, err := s.Published(ctx, scope, base, id, revision)
	if err != nil {
		return View{}, Record{}, err
	}
	view, detail, err := pub.Detail(ctx, recordID, "")
	return view, detail.Record, err
}
func (s *Service) Records(ctx context.Context, scope Scope, base, id string, revision int) (Projection, error) {
	pub, err := s.Published(ctx, scope, base, id, revision)
	if err != nil {
		return Projection{}, err
	}
	return pub.Records(ctx, Query{})
}
