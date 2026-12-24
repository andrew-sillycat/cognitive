// Synthetic credit fixture only. This is a standalone research program.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"

	"dintal.io/harvest/aip/copilot"
	"dintal.io/harvest/aip/logicruntime"
	"dintal.io/harvest/foundry/functions"
	gr "dintal.io/harvest/foundry/graphreasoning"
	"dintal.io/harvest/foundry/logicassets"
	"dintal.io/harvest/foundry/objectset"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/platform/authn"
	"dintal.io/harvest/platform/transport"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
)

func must(err error) {
	if err != nil {
		panic(err)
	}
}
func main() {
	ctx := context.Background()
	dir := os.Getenv("SYNTHETIC_LEDGER")
	m, e := loader.LoadYAML(filepath.Join(dir, "ontology.yaml"))
	must(e)
	snap := snapshot.NewLive(m)
	dsn, e := os.ReadFile(filepath.Join(filepath.Dir(dir), "database-url"))
	must(e)
	db, e := supabase.Open(ctx, string(dsn))
	must(e)
	defer db.Close()
	db.SetMaxOpenConns(1)
	sets, e := objectset.New(ctx, db, snap)
	must(e)
	fn, e := functions.NewService(ctx, db, snap)
	must(e)
	store, e := logicassets.NewStore(ctx, db)
	must(e)
	svc := gr.New(db, snap, sets)
	agent, e := copilot.New(ctx, db, snap, nil)
	must(e)
	h := transport.NewHandler(transport.Deps{GraphReasoning: svc, Copilot: agent, ObjectSets: sets, Functions: fn, LogicAssets: store, LogicRuntime: &logicruntime.Runtime{Store: store}})
	user := authn.Principal{TenantID: "synthetic-credit", OrgID: "demo", Subject: "research", Permissions: []string{"factory:read"}}
	var args struct {
		Skill   string
		Objects []string
	}
	dec := json.NewDecoder(io.LimitReader(os.Stdin, 4096))
	dec.DisallowUnknownFields()
	must(dec.Decode(&args))
	mode := os.Getenv("PAGE_SCOPE")
	if mode == "denied" {
		user.Permissions = nil
	}
	send := func(method, path string, payload, out any) int {
		b, e := json.Marshal(payload)
		must(e)
		req := httptest.NewRequest(method, path, bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req.WithContext(authn.WithPrincipal(ctx, user)))
		if rec.Code == 200 {
			must(json.Unmarshal(rec.Body.Bytes(), out))
		}
		return rec.Code
	}
	output := func(v any) { must(json.NewEncoder(os.Stdout).Encode(v)) }
	var o struct {
		gr.Overview
		Skills []copilot.GraphSkill `json:"skills"`
	}
	code := send("GET", "/api/cognitive/graph-reasoning/overview", nil, &o)
	if code != 200 {
		output(map[string]any{"code": code})
		return
	}
	if args.Skill == "" {
		output(o.Skills)
		return
	}
	i := slices.IndexFunc(o.Skills, func(s copilot.GraphSkill) bool { return s.ID == args.Skill })
	if i < 0 {
		panic("not listed")
	}
	s := o.Skills[i]
	p := copilot.GraphPage{Domain: o.Domain, Version: o.ModelVersion, GraphID: "GRAPH_QINGCHUAN_RING_DD", Revision: 1, Skill: s.ID, Preset: s.Preset, Objects: args.Objects}
	switch mode {
	case "all":
	case "canvas":
		p.CanvasOnly = true
		p.Canvas = []string{"PER-A", "ORG-A", "ASSET-A"}
	case "stale":
		p.Version = "expired"
	case "denied":
	default:
		panic("invalid page scope")
	}
	var reply copilot.Conversation
	code = send("POST", "/api/copilot/conversations", copilot.Request{Message: s.Label, Graph: &p}, &reply)
	if code != 200 {
		output(map[string]any{"code": code})
		return
	}
	if len(reply.Turns) != 1 || reply.Turns[0].Source != "skill" || reply.Turns[0].Skill == nil || reply.Turns[0].Skill.ID != s.ID {
		panic("incorrect skill")
	}
	turn := reply.Turns[0]
	rec := turn.Skill
	rec.ElapsedMS = 0
	result := map[string]any{"code": code, "answer": turn.Answer, "receipt": rec}
	if reply.Preview != nil {
		q := reply.Preview.Request
		if !slices.Equal(q.ScopeNodeIDs, p.Canvas) || q.Mode != s.Mode {
			panic("changed query scope or mode")
		}
		var direct gr.QueryResponse
		if send("POST", "/api/cognitive/graph-reasoning/query", q, &direct) != 200 || !reflect.DeepEqual(reply.Preview.Result, &direct) {
			panic("different page result")
		}
		if direct.Truncated || len(direct.Warnings) > 0 {
			panic("incomplete result")
		}
		b, e := json.Marshal(reply.Preview)
		must(e)
		sum := fmt.Sprintf("%x", sha256.Sum256(b))
		if out := os.Getenv("PREVIEW_DIR"); out != "" {
			must(os.WriteFile(filepath.Join(out, sum+".json"), b, 0600))
		}
		result["previewHash"] = sum
		result["sameAsGraphQuery"] = true
		result["request"] = q
		result["count"] = map[string]int{"nodes": len(direct.Graph.Nodes), "edges": len(direct.Graph.Edges), "paths": len(direct.Paths), "cycles": len(direct.Cycles)}
	}
	output(result)
}
