package transport

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"dintal.io/harvest/aip/copilot"
	"dintal.io/harvest/foundry/sceneview"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/platform/authn"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
)

func TestCopilotScenePublishedEvidence(t *testing.T) {
	m, err := loader.LoadYAML("../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml")
	if err != nil {
		t.Fatal(err)
	}
	db, err := testsupabase.Open(t, "")

	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	snap := snapshot.NewLive(m)
	views, err := sceneview.New(t.Context(), db, snap)
	if err != nil {
		t.Fatal(err)
	}
	model := &failingCopilot{}
	service, err := copilot.New(t.Context(), db, snap, model)
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(Deps{Copilot: service, SceneViews: views})
	user := authn.Principal{TenantID: "bank", OrgID: "east", Subject: "reader", Permissions: []string{"factory:read"}}
	editor := authn.Principal{TenantID: "bank", OrgID: "east", Subject: "editor", Permissions: []string{"factory:*"}}
	var catalog sceneview.Catalog
	got := copilotRequest(t, h, user, "GET", sceneViewRoot, "", 200)
	if err := json.Unmarshal(got.Body.Bytes(), &catalog); err != nil || len(catalog.Views) != 2 {
		t.Fatalf("sample catalog: %v %s", err, got.Body)
	}

	const question = "列出当前视图中需要核对的事项和证据。"
	encode := func(v any) string {
		t.Helper()
		raw, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	lease := copilot.Reference{Kind: "scene_view", ID: "collateral-lease", Base: catalog.Base, Revision: 1, RecordID: "DD-001"}
	value := lease
	value.ID = "collateral-value"
	// Keep the same conversation so historical facts cannot influence a new projection.
	var conversationID string
	ask := func(ref copilot.Reference, status int) copilot.Turn {
		t.Helper()
		body := encode(copilot.Request{ConversationID: conversationID, Message: question, Context: &ref})
		reply := copilotRequest(t, h, user, "POST", conversationsPath, body, status)
		if status != 200 {
			return copilot.Turn{}
		}
		var c copilot.Conversation
		if err := json.Unmarshal(reply.Body.Bytes(), &c); err != nil || len(c.Turns) == 0 {
			t.Fatalf("invalid conversation: %v %s", err, reply.Body)
		}
		turn := c.Turns[len(c.Turns)-1]
		if turn.Source != "scene" || turn.Scene == nil || turn.Context == nil || *turn.Context != ref {
			t.Fatalf("unbound scene turn: %+v", turn)
		}
		conversationID = c.ID
		return turn
	}
	leaseTurn := ask(lease, 200)
	if !strings.Contains(leaseTurn.Answer, "破租承诺未确认") || !strings.Contains(leaseTurn.Answer, "M78") ||
		strings.Contains(encode(leaseTurn), "book_value_fen") || strings.Contains(leaseTurn.Answer, "M09") {
		t.Fatalf("lease evidence: %s", encode(leaseTurn))
	}
	valueTurn := ask(value, 200)
	if !strings.Contains(valueTurn.Answer, "400000.00 元") || !strings.Contains(valueTurn.Answer, "M09") ||
		strings.Contains(encode(valueTurn), "lease_info.") || strings.Contains(valueTurn.Answer, "M78") {
		t.Fatalf("valuation evidence: %s", encode(valueTurn))
	}

	change := sceneview.Change{Base: catalog.Base, ID: value.ID, Entity: "CollateralAsset", Name: "精简估值",
		Action: "save", Revision: 1, Fields: []string{"asset_cert_no", "appraised_value_fen", "discount_cap_bps", "prior_lien_fen"}}
	copilotRequest(t, h, editor, "POST", sceneViewRoot, encode(change), 200)
	if afterSave := ask(value, 200); afterSave.Answer != valueTurn.Answer || !reflect.DeepEqual(afterSave.Scene, valueTurn.Scene) {
		t.Fatal("unpublished changes reached Copilot")
	}
	change.Action, change.Revision = "publish", 2
	copilotRequest(t, h, editor, "POST", sceneViewRoot, encode(change), 200)
	ask(value, 409)
	value.Revision = 3
	current := ask(value, 200)
	if current.Scene.ViewName != change.Name || len(current.Scene.Facts) != len(change.Fields) || !strings.Contains(current.Answer, "M56") {
		t.Fatalf("wrong published projection: %s", encode(current))
	}
	for _, forbidden := range []string{"book_value_fen", "账面净值", "400000.00 元", "M09", "M78"} {
		if strings.Contains(encode(current), forbidden) {
			t.Fatalf("removed evidence %q influenced current turn: %s", forbidden, encode(current))
		}
	}
	for _, key := range []string{"scene", "values", "evidence"} {
		forged := encode(map[string]any{"message": question, "context": value, key: map[string]any{"book_value_fen": 1234}})
		copilotRequest(t, h, user, "POST", conversationsPath, forged, 400)
	}
	unknown := value
	unknown.RecordID = "CON-001"
	ask(unknown, 404)
	unknown.ID, unknown.RecordID = "missing", "DD-001"
	ask(unknown, 404)
	user.Permissions = nil
	ask(value, 403)
	if model.calls != 0 {
		t.Fatalf("scene data sent to external model %d times", model.calls)
	}
}
