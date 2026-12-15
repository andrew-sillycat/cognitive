package transport

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"

	"dintal.io/harvest/foundry/glossary"
	"dintal.io/harvest/foundry/groups"
	platformerrors "dintal.io/harvest/platform/errors"
)

// 源域术语库 (Glossary v2) 路由处理。前缀 /api/source/glossary。

func writeGlossaryError(w http.ResponseWriter, err error) bool {
	if err == nil {
		return false
	}
	var ve *platformerrors.ValidationError
	if errors.As(err, &ve) {
		writeJSONStatus(w, http.StatusBadRequest, ve)
		return true
	}
	if errors.Is(err, glossary.ErrTermNotFound) || errors.Is(err, glossary.ErrDictionaryNotFound) || errors.Is(err, glossary.ErrDictEntryNotFound) {
		writeJSONStatus(w, http.StatusNotFound, map[string]string{"message": err.Error()})
		return true
	}
	return false
}

// handleGlossaryStats GET /api/source/glossary/stats
func (s *server) handleGlossaryStats(w http.ResponseWriter, r *http.Request) {
	if !s.glossaryReady(w, r, http.MethodGet) {
		return
	}
	resp, err := s.deps.SourceGlossary.GetStats(r.Context())
	writeCognitiveResponse(w, resp, err)
}

// handleGlossaryTerms GET=list / POST=create /api/source/glossary/terms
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
			writeJSONStatus(w, http.StatusBadRequest, map[string]string{"message": "invalid json: " + err.Error()})
			return
		}
		resp, err := s.deps.SourceGlossary.CreateTerm(r.Context(), &t)
		if writeGlossaryError(w, err) {
			return
		}
		writeCognitiveResponse(w, resp, err)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleGlossaryTermDetail GET=detail / PATCH=update / DELETE=delete /api/source/glossary/terms/{id}
func (s *server) handleGlossaryTermDetail(w http.ResponseWriter, r *http.Request) {
	if s.deps.SourceGlossary == nil {
		http.Error(w, "source glossary service not configured", http.StatusNotImplemented)
		return
	}
	rawID := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/source/glossary/terms/"), "/")
	id, err := url.PathUnescape(rawID)
	if err != nil || id == "" {
		writeJSONStatus(w, http.StatusBadRequest, map[string]string{"message": "term id required"})
		return
	}
	switch r.Method {
	case http.MethodGet:
		resp, err := s.deps.SourceGlossary.GetTerm(r.Context(), id)
		if writeGlossaryError(w, err) {
			return
		}
		writeCognitiveResponse(w, resp, err)
	case http.MethodPatch:
		var fields map[string]any
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&fields); err != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]string{"message": "invalid json: " + err.Error()})
			return
		}
		resp, err := s.deps.SourceGlossary.UpdateTerm(r.Context(), id, fields)
		if writeGlossaryError(w, err) {
			return
		}
		writeCognitiveResponse(w, resp, err)
	case http.MethodDelete:
		err := s.deps.SourceGlossary.DeleteTerm(r.Context(), id)
		if writeGlossaryError(w, err) {
			return
		}
		if err != nil {
			writeCognitiveResponse(w, nil, err)
			return
		}
		writeJSONStatus(w, http.StatusOK, map[string]string{"deleted": id})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleGlossarySynonyms GET /api/source/glossary/synonyms
func (s *server) handleGlossarySynonyms(w http.ResponseWriter, r *http.Request) {
	if !s.glossaryReady(w, r, http.MethodGet) {
		return
	}
	resp, err := s.deps.SourceGlossary.ListSynonyms(r.Context())
	writeCognitiveResponse(w, resp, err)
}

// handleGlossaryBindings GET /api/source/glossary/bindings
func (s *server) handleGlossaryBindings(w http.ResponseWriter, r *http.Request) {
	if !s.glossaryReady(w, r, http.MethodGet) {
		return
	}
	resp, err := s.deps.SourceGlossary.ListTermBindings(r.Context())
	writeCognitiveResponse(w, resp, err)
}

