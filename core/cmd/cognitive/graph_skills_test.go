package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"dintal.io/harvest/aip/copilot"
	graph "dintal.io/harvest/foundry/graphreasoning"
	"dintal.io/harvest/platform/authn"
)

// Use the installed read-only principal, synthetic ledger, published ontology
// and production handler. Every skill must agree with a plain graph query.
func checkGraphSkills(t *testing.T, handler http.Handler, user, other authn.Principal, raw string, run func(string) graph.QueryResponse) {
	var overview struct {
		graph.Overview
		Skills []copilot.GraphSkill `json:"skills"`
	}
	if err := json.Unmarshal([]byte(raw), &overview); err != nil || len(overview.Skills) != 4 {
		t.Fatalf("catalog: %v %+v", err, overview.Skills)
	}
	base := copilot.GraphPage{Domain: overview.Domain, Version: overview.ModelVersion, GraphID: "GRAPH_QINGCHUAN_RING_DD", Revision: 1}
	request := func(who authn.Principal, msg string, page copilot.GraphPage, status int) copilot.Conversation {
		t.Helper()
		return requestGraphSkill(t, handler, who, msg, page, status)
	}
	for _, test := range []struct {
		idx             int
		message, answer string
		objects         []string
	}{
		{0, "查看 样例·林甲 到 样例·一号厂房 的 路径", "17 条路径，最短 2 跳，共 3 条", []string{"PER-A", "ASSET-A"}},
		{1, "展开林甲的一跳关联", "4 个对象、5 条关系", []string{"林甲"}},
		{2, "林甲在青川制造的 73% 怎么来的", "合计 73.00%", []string{"ORG-A"}},
		{3, "青川集团卷入了哪些互保环", "1 个闭环", []string{"ORG-B"}},
	} {
		for _, manual := range []bool{false, true} {
			p, msg := base, test.message
			d := overview.Skills[test.idx]
			if manual {
				p.Skill, p.Preset, p.Objects = d.ID, d.Preset, test.objects
				msg = d.Label
			}
			c := request(user, msg, p, 200)
			turn := c.Turns[0]
			if turn.Skill.ID != d.ID || turn.Skill.Status != "complete" || !strings.Contains(turn.Answer, test.answer) || len(turn.Skill.Evidence) == 0 || c.Preview == nil {
				t.Fatalf("%s %+v", msg, turn)
			}
			if manual && !strings.Contains(c.Title, test.objects[0]) {
				t.Fatalf("manual skill title does not identify the subject: %q", c.Title)
			}
			query, _ := json.Marshal(c.Preview.Request)
			expected := run(string(query))
			fn := []string{"graphFindPaths", "graphExpand", "graphPenetrate", "graphCycles"}[test.idx]
			got, page := turn.Skill.Run, expected.FunctionRun
			if turn.Skill.Version != "2" || d.FunctionID != fn || got == nil || page == nil || got.ID != fn || got.Version != "1.0.0" || got.RunID == "" || got.RunID == page.RunID || got.ID != page.ID || got.RequestHash != page.RequestHash || !reflect.DeepEqual(got, c.Preview.Result.FunctionRun) {
				t.Fatalf("unbound call %+v, page %+v", turn.Skill, page)
			}
			t.Logf("%s@%s manual=%t page=skill %s", got.ID, got.Version, manual, test.answer)
			if !reflect.DeepEqual(c.Preview.Result.Paths, expected.Paths) || !reflect.DeepEqual(c.Preview.Result.Cycles, expected.Cycles) || !reflect.DeepEqual(c.Preview.Result.Penetration, expected.Penetration) ||
				!reflect.DeepEqual(c.Preview.Result.Graph, expected.Graph) || !reflect.DeepEqual(c.Preview.Result.Warnings, expected.Warnings) || c.Preview.Result.Truncated != expected.Truncated {
				t.Fatalf("different results for %s", query)
			}
			req := httptest.NewRequest("GET", "/api/copilot/conversations/"+c.ID, nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req.WithContext(authn.WithPrincipal(t.Context(), user)))
			if rec.Code != 200 || strings.Contains(rec.Body.String(), `"preview"`) || strings.Contains(rec.Body.String(), `"properties"`) {
				t.Fatalf("unexpected history %.300s", rec.Body.String())
			}
		}
	}
	p := base
	p.Selected = []string{"PER-A", "ASSET-A"}
	if c := request(user, "查这两个之间的路径", p, 200); c.Preview == nil || len(c.Preview.Result.Paths) != 17 {
		t.Fatal(c.Turns[0].Answer)
	}
	p.Selected = []string{"ASSET-A"}
	if c := request(user, "从林甲到这个押品呢", p, 200); c.Preview == nil || len(c.Preview.Result.Paths) != 17 {
		t.Fatal(c.Turns[0].Answer)
	}
	if c := request(user, "林甲到它呢", p, 200); c.Preview == nil || len(c.Preview.Result.Paths) != 17 {
		t.Fatal(c.Turns[0].Answer)
	}
	p = base
	partial := request(user, "查找林甲的路径", p, 200)
	if partial.Preview != nil || !reflect.DeepEqual(partial.Turns[0].Skill.Endpoints, []string{"PER-A", ""}) {
		t.Fatalf("missing endpoint: %+v", partial.Turns[0])
	}
	p.Skill, p.Objects = "graph.find_paths", partial.Turns[0].Skill.Endpoints
	if c := request(user, "一号厂房", p, 200); c.Preview == nil || len(c.Preview.Result.Paths) != 17 {
		t.Fatal(c.Turns[0].Answer)
	}
	p = base
	for _, test := range []struct {
		question string
		count    int
	}{
		{"查林甲到一号厂房", 17}, {"林甲到一号厂房", 17}, {"查看林甲到一号厂房的最短路径", 17}, {"林甲到一号厂房的路径只看实际控制和押品物权归属", 1},
		{"林甲到一号厂房的路径，正向", 9}, {"林甲到一号厂房的路径，反向", 0}, {"林甲到一号厂房的路径，最多两跳", 3},
	} {
		c := request(user, test.question, p, 200)
		if c.Preview == nil || len(c.Preview.Result.Paths) != test.count {
			t.Fatalf("%s %s", test.question, c.Turns[0].Answer)
		}
	}
	if c := request(user, "林甲涉及哪些互保闭环", p, 200); c.Preview == nil || !strings.Contains(c.Turns[0].Answer, "林甲 参与了 0 个闭环") || c.Preview.Anchor != "PER-A" || len(c.Preview.Result.Cycles) != 0 || len(c.Preview.Result.Graph.Edges) != 0 {
		t.Fatal(c.Turns[0].Answer)
	}
	p.CanvasOnly = true
	for _, question := range []string{"查找路径", "林甲和一号厂房有什么关系", "展开关联"} {
		if c := request(user, question, p, 200); c.Preview != nil || c.Turns[0].Skill.Status != "clarify" {
			t.Fatal(c.Turns[0].Answer)
		}
	}
	p.Canvas = []string{"PER-A", "ASSET-A"}
	if c := request(user, "林甲和一号厂房有什么关系", p, 200); c.Preview == nil || len(c.Preview.Result.Paths) != 0 {
		t.Fatal(c.Turns[0].Answer)
	}
	p.Canvas = append(p.Canvas, "ORG-A")
	if c := request(user, "林甲到一号厂房的路径", p, 200); c.Preview == nil || len(c.Preview.Result.Paths) != 3 {
		t.Fatal(c.Turns[0].Answer)
	}
	for _, manual := range []bool{false, true} {
		narrow := p
		narrow.Selected = nil
		if manual {
			narrow.Skill = "graph.find_paths"
			narrow.Objects = []string{"PER-A", "ASSET-A"}
		}
		question := "林甲到一号厂房的路径"
		if manual {
			question = "查找路径"
		}
		c := request(user, question, narrow, 200)
		if c.Preview == nil || len(c.Preview.Result.Paths) != 3 {
			t.Fatal(c.Turns[0].Answer)
		}
		raw, _ := json.Marshal(c.Preview.Request)
		if !reflect.DeepEqual(run(string(raw)).Paths, c.Preview.Result.Paths) {
			t.Fatal("stale canvas")
		}
		for _, test := range []struct {
			idx              int
			question, object string
		}{
			{1, "展开林甲的一跳关联", "PER-A"},
			{2, "林甲在青川制造的 73% 怎么来的", "ORG-A"},
			{3, "青川制造卷入了哪些互保环", "ORG-A"},
		} {
			scoped, message := p, test.question
			scoped.Selected = nil
			if manual {
				skill := overview.Skills[test.idx]
				scoped.Skill, scoped.Preset, scoped.Objects = skill.ID, skill.Preset, []string{test.object}
				message = skill.Label
			}
			result := request(user, message, scoped, 200)
			if test.idx == 1 {
				if result.Preview != nil || result.Turns[0].Skill.Status != "clarify" || !strings.Contains(result.Turns[0].Answer, "仅画布") {
					t.Fatal("outward expansion must ask before leaving the canvas")
				}
				continue
			}
			preview := result.Preview
			if preview == nil || !reflect.DeepEqual(preview.Request.ScopeNodeIDs, p.Canvas) {
				t.Fatalf("missing canvas restriction for %s: %s", message, result.Turns[0].Answer)
			}
			body, err := json.Marshal(preview.Request)
			if err != nil {
				t.Fatal(err)
			}
			page := run(string(body))
			if !reflect.DeepEqual(page.Graph, preview.Result.Graph) || !reflect.DeepEqual(page.Penetration, preview.Result.Penetration) || !reflect.DeepEqual(page.Cycles, preview.Result.Cycles) {
				t.Fatalf("page differs for scoped %s", message)
			}
			if test.idx == 2 {
				r := page.Penetration
				if r == nil || len(r.Holders) != 1 || r.Holders[0].HolderID != "PER-A" || r.Holders[0].TotalBps != 2500 {
					t.Fatalf("unexpected canvas ownership: %+v", r)
				}
			} else if page.Mode != "cycles" || len(page.Cycles) != 0 || len(page.Graph.Edges) != 0 {
				t.Fatal("off-canvas cycle returned")
			}
		}
	}
	p = base
	for _, question := range []string{"林甲到林甲的路径", "林甲到不存在的厂房的路径", "林甲股权穿透", "请保存并共享底稿", "查找路径怎么用", "查看青川到林甲的路径"} {
		if c := request(user, question, p, 200); c.Preview != nil {
			t.Fatal(question)
		}
	}
	p.Skill, p.Preset = "graph.cycles", "credit_sandbox"
	request(user, "互保闭环", p, 409)
	p = base
	noCycle := base
	noCycle.CanvasOnly = true
	noCycle.Canvas = []string{"PER-A", "ORG-A", "ASSET-A"}
	noCycle.Skill, noCycle.Preset, noCycle.Objects = "graph.cycles", "guarantee_cycles", []string{"ORG-A"}
	if c := request(user, "互保闭环", noCycle, 200); c.Preview == nil || len(c.Preview.Result.Cycles) != 0 || !strings.Contains(c.Turns[0].Answer, "0 个闭环") {
		t.Fatalf("non-member %+v", c.Turns[0])
	}
	p.Version = "stale"
	request(user, "互保闭环", p, 409)
	p = base
	p.Skill = "graph.simulate"
	request(user, "模拟", p, 409)
	request(other, "查找路径", base, 409)
	denied := user
	denied.Permissions = nil
	request(denied, "互保闭环", base, 403)
}

func requestGraphSkill(t *testing.T, handler http.Handler, who authn.Principal, msg string, page copilot.GraphPage, status int) copilot.Conversation {
	t.Helper()
	body, _ := json.Marshal(copilot.Request{Message: msg, Graph: &page})
	req := httptest.NewRequest("POST", "/api/copilot/conversations", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(authn.WithPrincipal(t.Context(), who))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != status {
		t.Fatalf("%s: %d want %d %.250s", msg, rec.Code, status, rec.Body.String())
	}
	var c copilot.Conversation
	if status == 200 {
		if err := json.Unmarshal(rec.Body.Bytes(), &c); err != nil || len(c.Turns) != 1 || c.Turns[0].Skill == nil {
			t.Fatalf("%s: %.450s", msg, rec.Body.String())
		}
	}
	return c
}
