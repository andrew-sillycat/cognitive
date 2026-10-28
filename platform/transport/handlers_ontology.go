package transport

import (
	"net/http"
	"sort"
	"strings"
)

// handleOntologyModelPackActive 处理当前活跃本体的对象/关系类型列表（知识入图选映射目标用）：
//
//	GET /api/ontology/model-pack/active/types      → {items:[{key,label,properties}]}
//	GET /api/ontology/model-pack/active/relations   → {items:[{key,label,from_type,to_type}]}
//
// 只读投影当前 snapshot 的本体模型，不持有存储。
func (s *server) handleOntologyModelPackActive(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.Snapshot == nil {
		http.Error(w, "ontology snapshot not configured", http.StatusNotImplemented)
		return
	}
	model := s.deps.Snapshot.CurrentModel()
	if model == nil {
		http.Error(w, "ontology snapshot is nil", http.StatusServiceUnavailable)
		return
	}

	rest := strings.TrimPrefix(r.URL.Path, "/api/ontology/model-pack/active")
	rest = strings.Trim(rest, "/")

	switch rest {
	case "types":
		items := make([]ontologyTypeView, 0, len(model.EntityTypes))
		for key, et := range model.EntityTypes {
			props := make([]string, 0, len(et.Properties))
			for pk := range et.Properties {
				props = append(props, pk)
			}
			sort.Strings(props)
			label := et.Alias
			if label == "" {
				label = key
			}
			items = append(items, ontologyTypeView{Key: key, Label: label, Properties: props})
		}
		sort.Slice(items, func(i, j int) bool { return items[i].Key < items[j].Key })
		writeJSON(w, map[string]any{"snapshot": ontologySnapshotView{Domain: model.Domain, Version: model.Version}, "items": items})

	case "relations":
		items := make([]ontologyRelationView, 0, len(model.Relations))
		for _, rel := range model.Relations {
			label := rel.Alias
			if label == "" {
				label = rel.Type
			}
			items = append(items, ontologyRelationView{
				Key:      rel.Type,
				Label:    label,
				FromType: rel.SourceEntity,
				ToType:   rel.TargetEntity,
			})
		}
		sort.Slice(items, func(i, j int) bool { return items[i].Key < items[j].Key })
		writeJSON(w, map[string]any{"snapshot": ontologySnapshotView{Domain: model.Domain, Version: model.Version}, "items": items})

	default:
		http.NotFound(w, r)
	}
}

type ontologySnapshotView struct {
	Domain  string `json:"domain"`
	Version string `json:"version"`
}

// ontologyTypeView 对象类型投影（简单入图选映射目标）。
type ontologyTypeView struct {
	Key        string   `json:"key"`
	Label      string   `json:"label"`
	Properties []string `json:"properties"`
}

// ontologyRelationView 关系类型投影。
type ontologyRelationView struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	FromType string `json:"from_type"`
	ToType   string `json:"to_type"`
}