// handleGlossaryDictionaries GET 列表 / POST 新建工作区码表
func (s *server) handleGlossaryDictionaries(w http.ResponseWriter, r *http.Request) {
	if s.deps.SourceGlossary == nil {
		http.Error(w, "source glossary service not configured", http.StatusNotImplemented)
		return
	}
	switch r.Method {
	case http.MethodGet:
		resp, err := s.deps.SourceGlossary.ListDictionaries(r.Context())
		writeCognitiveResponse(w, resp, err)
	case http.MethodPost:
		var d glossary.Dictionary
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&d); err != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]string{"message": "invalid json: " + err.Error()})
			return
		}
		item, err := s.deps.SourceGlossary.CreateDictionary(r.Context(), &d)
		if writeGlossaryError(w, err) {
			return
		}
		if err != nil {
			writeCognitiveResponse(w, nil, err)
			return
		}
		writeJSONStatus(w, http.StatusCreated, item)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleGlossaryDictionaryImport POST /api/source/glossary/dictionaries/import
// 支持 JSON 批量导入（{"dictionaries":[...]} 或 [...] 或单对象）与 multipart/form-data（CSV / JSON 文件）。
func (s *server) handleGlossaryDictionaryImport(w http.ResponseWriter, r *http.Request) {
	if s.deps.SourceGlossary == nil {
		http.Error(w, "source glossary service not configured", http.StatusNotImplemented)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	ct := r.Header.Get("Content-Type")
	var dicts []glossary.Dictionary
	if strings.HasPrefix(ct, "multipart/form-data") {
		if err := r.ParseMultipartForm(4 << 20); err != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]string{"message": "无法解析上传表单: " + err.Error()})
			return
		}
		file, hdr, err := r.FormFile("file")
		if err != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]string{"message": "请上传码表文件"})
			return
		}
		defer file.Close()
		raw, err := io.ReadAll(io.LimitReader(file, 4<<20))
		if err != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]string{"message": "读取上传文件失败"})
			return
		}
		dictKey := strings.TrimSpace(r.FormValue("dict_key"))
		dictAlias := strings.TrimSpace(r.FormValue("alias"))
		baseName := strings.TrimSuffix(filepath.Base(hdr.Filename), filepath.Ext(hdr.Filename))
		if dictKey == "" {
			dictKey = baseName
		}
		if dictAlias == "" {
			dictAlias = dictKey
		}
		parsed, parseErr := parseImportedDictionaries(raw, dictKey, dictAlias)
		if parseErr != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]string{"message": parseErr.Error()})
			return
		}
		dicts = parsed
	} else {
		raw, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
		if err != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]string{"message": "读取请求体失败"})
			return
		}
		parsed, parseErr := parseImportedDictionaries(raw, "", "")
		if parseErr != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]string{"message": parseErr.Error()})
			return
		}
		dicts = parsed
	}
	items, err := s.deps.SourceGlossary.ImportDictionaries(r.Context(), dicts)
	if writeGlossaryError(w, err) {
		return
	}
	if err != nil {
		writeCognitiveResponse(w, nil, err)
		return
	}
	writeJSONStatus(w, http.StatusOK, map[string]any{"items": items})
}

func parseImportedDictionaries(raw []byte, fallbackKey, fallbackAlias string) ([]glossary.Dictionary, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil, &platformerrors.ValidationError{Field: "file", Message: "导入内容为空"}
	}
	if trimmed[0] == '[' {
		var list []glossary.Dictionary
		if err := json.Unmarshal(trimmed, &list); err != nil {
			return nil, &platformerrors.ValidationError{Field: "file", Message: "JSON 码表数组解析失败: " + err.Error()}
		}
		return list, nil
	}
	if trimmed[0] == '{' {
		var wrapper struct {
			Dictionaries []glossary.Dictionary `json:"dictionaries"`
		}
		if err := json.Unmarshal(trimmed, &wrapper); err == nil && wrapper.Dictionaries != nil {
			return wrapper.Dictionaries, nil
		}
		var single glossary.Dictionary
		if err := json.Unmarshal(trimmed, &single); err != nil {
			return nil, &platformerrors.ValidationError{Field: "file", Message: "JSON 码表对象解析失败: " + err.Error()}
		}
		if single.Key == "" {
			single.Key = fallbackKey
		}
		if single.Alias == "" {
			single.Alias = fallbackAlias
		}
		return []glossary.Dictionary{single}, nil
	}
	// CSV 格式：支持 code,label,meaning（首行若为表头 code/编码 自动跳过）
	reader := csv.NewReader(bytes.NewReader(trimmed))
	reader.FieldsPerRecord = -1
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, &platformerrors.ValidationError{Field: "file", Message: "CSV 解析失败: " + err.Error()}
	}
	entries := make([]glossary.DictionaryEntry, 0, len(rows))
	for idx, row := range rows {
		if len(row) < 2 {
			continue
		}
		c := strings.TrimSpace(strings.TrimPrefix(row[0], "\ufeff"))
		l := strings.TrimSpace(row[1])
		m := ""
		if len(row) >= 3 {
			m = strings.TrimSpace(row[2])
		}
		if idx == 0 && (strings.EqualFold(c, "code") || c == "编码" || c == "源端编码") {
			continue
		}
		if c == "" && l == "" {
			continue
		}
		entries = append(entries, glossary.DictionaryEntry{Code: c, Label: l, Meaning: m})
	}
	return []glossary.Dictionary{{Key: fallbackKey, Alias: fallbackAlias, Entries: entries}}, nil
}

