package transport

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"dintal.io/harvest/foundry/glossary"
	"dintal.io/harvest/foundry/groups"
	platformerrors "dintal.io/harvest/platform/errors"
)

// 源域术语库 (Glossary, T-029) 路由处理。前缀 /api/source/glossary。
//
// stats / terms / synonyms / dictionaries / categories 五组端点。
// 字典只读(从模型包派生)；术语可读写(走 store)。

// handleGlossaryStats GET /api/source/glossary/stats
func (s *server) handleGlossaryStats(w http.ResponseWriter, r *http.Request) {
	if !s.glossaryReady(w, r, http.MethodGet) {
		return
	}
	resp, err := s.deps.SourceGlossary.GetStats(r.Context())
	writeCognitiveResponse(w, resp, err)
}

// handleGlossaryTerms GET=list / POST=create  /api/source/glossary/terms
func (s *server) handleGlossaryTerms(w http.ResponseWriter, r *http.Request) {
	if s.deps.SourceGlossary == nil {
		http.Error(w, "source glossary service not configured", http.StatusNotImplemented)
		return
	}
	switch r.Method {
	case http.MethodGet:
		filter := glossary.SourceTermFilter{
			Category: r.URL.Query().Get("category"),
			Query:    r.URL.Query().Get("q"),
		}
		resp, err := s.deps.SourceGlossary.ListTerms(r.Context(), filter)
		if err == nil && resp != nil {
			gs, selected, ok := s.filterGroupRefs(w, r)
			if !ok {
				return
			}
			items := []glossary.SourceTerm{}
			for _, term := range resp.Items {
				if groups.Matches(gs, selected, groups.AssetRef{Kind: "terminology", ID: term.ID}) {
					items = append(items, term)
				}
			}
			resp.Items = items
		}
		writeCognitiveResponse(w, resp, err)
	case http.MethodPost:
		var t glossary.SourceTerm
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&t); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		resp, err := s.deps.SourceGlossary.CreateTerm(r.Context(), &t)
		if ve, ok := err.(*platformerrors.ValidationError); ok {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ve)
			return
		}
		writeCognitiveResponse(w, resp, err)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleGlossaryTermDetail GET=detail / PATCH=update  /api/source/glossary/terms/{id}
func (s *server) handleGlossaryTermDetail(w http.ResponseWriter, r *http.Request) {
	if s.deps.SourceGlossary == nil {
		http.Error(w, "source glossary service not configured", http.StatusNotImplemented)
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/source/glossary/terms/")
	if id == "" {
		http.Error(w, "term id required", http.StatusBadRequest)
		return
	}
	switch r.Method {
	case http.MethodGet:
		resp, err := s.deps.SourceGlossary.GetTerm(r.Context(), id)
		writeCognitiveResponse(w, resp, err)
	case http.MethodPatch:
		var fields map[string]any
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&fields); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		resp, err := s.deps.SourceGlossary.UpdateTerm(r.Context(), id, fields)
		writeCognitiveResponse(w, resp, err)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleGlossarySynonyms GET /api/source/glossary/synonyms
// 返回同义词归并组：标准词 + 其别名列表（有别名才进，空别名词不在此列）。
func (s *server) handleGlossarySynonyms(w http.ResponseWriter, r *http.Request) {
	if !s.glossaryReady(w, r, http.MethodGet) {
		return
	}
	resp, err := s.deps.SourceGlossary.ListSynonyms(r.Context())
	writeCognitiveResponse(w, resp, err)
}

// handleGlossaryDictionaries GET 列表 / POST 新建字典
func (s *server) handleGlossaryDictionaries(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		resp, err := s.deps.SourceGlossary.ListDictionaries(r.Context())
		writeCognitiveResponse(w, resp, err)
	case http.MethodPost:
		var d glossary.Dictionary
		if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		if err := s.deps.SourceGlossary.CreateDictionary(r.Context(), &d); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, d)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleGlossaryDictEntries GET 字典值列表 / POST 新建字典值
func (s *server) handleGlossaryDictEntries(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/source/glossary/dictionaries/")
	key := strings.TrimSuffix(rest, "/entries")
	key = strings.Trim(key, "/")
	if key == "" {
		http.Error(w, "dictionary key required", http.StatusBadRequest)
		return
	}
	switch r.Method {
	case http.MethodGet:
		resp, err := s.deps.SourceGlossary.GetDictionaryEntries(r.Context(), key)
		writeCognitiveResponse(w, resp, err)
	case http.MethodPost:
		var e glossary.DictionaryEntry
		if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		if err := s.deps.SourceGlossary.AddDictionaryEntry(r.Context(), key, e); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, e)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleGlossaryCategories GET /api/source/glossary/categories
func (s *server) handleGlossaryCategories(w http.ResponseWriter, r *http.Request) {
	if !s.glossaryReady(w, r, http.MethodGet) {
		return
	}
	resp, err := s.deps.SourceGlossary.GetCategories(r.Context())
	writeCognitiveResponse(w, resp, err)
}

// handleGlossaryTaxonomy GET /api/source/glossary/taxonomy?kind=domain|dept|filetype
// 返回带 Kind/Aliases/ParentID 的分类树，供文件目录采集器归一消费。
func (s *server) handleGlossaryTaxonomy(w http.ResponseWriter, r *http.Request) {
	if !s.glossaryReady(w, r, http.MethodGet) {
		return
	}
	kind := r.URL.Query().Get("kind")
	resp, err := s.deps.SourceGlossary.GetTaxonomy(r.Context(), kind)
	writeCognitiveResponse(w, resp, err)
}

// glossaryReady 公共守卫：服务已装配 + 方法匹配。
func (s *server) glossaryReady(w http.ResponseWriter, r *http.Request, method string) bool {
	if s.deps.SourceGlossary == nil {
		http.Error(w, "source glossary service not configured", http.StatusNotImplemented)
		return false
	}
	if r.Method != method {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return false
	}
	return true
}
