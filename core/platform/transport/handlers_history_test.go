package transport

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"dintal.io/harvest/foundry/gateway"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/platform/authn"
	"github.com/andrew-sillycat/cognitive/core/ontology/logobject"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

func TestLogObjectHistoryHTTP(t *testing.T) {
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	db, err := testsupabase.Open(t, "")
	must(err)
	must(supabase.Migrate(ctx, db))
	m := &schema.OntologyModel{Version: "1", EntityTypes: map[string]schema.EntityTypeDef{"CreditFacility": {Properties: map[string]schema.PropertyDef{
		"status": {Type: "string", Validation: &schema.ValidationDef{Enum: []string{"draft", "review", "closed"}}},
	}}}, LogObjectTypes: []schema.LogObjectTypeDef{{ID: "approval", Version: "1", Kind: "state_transition", Source: schema.LogSource{Namespace: "domain", ObjectType: "CreditFacility", Property: "status"}, Capture: schema.LogCapture{OnChange: true}, ReadPolicy: "facility"}}}
	snap, err := snapshot.NewProtected(ctx, db, m)
	must(err)
	reg := supabase.NewRegistryStore(db)
	must(reg.Put(ctx, &registry.Entity{ID: "A", TenantID: "tenant", EntityType: "CreditFacility", LifecycleState: "active", Props: map[string]any{"status": "closed"}}))
	old := []logobject.State{{Type: "CreditFacility", ID: "A", Property: "status", Value: "draft"}}
	for i, v := range []string{"review", "closed"} {
		tx, err := db.Begin()
		must(err)
		defer tx.Rollback()
		c := snap.LogPlan(m).Begin(tx, logobject.Commit{Tenant: "tenant", Actor: "author", Ref: "secret-" + v, At: time.Now()})
		s, err := c.Scope("domain", "root", func() (int64, []logobject.State, error) { return int64(i + 2), old, nil })
		must(err)
		old[0].Value = v
		must(s.Save(old))
		must(c.Flush(ctx))
		must(tx.Commit())
	}
	h := NewHandler(Deps{Snapshot: snap, ObjectGateway: gateway.NewObjectGateway(snap, gateway.NewRegistryGatewayAdapter(reg)), History: logobject.NewReader(db)})
	viewer := authn.Principal{TenantID: "tenant", Subject: "viewer", OrgID: "branch", ObjectScopes: []string{"CreditFacility:A"}, Permissions: []string{"factory:read", "ontology:property:CreditFacility.status", "ontology:history:facility"}}
	call := func(p authn.Principal, method, query string, status int) string {
		t.Helper()
		r := httptest.NewRequest(method, "/api/objects/A/history/approval?limit=1"+query, nil).WithContext(authn.WithPrincipal(ctx, p))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		body := w.Body.String()
		if w.Code != status || strings.Contains(body, "secret-") || status != 200 && strings.Contains(body, "items") {
			t.Fatalf("%d: %s", w.Code, body)
		}
		return body
	}
	var first logobject.History
	must(json.Unmarshal([]byte(call(viewer, "GET", "", 200)), &first))
	if len(first.Items) != 1 || first.Next == "" || first.Items[0].After != "closed" {
		t.Fatal("missing page")
	}
	cursor := "&cursor=" + first.Next
	call(viewer, "GET", cursor, 200)
	call(viewer, "POST", "", 405)
	call(viewer, "GET", "&tenant=other", 400)
	for _, deny := range []string{"tenant", "instance", "property", "policy", "scope"} {
		p := viewer
		switch deny {
		case "tenant":
			p.TenantID = "other"
		case "instance":
			p.ObjectScopes = []string{"CreditFacility:B"}
		case "property":
			p.Permissions = []string{"factory:read", "ontology:history:facility"}
		case "policy":
			p.Permissions = p.Permissions[:2]
		case "scope":
			p.Permissions = p.Permissions[1:]
		}
		call(p, "GET", cursor, 403)
	}
}
