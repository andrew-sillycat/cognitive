package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"dintal.io/harvest/intent"
	"dintal.io/harvest/internal/demo/provider"
	"dintal.io/ontology/loader"
	"dintal.io/ontology/schema"
	"gopkg.in/yaml.v3"
)

//go:embed index.html
var indexHTML embed.FS

func main() {
	packPath := "model_packs/auto_retail"
	if len(os.Args) > 1 {
		packPath = os.Args[1]
	}
	if !strings.HasSuffix(packPath, ".yaml") && !strings.HasSuffix(packPath, ".yml") {
		packPath = filepath.Join(packPath, "ontology.yaml")
	}

	model, err := loader.LoadYAML(packPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load model: %v\n", err)
		os.Exit(1)
	}

	idx := intent.BuildMatchIndex(model)

	var embClient *provider.EmbeddingClient
	var llmResolver intent.LLMResolver
	var semanticIdx *intent.SemanticIndex

	// 加载模型配置
	cfgPath := "config.yaml"
	if len(os.Args) > 2 {
		cfgPath = os.Args[2]
	}
	if data, err := os.ReadFile(cfgPath); err == nil {
		var cfg provider.Config
		if err := yaml.Unmarshal(data, &cfg); err == nil {
			cfg.Embedding.APIKey = expandEnv(cfg.Embedding.APIKey)
			cfg.LLM.APIKey = expandEnv(cfg.LLM.APIKey)
			if cfg.Embedding.BaseURL != "" && cfg.Embedding.APIKey != "" {
				embClient = provider.NewEmbeddingClient(cfg.Embedding)
				semanticIdx = buildSemanticIndex(model, embClient)
				fmt.Printf("  embedding: %s (%s)\n", cfg.Embedding.Model, cfg.Embedding.BaseURL)
			}
			if cfg.LLM.BaseURL != "" && cfg.LLM.APIKey != "" {
				llmResolver = provider.NewLLMClient(cfg.LLM)
				fmt.Printf("  llm: %s (%s)\n", cfg.LLM.Model, cfg.LLM.BaseURL)
			}
			fmt.Printf("loaded provider config from %s\n", cfgPath)
		}
	}

	router := intent.NewRouter(idx, semanticIdx, llmResolver)

	// 静态文件
	http.Handle("/", http.FileServer(http.FS(indexHTML)))
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// 意图识别 API
	http.HandleFunc("/api/intent", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		if q == "" {
			http.Error(w, "missing q", 400)
			return
		}
		result := router.Route(q)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	})

	// 意图调试 API — 返回各层中间结果
	http.HandleFunc("/intent/debug", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "POST only", 405)
			return
		}
		var req struct {
			Query string `json:"query"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Query == "" {
			http.Error(w, "invalid request", 400)
			return
		}

		debug := debugRoute(req.Query, idx, semanticIdx, llmResolver, embClient)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(debug)
	})

	addr := ":9090"
	fmt.Printf("intent-test running at http://localhost%s\n", addr)
	fmt.Printf("  调试面板: http://localhost%s/static/intent-debug.html\n", addr)
	http.ListenAndServe(addr, nil)
}

type debugResult struct {
	ResolvedBy string      `json:"resolved_by"`
	L1MS       float64     `json:"l1_ms"`
	L2MS       float64     `json:"l2_ms,omitempty"`
	L3MS       float64     `json:"l3_ms,omitempty"`
	L1         *layerState `json:"l1"`
	L2         *layerState `json:"l2"`
	Intent     *intent.Intent `json:"intent"`
}

type layerState struct {
	Entities    []intent.EntityRef `json:"entities"`
	Operation   string             `json:"operation"`
	Properties  []string           `json:"properties"`
	Relation    string             `json:"relation"`
	Constraints map[string]any     `json:"constraints"`
}

func debugRoute(query string, idx *intent.MatchIndex, si *intent.SemanticIndex, llm intent.LLMResolver, enc *provider.EmbeddingClient) *debugResult {
	result := &debugResult{
		L1: &layerState{Entities: []intent.EntityRef{}, Properties: []string{}, Constraints: map[string]any{}},
		L2: &layerState{Entities: []intent.EntityRef{}, Properties: []string{}, Constraints: map[string]any{}},
	}

	// L1
	t0 := time.Now()
	l1Result := intent.RuleMatch(query, idx)
	result.L1MS = float64(time.Since(t0).Microseconds()) / 1000.0

	if l1Result != nil {
		result.L1.Entities = l1Result.Entities
		result.L1.Operation = l1Result.Operation
		result.L1.Properties = l1Result.Properties
		result.L1.Constraints = l1Result.Constraints
		if l1Result.IsComplete() {
			result.ResolvedBy = "rule"
			result.Intent = l1Result
			return result
		}
	}

	// L2
	if si != nil {
		t1 := time.Now()
		partial := l1Result
		if partial == nil {
			partial = &intent.Intent{Constraints: map[string]any{}}
		}
		l2Result, _ := si.Match(query, partial)
		result.L2MS = float64(time.Since(t1).Microseconds()) / 1000.0
		result.L2.Entities = l2Result.Entities
		result.L2.Properties = l2Result.Properties
		result.L2.Relation = l2Result.Relation
		if l2Result.IsComplete() {
			result.ResolvedBy = "embedding"
			result.Intent = l2Result
			return result
		}
		l1Result = l2Result
	}

	// L3
	if llm != nil {
		t2 := time.Now()
		ctx := ""
		if l1Result != nil && len(l1Result.Entities) > 0 {
			ctx = "已识别实体: " + l1Result.Entities[0].Type
		}
		l3Result, err := llm.Resolve(query, ctx)
		result.L3MS = float64(time.Since(t2).Milliseconds())
		if err == nil && l3Result != nil {
			result.ResolvedBy = "llm"
			result.Intent = l3Result
			return result
		}
	}

	// 全部 miss
	if l1Result != nil {
		result.Intent = l1Result
	} else {
		result.Intent = &intent.Intent{
			UnresolvedSpans: []string{query},
			Trace:           []string{"L1:miss", "L2:miss", "L3:miss"},
		}
	}
	return result
}

func buildSemanticIndex(model *schema.OntologyModel, enc *provider.EmbeddingClient) *intent.SemanticIndex {
	// 从本体模型构建语义索引（无 DB 时直接从 YAML 模型构建）
	si := intent.NewSemanticIndex(enc, intent.SemanticIndexConfig{})

	var entities []intent.EntityEntry
	var properties []intent.PropertyEntry
	var relations []intent.RelationEntry

	for name, td := range model.EntityTypes {
		text := name + " " + td.Alias + " " + td.Description
		vec, err := enc.Encode(text)
		if err != nil {
			fmt.Printf("  warn: encode entity %s: %v\n", name, err)
			continue
		}
		entities = append(entities, intent.EntityEntry{ID: name, Text: text, Vec: vec})

		for pname, pd := range td.Properties {
			ptext := pd.DisplayLabel + " " + pname + " " + pd.Description
			pvec, err := enc.Encode(ptext)
			if err != nil {
				continue
			}
			properties = append(properties, intent.PropertyEntry{EntityType: name, Name: pname, Text: ptext, Vec: pvec})
		}
	}

	for _, rel := range model.Relations {
		text := rel.Type + " " + rel.Alias + " " + rel.Description
		vec, err := enc.Encode(text)
		if err != nil {
			continue
		}
		relations = append(relations, intent.RelationEntry{Type: rel.Type, Text: text, Vec: vec})
	}

	si.Load(entities, properties, relations)
	fmt.Printf("  semantic index: %d entities, %d properties, %d relations\n", len(entities), len(properties), len(relations))
	return si
}

func expandEnv(s string) string {
	if strings.HasPrefix(s, "${") && strings.HasSuffix(s, "}") {
		return os.Getenv(s[2 : len(s)-1])
	}
	return s
}
