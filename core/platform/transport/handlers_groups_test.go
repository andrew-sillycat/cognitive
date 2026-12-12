package transport

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"dintal.io/harvest/foundry/businessmap"
	"dintal.io/harvest/foundry/glossary"
	"dintal.io/harvest/foundry/groups"
	"dintal.io/harvest/foundry/valuetypes"
	"dintal.io/harvest/platform/authn"
	"dintal.io/ontology/schema"
	_ "modernc.org/sqlite"
)

func TestUnifiedGroupsPersistentCrossAssetWorkflow(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "groups.db")
	open := func() (*sql.DB, *groups.Service, *valuetypes.Service) {
		t.Helper()
		db, err := sql.Open("sqlite", path)
		if err != nil {
			t.Fatal(err)
		}
		db.SetMaxOpenConns(1)
		g, err := groups.NewService(ctx, db)
		if err != nil {
			t.Fatal(err)
		}
		v, err := valuetypes.NewService(ctx, db)
		if err != nil {
			t.Fatal(err)
		}
		return db, g, v
	}
	db, gs, vs := open()
	defer func() { db.Close() }()
	snap := &mockWorkbenchSnapshot{model: &schema.OntologyModel{Version: "1.0.0", EntityTypes: map[string]schema.EntityTypeDef{"Customer": {Alias: "客户"}, "Contact": {Alias: "联系人"}}}}
	termService := glossary.NewSourceGlossaryService(nil, glossary.NewMemSourceTermStore(), nil, nil)
	handler := func() http.Handler {
		return NewHandler(Deps{Groups: gs, ValueTypes: vs, SourceGlossary: termService, Snapshot: snap, BusinessMap: businessmap.NewBusinessMapService(snap, nil, nil)})
	}
	h := handler()
	principal := authn.Principal{Subject: "owner", TenantID: "tenant-a", OrgID: "org-a", Permissions: []string{"ontology:read", "ontology:write"}}
	request := func(method, path string, payload any, want int) *httptest.ResponseRecorder {
		t.Helper()
		var buf bytes.Buffer
		if payload != nil {
			if err := json.NewEncoder(&buf).Encode(payload); err != nil {
				t.Fatal(err)
			}
		}
		r := httptest.NewRequest(method, path, &buf)
		r = r.WithContext(authn.WithPrincipal(r.Context(), principal))
		r.Header.Set("X-Org-Id", "forged")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: status %d, want %d: %s", method, path, w.Code, want, w.Body.String())
		}
		return w
	}
	decodeGroup := func(w *httptest.ResponseRecorder) groups.Group {
		t.Helper()
		var g groups.Group
		if err := json.Unmarshal(w.Body.Bytes(), &g); err != nil {
			t.Fatal(err)
		}
		return g
	}
	base := "/api/cognitive/groups?scope=project&workspace_id=ws-a"
	group := decodeGroup(request("POST", base, map[string]any{"name": "客户管理"}, 200))
	url := fmt.Sprintf("/api/cognitive/groups/%s?scope=project&workspace_id=ws-a", group.ID)
	request("POST", base, map[string]any{"name": "客户管理"}, 409)
	request("POST", base, map[string]any{"name": "nested", "parent_id": group.ID}, 400)
	request("POST", "/api/cognitive/groups?scope=project", map[string]any{"name": "bad"}, 400)
	request("POST", "/api/cognitive/value-types?scope=project&workspace_id=ws-a", map[string]any{"id": "CustomerCode", "version": "0.1.0", "name": "客户编号", "base_type": "string", "constraints": map[string]any{"regex": "^[A-Z]+$"}}, 200)
	request("POST", "/api/cognitive/value-types?scope=project&workspace_id=ws-a", map[string]any{"id": "CustomerCode", "version": "0.1.0", "name": "客户编号", "base_type": "string"}, 409)
	request("POST", "/api/cognitive/value-types?scope=project&workspace_id=ws-a", map[string]any{"id": "bad", "version": "0.1.0", "name": "bad", "base_type": "string", "constraints": map[string]any{"regex": "["}}, 400)
	terms, err := termService.ListTerms(ctx, glossary.SourceTermFilter{})
	if err != nil {
		t.Fatal(err)
	}
	term := terms.Items[0]
	members := []groups.AssetRef{{Kind: "terminology", ID: term.ID}, {Kind: "value_type", ID: "CustomerCode", Version: "0.1.0"}, {Kind: "object_type", ID: "Customer", Version: "1.0.0"}}
	group = decodeGroup(request("PATCH", url, groups.Change{Revision: group.Revision, Members: &members}, 200))
	if group.Counts["terminology"] != 1 || group.Counts["value_type"] != 1 || group.Counts["object_type"] != 1 {
		t.Fatalf("cross-asset counts: %+v", group.Counts)
	}
	termBefore := term.Category
	request("GET", "/api/source/glossary/terms?scope=project&workspace_id=ws-a&group="+group.ID, nil, 200)
	filteredObjects := request("GET", "/api/cognitive/business-map/entities?scope=project&workspace_id=ws-a&group="+group.ID+"&offset=0&limit=1", nil, 200)
	var objects struct {
		Total int
		Items []struct{ Name string }
	}
	if err = json.Unmarshal(filteredObjects.Body.Bytes(), &objects); err != nil {
		t.Fatal(err)
	}
	if objects.Total != 1 || len(objects.Items) != 1 || objects.Items[0].Name != "Customer" {
		t.Fatalf("group filter must precede pagination: %s", filteredObjects.Body.String())
	}
	values := request("GET", "/api/cognitive/value-types?scope=project&workspace_id=ws-a&group="+group.ID, nil, 200)
	var valueList struct{ Items []valuetypes.ValueType }
	json.Unmarshal(values.Body.Bytes(), &valueList)
	if len(valueList.Items) != 1 {
		t.Fatal("Value Type not grouped")
	}
	newName := "客户全景"
	oldRevision := group.Revision
	group = decodeGroup(request("PATCH", url, groups.Change{Name: &newName, Revision: group.Revision}, 200))
	if len(group.Members) != 3 {
		t.Fatal("rename erased memberships")
	}
	request("PATCH", url, groups.Change{Name: &newName, Revision: oldRevision}, 409)
	unknown := []groups.AssetRef{{Kind: "object_type", ID: "Missing"}}
	request("PATCH", url, groups.Change{Members: &unknown, Revision: group.Revision}, 400)
	principal.Subject = "other"
	request("PATCH", url, groups.Change{Name: &newName, Revision: group.Revision}, 403)
	principal.Subject = "owner"
	second := decodeGroup(request("POST", base, map[string]any{"name": "第二分组"}, 200))
	membershipURL := "/api/cognitive/groups/membership?scope=project&workspace_id=ws-a"
	// A stale second group must not partially remove the first membership.
	request("POST", membershipURL, map[string]any{"asset": members[0], "changes": []groups.MembershipChange{{ID: group.ID, Revision: group.Revision, Selected: false}, {ID: second.ID, Revision: 0, Selected: true}}}, 409)
	group = decodeGroup(request("GET", url, nil, 200))
	if len(group.Members) != 3 {
		t.Fatal("membership operation partially committed")
	}
	request("POST", membershipURL, map[string]any{"asset": members[0], "changes": []groups.MembershipChange{{ID: group.ID, Revision: group.Revision, Selected: true}, {ID: second.ID, Revision: second.Revision, Selected: true}}}, 204)
	// Same asset in two groups appears once in a combined filtered catalog.
	combined := request("GET", "/api/source/glossary/terms?scope=project&workspace_id=ws-a&group="+group.ID+","+second.ID, nil, 200)
	var termList glossary.GlossaryTermListResponse
	json.Unmarshal(combined.Body.Bytes(), &termList)
	if len(termList.Items) != 1 {
		t.Fatalf("OR groups duplicate term: %s", combined.Body.String())
	}
	ungrouped := request("GET", "/api/source/glossary/terms?scope=project&workspace_id=ws-a&group=ungrouped", nil, 200)
	json.Unmarshal(ungrouped.Body.Bytes(), &termList)
	if len(termList.Items) != len(terms.Items)-1 {
		t.Fatal("ungrouped filter incorrect")
	}
	for _, suffix := range []string{"scope=project&workspace_id=ws-b", "scope=enterprise", "scope=domain&workspace_id=ws-a"} {
		w := request("GET", "/api/cognitive/groups?"+suffix, nil, 200)
		var result struct{ Items []groups.Group }
		json.Unmarshal(w.Body.Bytes(), &result)
		if len(result.Items) != 0 {
			t.Fatalf("scope leaked: %s", suffix)
		}
	}
	principal.TenantID = "tenant-b"
	request("GET", url, nil, 404)
	principal.TenantID = "tenant-a"
	principal.OrgID = "org-b"
	request("GET", url, nil, 404)
	principal.OrgID = "org-a"
	principal.Permissions = []string{"ontology:read"}
	request("POST", base, map[string]any{"name": "denied"}, 403)
	principal.Permissions = []string{"ontology:read", "ontology:write"}
	db.Close()
	db, gs, vs = open()
	h = handler()
	group = decodeGroup(request("GET", url, nil, 200))
	if group.Name != "客户全景" || len(group.Members) != 3 {
		t.Fatal("groups were not persisted across restart")
	}
	request("DELETE", url+"&revision="+fmt.Sprint(group.Revision), nil, 204)
	after, _ := termService.GetTerm(ctx, term.ID)
	if after.Category != termBefore {
		t.Fatal("group edit rewrote legacy category")
	}
	request("GET", "/api/cognitive/value-types?scope=project&workspace_id=ws-a", nil, 200)
	if _, ok := snap.model.EntityTypes["Customer"]; !ok {
		t.Fatal("group removal deleted an Object Type")
	}
}