// handleGlossaryDictEntries 处理 /api/source/glossary/dictionaries/{key}、{key}/entries 及 {key}/entries/{code}
func (s *server) handleGlossaryDictEntries(w http.ResponseWriter, r *http.Request) {
	if s.deps.SourceGlossary == nil {
		http.Error(w, "source glossary service not configured", http.StatusNotImplemented)
		return
	}
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/source/glossary/dictionaries/"), "/")
	if rest == "" {
		writeJSONStatus(w, http.StatusBadRequest, map[string]string{"message": "dictionary key required"})
		return
	}
	parts := strings.Split(rest, "/")
	key, err := url.PathUnescape(parts[0])
	if err != nil || key == "" {
		writeJSONStatus(w, http.StatusBadRequest, map[string]string{"message": "invalid dictionary key"})
		return
	}

	// Case 1: /api/source/glossary/dictionaries/{key}
	if len(parts) == 1 {
		switch r.Method {
		case http.MethodGet:
			resp, err := s.deps.SourceGlossary.GetDictionaryEntries(r.Context(), key)
			if writeGlossaryError(w, err) {
				return
			}
			writeCognitiveResponse(w, resp, err)
		case http.MethodDelete:
			err := s.deps.SourceGlossary.DeleteDictionary(r.Context(), key)
			if writeGlossaryError(w, err) {
				return
			}
			if err != nil {
				writeCognitiveResponse(w, nil, err)
				return
			}
			writeJSONStatus(w, http.StatusOK, map[string]string{"deleted": key})
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}

	// Case 2: /api/source/glossary/dictionaries/{key}/entries
	if len(parts) == 2 && parts[1] == "entries" {
		switch r.Method {
		case http.MethodGet:
			resp, err := s.deps.SourceGlossary.GetDictionaryEntries(r.Context(), key)
			if writeGlossaryError(w, err) {
				return
			}
			writeCognitiveResponse(w, resp, err)
		case http.MethodPost:
			var e glossary.DictionaryEntry
			if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&e); err != nil {
				writeJSONStatus(w, http.StatusBadRequest, map[string]string{"message": "invalid json: " + err.Error()})
				return
			}
			err := s.deps.SourceGlossary.AddDictionaryEntry(r.Context(), key, e)
			if writeGlossaryError(w, err) {
				return
			}
			if err != nil {
				writeCognitiveResponse(w, nil, err)
				return
			}
			writeJSONStatus(w, http.StatusOK, e)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}

	// Case 3: /api/source/glossary/dictionaries/{key}/entries/{code}
	if len(parts) == 3 && parts[1] == "entries" {
		code, err := url.PathUnescape(parts[2])
		if err != nil || code == "" {
			writeJSONStatus(w, http.StatusBadRequest, map[string]string{"message": "entry code required"})
			return
		}
		if r.Method != http.MethodDelete {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		delErr := s.deps.SourceGlossary.DeleteDictionaryEntry(r.Context(), key, code)
		if writeGlossaryError(w, delErr) {
			return
		}
		if delErr != nil {
			writeCognitiveResponse(w, nil, delErr)
			return
		}
		writeJSONStatus(w, http.StatusOK, map[string]string{"deleted": code})
		return
	}

	http.NotFound(w, r)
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
