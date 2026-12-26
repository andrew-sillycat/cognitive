package transport

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"dintal.io/harvest/foundry/ontologydesign"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/platform/authn"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestOntologyDesignHTTP(t *testing.T) {
	db, err := testsupabase.Open(t, "")

	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	base := snapshot.NewLive(&schema.OntologyModel{Domain: "sales", Version: "1", Governance: &schema.GovernanceDef{RiskTier: schema.RiskTierOperational}, EntityTypes: map[string]schema.EntityTypeDef{
		"Company": {Alias: "企业", IdentityFields: []string{"id"}, Properties: map[string]schema.PropertyDef{"id": {Type: "string", Required: true}}},
	}})
	design, err := ontologydesign.New(t.Context(), db, base)
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(Deps{OntologyDesign: design})
	author := authn.Principal{TenantID: "A", Subject: "alice", Permissions: []string{"ontology:read", "ontology:write"}}
	reader := authn.Principal{TenantID: "A", Subject: "bob", Permissions: []string{"factory:read"}}
	other := authn.Principal{TenantID: "B", Subject: "alice", Permissions: []string{"factory:*"}}
	call := func(p authn.Principal, method, path, body string, status int) string {
		t.Helper()
		r := httptest.NewRequest(method, designRoot+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if p.Subject != "" {
			r = r.WithContext(authn.WithPrincipal(r.Context(), p))
			r.Header.Set(headerUserID, "not-the-editor")
			r.Header.Set(headerOrgID, "spoofed")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s %s got %d want %d: %s", method, path, w.Code, status, w.Body)
		}
		return w.Body.String()
	}
	read := func(p authn.Principal) designResponse {
		t.Helper()
		var result designResponse
		if err := json.Unmarshal([]byte(call(p, "GET", "", "", 200)), &result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	call(authn.Principal{}, "GET", "", "", 401)
	call(authn.Principal{Subject: "no-rights", TenantID: "A"}, "GET", "", "", 403)
	first := read(author)
	if !first.CanWrite || !first.RelationContract || first.Revision != 0 || len(first.Entities) != 1 {
		t.Fatal("wrong initial version or permissions")
	}
	body := func(fields map[string]any) string {
		t.Helper()
		fields["base"] = first.Base
		b, err := json.Marshal(fields)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	newEntity := body(map[string]any{"key": "Order", "label": "订单", "revision": 0, "primary_key": "id", "primary_type": "string"})
	call(reader, "POST", "/entities", newEntity, 403)
	call(author, "POST", "/entities", newEntity, 201)
	call(author, "POST", "/entities", newEntity, 409)
	call(reader, "GET", "/export", "", 403)
	if d := read(reader); d.CanWrite || d.Revision != 1 || !d.Dirty || len(d.Entities) != 2 {
		t.Fatalf("read after save: %+v", d)
	}
	if d := read(other); d.Revision != 0 || len(d.Entities) != 1 {
		t.Fatal("cross-tenant draft")
	}
	call(author, "POST", "/entities/Order/properties", body(map[string]any{
		"key": "cost", "label": "金额", "revision": 1, "type": "int", "owner": "Company",
	}), 400)
	call(author, "POST", "/entities/Order/properties", body(map[string]any{"key": "cost", "label": "金额", "revision": 1, "type": "int"}), 201)
	call(author, "PATCH", "/entities/Order/properties/cost", body(map[string]any{
		"label": "订单金额", "revision": 2, "type": "money_fen", "required": true,
	}), 200)
	relation := map[string]any{"key": "belongs_to", "label": "所属企业", "revision": 3, "source": "Order", "target": "Company", "cardinality": "N:1"}
	call(author, "POST", "/relations", body(relation), 422)
	relation["direction"], relation["forward_label"], relation["reverse_label"] = "directed", "属于", "拥有订单"
	for _, field := range []string{"direction", "forward_label", "reverse_label"} {
		value := relation[field]
		delete(relation, field)
		call(author, "POST", "/relations", body(relation), 422)
		relation[field] = value
	}
	call(author, "POST", "/relations", body(relation), 201)
	relation["revision"] = 4
	for _, field := range []string{"direction", "forward_label", "reverse_label"} {
		value := relation[field]
		for _, empty := range []any{nil, "  "} {
			relation[field] = empty
			call(author, "PATCH", "/relations/belongs_to", body(relation), 422)
		}
		relation[field] = value
	}
	if d := read(reader); d.Revision != 4 || len(d.Relations) != 1 || d.Relations[0].Direction != "directed" ||
		d.Relations[0].ForwardLabel != "属于" || d.Relations[0].ReverseLabel != "拥有订单" {
		t.Fatal("missing relation contract or failed PATCH changed the draft")
	}
	call(author, "DELETE", "/entities/Order", body(map[string]any{"revision": 4}), 422)
	call(author, "DELETE", "/relations/belongs_to", body(map[string]any{"revision": 4, "key": "wrong_target"}), 400)
	call(author, "POST", "/reset", body(map[string]any{}), 400)
	call(author, "POST", "/reset", body(map[string]any{"revision": 4, "tenant_id": "B"}), 400)
	call(author, "POST", "/reset", body(map[string]any{"revision": 4})+"{}", 400)
	call(author, "PUT", "/entities/Order", "{}", 405)
	export := "/export?base=" + first.Base + "&revision="
	call(author, "GET", "/export", "", 400)
	call(author, "GET", export+"3", "", 409)
	if yaml := call(author, "GET", export+"4", "", 200); !strings.Contains(yaml, "belongs_to") || !strings.Contains(yaml, "订单金额") {
		t.Fatal("draft missing from yaml")
	}
	call(author, "DELETE", "/relations/belongs_to", body(map[string]any{"revision": 4}), 200)
	call(author, "DELETE", "/entities/Order/properties/cost", body(map[string]any{"revision": 5}), 200)
	call(author, "DELETE", "/entities/Order", body(map[string]any{"revision": 6}), 200)
	call(author, "POST", "/reset", body(map[string]any{"revision": 7}), 200)
	if restored := read(author); restored.Revision != 8 || restored.Dirty || !restored.CanWrite || len(base.CurrentModel().EntityTypes) != 1 {
		t.Fatal("wrong reset or mutation of the active snapshot")
	}
	lease := body(map[string]any{"revision": 8, "key": "LeaseInfo", "label": "租约", "fields": []map[string]any{{"key": "annual_rent", "type": "money_fen"}}})
	call(reader, "POST", "/structs", lease, 403)
	call(author, "POST", "/structs", lease, 201)
	call(author, "PATCH", "/structs/LeaseInfo", body(map[string]any{"revision": 9, "label": "租约信息", "fields": []map[string]any{{"key": "annual_rent", "type": "money_fen", "required": true}}}), 200)
	call(author, "POST", "/entities/Company/properties", body(map[string]any{"revision": 10, "key": "lease", "label": "租约", "type": "struct", "struct_ref": "LeaseInfo"}), 201)
	call(author, "DELETE", "/structs/LeaseInfo", body(map[string]any{"revision": 11}), 422)
	if d := read(reader); d.Structs[0].Label != "租约信息" || len(d.Structs[0].References) != 1 || !d.Structs[0].Fields[0].Required {
		t.Fatal("struct definition not available")
	}
	call(author, "DELETE", "/entities/Company/properties/lease", body(map[string]any{"revision": 11}), 200)
	call(author, "DELETE", "/structs/LeaseInfo", body(map[string]any{"revision": 12}), 200)
	wizard := body(map[string]any{
		"revision": 13, "key": "Lease", "label": "租约", "primary_key": "id", "primary_display": "title",
		"data_source": "lease_register", "properties": []map[string]any{
			{"key": "id", "type": "int", "label": "编号", "required": true, "source_column": "租约编号"},
			{"key": "title", "type": "text", "label": "名称", "source_column": "租约名称"},
		},
	})
	call(reader, "POST", "/entities", wizard, 403)
	call(author, "POST", "/entities", strings.Replace(wizard, "租约名称", "租约编号", 1), 422)
	call(author, "POST", "/entities", wizard, 201)
	call(author, "POST", "/entities", wizard, 409)
	if d := read(reader); !d.ObjectWizard || d.Revision != 14 || len(d.Entities) != 2 || d.Entities[1].PrimaryDisplay != "title" ||
		d.Entities[1].DataSource != "lease_register" || len(d.Entities[1].Properties) != 2 || d.Entities[1].Properties[1].SourceColumn != "租约名称" {
		t.Fatal("object identity, title or mappings missing from the saved revision")
	}
	relation["source"], relation["reverse_label"], relation["revision"] = "Lease", "拥有租约", 14
	relation["mapping"] = map[string]string{"mode": "api"}
	for _, invalidMode := range []any{nil, "", "auto"} {
		relation["adjudication_mode"] = invalidMode
		call(author, "POST", "/relations", body(relation), 422)
	}
	relation["adjudication_mode"] = "human_confirm"
	call(author, "POST", "/relations", body(relation), 201)
	call(author, "PATCH", "/relations/belongs_to", body(map[string]any{
		"label": "归属企业", "revision": 15, "source": "Lease", "target": "Company", "cardinality": "N:1",
	}), 200)
	if d := read(reader); d.Revision != 16 || len(d.Relations) != 1 || !d.RelationAxes || d.Relations[0].AdjudicationMode != "human_confirm" || d.Relations[0].Mapping == nil || d.Relations[0].Mapping.Mode != "api" || d.Relations[0].Label != "归属企业" ||
		d.Relations[0].Direction != "directed" || d.Relations[0].ForwardLabel != "属于" || d.Relations[0].ReverseLabel != "拥有租约" {
		t.Fatal("legacy PATCH lost direction or labels")
	}
	var tenant, changedBy string
	if err := db.QueryRow("SELECT tenant_id, changed_by FROM ontology_design_draft").Scan(&tenant, &changedBy); err != nil || tenant != "A" || changedBy != "alice" {
		t.Fatalf("wrong editor: %v %q %q", err, tenant, changedBy)
	}

	// Precheck is available to authors, while Publish enforces a separate publish permission boundary.
	precheckURL := "/precheck?base=" + first.Base + "&revision=16"
	if raw := call(author, "GET", precheckURL, "", 200); !strings.Contains(raw, `"dirty":true`) || !strings.Contains(raw, `"can_publish":false`) {
		t.Fatalf("unexpected author precheck: %s", raw)
	}
	pubBody := body(map[string]any{"revision": 16, "version": "1.1"})
	call(author, "POST", "/publish", pubBody, 403)

	publisher := authn.Principal{TenantID: "A", Subject: "carol", Permissions: []string{"ontology:read", "ontology:write", "ontology:publish"}}
	if raw := call(publisher, "GET", precheckURL, "", 200); !strings.Contains(raw, `"can_publish":true`) || !strings.Contains(raw, `"ready":true`) {
		t.Fatalf("unexpected publisher precheck: %s", raw)
	}
	call(publisher, "POST", "/publish", body(map[string]any{"revision": 15, "version": "1.1"}), 409)
	publishedRaw := call(publisher, "POST", "/publish", pubBody, 200)
	var published publishResponse
	if err := json.Unmarshal([]byte(publishedRaw), &published); err != nil {
		t.Fatal(err)
	}
	if published.Version != "1.1" || published.Dirty || published.Revision != 0 || published.Base == first.Base || len(base.CurrentModel().EntityTypes) != 2 {
		t.Fatalf("publish did not replace live model cleanly: %+v", published)
	}
}

func TestOntologyDesignValueTypeAndInterfaceHTTP(t *testing.T) {
	db, err := testsupabase.Open(t, "")

	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })

	model := &schema.OntologyModel{
		Domain:  "credit",
		Version: "1.0.0",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Company": {
				Alias:          "企业",
				IdentityFields: []string{"id"},
				Properties: map[string]schema.PropertyDef{
					"id":   {Type: "string", Required: true},
					"name": {Type: "string", Required: true},
				},
			},
		},
	}
	live := snapshot.NewLive(model)
	design, err := ontologydesign.New(t.Context(), db, live)
	if err != nil {
		t.Fatal(err)
	}
	deps := Deps{OntologyDesign: design, Snapshot: live}
	h := NewHandler(deps)
	principal := authn.Principal{
		TenantID:    "T1",
		OrgID:       "O1",
		Subject:     "architect",
		Permissions: []string{"ontology:read", "ontology:write", "ontology:publish"},
	}

	req := func(method, path, payload string, want int) []byte {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(payload))
		r = r.WithContext(authn.WithPrincipal(r.Context(), principal))
		if payload != "" {
			r.Header.Set("Content-Type", "application/json")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s = %d (%s), want %d", method, path, w.Code, w.Body.String(), want)
		}
		return w.Body.Bytes()
	}

	// Retired /api/cognitive/value-types endpoint responds with 410 Gone.
	req("POST", "/api/cognitive/value-types?scope=project&workspace_id=ws-credit",
		`{"id":"CreditCode","version":"1.0.0","name":"统一社会信用代码","base_type":"string"}`, 410)

	var draft designResponse
	if err := json.Unmarshal(req("GET", designRoot, "", 200), &draft); err != nil {
		t.Fatal(err)
	}

	// Retired value_type_ref on property creation is explicitly rejected with 422.
	req("POST", designRoot+"/entities/Company/properties?scope=project&workspace_id=ws-credit",
		`{"base":"`+draft.Base+`","revision":0,"key":"credit_code","label":"信用代码","type":"string","required":true,"value_type_ref":"CreditCode","value_type_version":"1.0.0"}`, 422)

	// Built-in credit_code scalar + term_ref weak binding succeeds cleanly.
	req("POST", designRoot+"/entities/Company/properties?scope=project&workspace_id=ws-credit",
		`{"base":"`+draft.Base+`","revision":0,"key":"credit_code","label":"信用代码","type":"credit_code","required":true,"term_ref":"统一社会信用代码"}`, 201)

	// Create Interface & bind Company to Interface.
	req("POST", designRoot+"/interfaces",
		`{"base":"`+draft.Base+`","revision":1,"key":"LegalSubject","label":"商事主体","description":"具备统一社会信用代码的法人主体","shared_properties":[{"key":"legal_name","type":"string","required":true},{"key":"registration_no","type":"credit_code","term_ref":"统一社会信用代码","required":true}]}`, 201)
	req("POST", designRoot+"/entities/Company/interfaces",
		`{"base":"`+draft.Base+`","revision":2,"key":"LegalSubject","property_bindings":{"legal_name":"name","registration_no":"credit_code"}}`, 201)

	// Create Action & Journey contracts before publishing.
	req("POST", designRoot+"/actions",
		`{"base":"`+draft.Base+`","revision":3,"key":"verify_registration","label":"核验商事登记","target_entity":"Company","skill_id":"credit.verify_reg","requires_approval":true,"allowed_actor_kinds":["human"],"parameters":[{"name":"new_code","type":"string","required":true}],"preconditions":["name != ''"],"effects":[{"effect_type":"update_property","target":"Company.credit_code","expression":"params.new_code"}]}`, 201)
	req("POST", designRoot+"/journeys",
		`{"base":"`+draft.Base+`","revision":4,"key":"company_onboarding","label":"企业准入核验旅程","tracked_object_type":"Company","objective":"核验企业商事主体资格并落库信用代码","reads":["Company.name","Company.credit_code"],"requires_approval":true,"success_field":"credit_code","stages":[{"id":"check","name":"资格核验","action_refs":["verify_registration"]}]}`, 201)

	// A pilot can edit legacy journeys, subject to the same validation and CAS.
	deps.PilotTenant = "T1"
	h = NewHandler(deps)
	req("PATCH", designRoot+"/journeys/company_onboarding", `{"base":"`+draft.Base+`","revision":5,"label":"核验旅程","tracked_object_type":"Company","objective":"核验","stages":[{"id":"check","name":"核验","action_refs":["verify_registration"]}]}`, 200)
	req("DELETE", designRoot+"/journeys/company_onboarding", `{"base":"`+draft.Base+`","revision":5}`, 409)
	if raw := req("GET", designRoot+"/export?base="+draft.Base+"&revision=6", "", 200); !strings.Contains(string(raw), "company_onboarding") {
		t.Fatal("journey missing from export")
	}
	// Publish to active runtime snapshot and verify schema-graph projects both term_refs and interfaces.
	req("POST", designRoot+"/publish", `{"base":"`+draft.Base+`","revision":6,"version":"1.1.0"}`, 200)
	if len(live.CurrentModel().Actions) != 1 || len(live.CurrentModel().Journeys) != 1 {
		t.Fatalf("expected published actions and journeys on live model: %+v", live.CurrentModel())
	}
	graphRaw := string(req("GET", "/api/cognitive/ontology/schema-graph", "", 200))
	if !strings.Contains(graphRaw, `"统一社会信用代码"`) || !strings.Contains(graphRaw, `"LegalSubject"`) {
		t.Fatalf("schema-graph did not project bound term_refs and interfaces: %s", graphRaw)
	}
}

