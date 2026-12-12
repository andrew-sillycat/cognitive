package transport

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"dintal.io/harvest/foundry/factingestion"
	"dintal.io/ontology/schema"
)

// Preview a single caller-supplied row against one active schema snapshot.
// This path deliberately does not resolve connectors or persist a mapping.
func (s *server) handleMoneyPreview(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Domain   string            `json:"domain"`
		Version  string            `json:"version"`
		Property string            `json:"property"`
		FieldMap map[string]string `json:"field_map"`
		Row      map[string]any    `json:"row"`
	}
	fail := func(status int, msg string) { writeJSONStatus(w, status, map[string]string{"error": msg}) }
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.UseNumber()
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil || dec.Decode(new(any)) != io.EOF {
		fail(http.StatusBadRequest, "请提供单个有效的 JSON 预览请求。")
		return
	}
	if req.Domain == "" || req.Version == "" || req.Property == "" || req.Row == nil || len(req.FieldMap) == 0 {
		fail(http.StatusBadRequest, "请提供模型域、版本、属性、字段映射和单条源记录。")
		return
	}
	if s.deps.Snapshot == nil {
		fail(http.StatusServiceUnavailable, "模型尚未加载。")
		return
	}
	model := s.deps.Snapshot.CurrentModel()
	if model == nil {
		fail(http.StatusServiceUnavailable, "模型尚未加载。")
		return
	}
	if model.Domain != req.Domain || model.Version != req.Version {
		fail(http.StatusConflict, "模型已切换，请刷新后重新预览。")
		return
	}
	entity := r.PathValue("entity")
	def, ok := model.EntityTypes[entity].Properties[req.Property]
	if !ok || def.Type != schema.ValueTypeStruct || def.StructRef != schema.BuiltinStructMoney {
		fail(http.StatusUnprocessableEntity, "请选择当前模型中已声明的 Money 属性。")
		return
	}
	for src, dst := range req.FieldMap {
		if strings.TrimSpace(src) == "" || dst != req.Property && !strings.HasPrefix(dst, req.Property+".") {
			fail(http.StatusUnprocessableEntity, "字段映射必须指向同一金额属性。")
			return
		}
	}
	binding := schema.SourceMappingDef{BindsEntity: entity, FieldMap: req.FieldMap}
	writeJSON(w, factingestion.PreviewMoney(req.Property, binding, req.Row))
}