func TestOntologyDesignBlueprintsHTTPRoundtrip(t *testing.T) {
	live := snapshot.NewLive(&schema.OntologyModel{
		Domain:      "credit",
		Version:     "0.1.0",
		EntityTypes: map[string]schema.EntityTypeDef{},
	})
	db, err := testsupabase.Open(t, "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	design, err := ontologydesign.New(t.Context(), db, live)
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(Deps{OntologyDesign: design, Snapshot: live, PilotTenant: "T_BP"})
	principal := authn.Principal{
		TenantID:    "T_BP",
		OrgID:       "O1",
		Subject:     "fde_user",
		Permissions: []string{"ontology:read", "ontology:write", "ontology:publish"},
	}
	req := func(method, path, payload string, want int) []byte {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(payload))
		r = r.WithContext(authn.WithPrincipal(r.Context(), principal))
		if payload != "" {
			r.Header.Set("Content-Type", "application/json")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s = %d (%s), want %d", method, path, w.Code, w.Body.String(), want)
		}
		return w.Body.Bytes()
	}

	var draft designResponse
	if err := json.Unmarshal(req("GET", designRoot, "", 200), &draft); err != nil {
		t.Fatal(err)
	}
	var preview ontologydesign.BlueprintExtractResponse
	if err := json.Unmarshal(req("POST", designRoot+"/blueprints/extract",
		`{"name":"对公授信尽调","prose":"授信尽调进件、押品与租赁穿透、增信调整与独立审查封签","anchor_mode":"matter","check_catalog":true}`, 200), &preview); err != nil {
		t.Fatal(err)
	}

	createBody, _ := json.Marshal(map[string]any{
		"base":      draft.Base,
		"revision":  0,
		"key":       preview.Blueprint.ID,
		"label":     preview.Blueprint.Name,
		"blueprint": preview.Blueprint,
	})
	if err := json.Unmarshal(req("POST", designRoot+"/blueprints", string(createBody), 201), &draft); err != nil {
		t.Fatal(err)
	}
	if len(draft.Blueprints) != 1 || draft.Blueprints[0].DataGapCount != 2 {
		t.Fatalf("unexpected blueprint view after create: %+v", draft.Blueprints)
	}

	// KB02 diagnostic endpoint returns exact 2 DataGaps
	diagRaw := string(req("GET", designRoot+"/blueprints/"+preview.Blueprint.ID+"/diagnose?revision=1", "", 200))
	if !strings.Contains(diagRaw, `"data_gap_count":2`) {
		t.Fatalf("expected data_gap_count=2 in diagnose response: %s", diagRaw)
	}

	// Publish blocked while DataGap > 0
	req("POST", designRoot+"/publish", `{"base":"`+draft.Base+`","revision":1,"version":"1.0.0"}`, 422)

	// Resolve both DataGaps and publish
	bp := draft.Blueprints[0].BlueprintDef
	for i := range bp.Materials {
		bp.Materials[i].SlotBound = true
	}
	for i := range bp.SupplyBindings {
		if bp.SupplyBindings[i].ID == "CollateralAsset.has_waiver_letter" {
			bp.SupplyBindings[i].SupplySource = "doc"
			bp.SupplyBindings[i].DocMaterialCode = "M78"
			bp.SupplyBindings[i].SlotBound = true
		}
		if bp.SupplyBindings[i].ID == "material:M78" {
			bp.SupplyBindings[i].SupplySource = "doc"
			bp.SupplyBindings[i].SlotBound = true
		}
	}
	patchBody, _ := json.Marshal(map[string]any{
		"base":      draft.Base,
		"revision":  1,
		"key":       bp.ID,
		"label":     bp.Name,
		"blueprint": bp,
	})
	req("PATCH", designRoot+"/blueprints/"+bp.ID, string(patchBody), 200)
	req("POST", designRoot+"/publish", `{"base":"`+draft.Base+`","revision":2,"version":"1.0.0"}`, 200)
	if live.CurrentModel().Version != "1.0.0" || len(live.CurrentModel().Blueprints) != 1 {
		t.Fatalf("live model not updated after blueprint publish: %+v", live.CurrentModel())
	}
}
