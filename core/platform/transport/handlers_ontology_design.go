package transport

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"dintal.io/harvest/foundry/ontologydesign"
	"dintal.io/harvest/platform/authn"
)

const designRoot = "/api/cognitive/ontology-design"

func (s *server) registerOntologyDesign(mux *http.ServeMux) {
	mux.HandleFunc("POST "+designRoot+"/join-tables", s.ontologyDesignHandler("", "generate-join"))
	mux.HandleFunc("POST "+designRoot+"/blueprints/extract", s.ontologyDesignHandler("blueprint", "extract-blueprint"))
	mux.HandleFunc("GET "+designRoot+"/blueprints/{key}/diagnose", s.ontologyDesignHandler("blueprint", "diagnose-blueprint"))
	mux.HandleFunc("GET "+designRoot+"/blueprints/{key}/critique", s.ontologyDesignHandler("blueprint", "critique-solution"))
	mux.HandleFunc("GET "+designRoot+"/blueprints/{key}/pack", s.ontologyDesignHandler("blueprint", "export-solution-pack"))
	mux.HandleFunc("GET "+designRoot+"/solution-designer/references", s.ontologyDesignHandler("blueprint", "list-solution-references"))
	mux.HandleFunc("GET "+designRoot, s.ontologyDesignHandler("", "read"))
	mux.HandleFunc("GET "+designRoot+"/releases", s.ontologyDesignHandler("", "list-releases"))
	mux.HandleFunc("GET "+designRoot+"/releases/diff", s.ontologyDesignHandler("", "diff-releases"))
	mux.HandleFunc("POST "+designRoot+"/releases/rollback", s.ontologyDesignHandler("", "rollback-release"))
	mux.HandleFunc("GET "+designRoot+"/precheck", s.ontologyDesignHandler("", "precheck"))
	mux.HandleFunc("POST "+designRoot+"/publish", s.ontologyDesignHandler("", "publish"))
	mux.HandleFunc("GET "+designRoot+"/export", s.ontologyDesignHandler("", "export"))
	mux.HandleFunc("POST "+designRoot+"/reset", s.ontologyDesignHandler("", "reset"))
	mux.HandleFunc("PATCH "+designRoot+"/relations/{key}/source", s.ontologyDesignHandler("relation_source", "update"))
	for path, kind := range map[string]string{
		"/entities":                    "entity",
		"/entities/{owner}/properties": "property",
		"/entities/{owner}/interfaces": "entity_interface",
		"/interfaces":                  "interface",
		"/actions":                     "action",
		"/graph-templates":             "graph_template",
		"/journeys":                    "journey",
		"/blueprints":                  "blueprint",
		"/log-object-types":            "log_object_type",
		"/relations":                   "relation",
		"/structs":                     "struct",
	} {
		mux.HandleFunc("POST "+designRoot+path, s.ontologyDesignHandler(kind, "create"))
		mux.HandleFunc("PATCH "+designRoot+path+"/{key}", s.ontologyDesignHandler(kind, "update"))
		mux.HandleFunc("DELETE "+designRoot+path+"/{key}", s.ontologyDesignHandler(kind, "delete"))
	}
}

// The response is the authoritative revision, including cascading projections
// (e.g. the entity and both relation endpoints). No second, racing list call.
type designResponse struct {
	*ontologydesign.Document
	CanWrite   bool `json:"can_write"`
	CanPublish bool `json:"can_publish"`
}

type precheckResponse struct {
	*ontologydesign.PrecheckReport
	CanPublish bool `json:"can_publish"`
}

type publishResponse struct {
	*ontologydesign.Document
	CanWrite         bool                                 `json:"can_write"`
	CanPublish       bool                                 `json:"can_publish"`
	PreviousBase     string                               `json:"previous_base"`
	PreviousVersion  string                               `json:"previous_version"`
	MigratedViews    int                                  `json:"migrated_views"`
	ProvisionedViews []string                             `json:"provisioned_views,omitempty"`
	ViewReceipts     []ontologydesign.SolutionViewReceipt `json:"view_receipts,omitempty"`
}

// A nil *string alone cannot distinguish an omitted PATCH field from JSON
// null. Pass an explicit null through as empty so the service rejects it.
type relationText struct{ value *string }

func (field *relationText) UnmarshalJSON(data []byte) error {
	field.value = new(string)
	return json.Unmarshal(data, field.value)
}

func hasOntologyPublishPermission(r *http.Request) bool {
	return hasFactoryPermission(r, "factory:publish") || hasFactoryPermission(r, "ontology:publish")
}

func (s *server) ontologyDesignHandler(kind, action string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		fail := func(code int, msg string) {
			writeJSONStatus(w, code, map[string]string{"message": msg})
		}
		ctx := r.Context()
		tenant, org, actor := strings.TrimSpace(TenantID(ctx)), strings.TrimSpace(OrgID(ctx)), strings.TrimSpace(UserID(ctx))
		if _, verified := authn.PrincipalFromContext(ctx); !verified && tenant == "" && actor == "" && org == "" {
			if id, ok := s.localDemoID(w, r); ok {
				tenant, org, actor = "local-demo:"+id, "demo", "demo:"+id
			}
		}
		if tenant == "" || actor == "" {
			fail(http.StatusUnauthorized, "请登录后操作本体设计。")
			return
		}
		service := s.deps.OntologyDesign
		if service == nil {
			fail(http.StatusServiceUnavailable, "本体设计服务未启用。")
			return
		}
		canWrite := hasFactoryPermission(r, "factory:write")
		canPublish := canWrite && hasOntologyPublishPermission(r) && service.CanPublish()
		isReadOnlyAction := action == "read" || action == "precheck" || action == "list-releases" ||
			action == "diff-releases" || action == "extract-blueprint" ||
			action == "diagnose-blueprint" || action == "critique-solution" || action == "export-solution-pack" ||
			action == "list-solution-references"
		if !hasFactoryPermission(r, "factory:read") ||
			(!isReadOnlyAction && !canWrite) ||
			((action == "publish" || action == "rollback-release") && !hasOntologyPublishPermission(r)) {
			fail(http.StatusForbidden, "当前账号无权执行该本体操作。")
			return
		}

		var doc *ontologydesign.Document
		var err error
		switch action {
		case "generate-join":
			if t, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); t != "application/json" {
				fail(http.StatusUnsupportedMediaType, "请以 JSON 格式提交关联表定义。")
				return
			}
			var req ontologydesign.JoinTableRequest
			decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
			decoder.DisallowUnknownFields()
			if decoder.Decode(&req) != nil || decoder.Decode(new(any)) != io.EOF || req.Base == "" || req.Revision == nil || *req.Revision < 0 {
				fail(http.StatusBadRequest, "请提供有效的模型基线、修订号及两端对象。")
				return
			}
			mapping, createErr := service.GenerateJoinTable(ctx, tenant, req)
			if createErr == nil {
				writeJSONStatus(w, http.StatusCreated, mapping)
				return
			}
			err = createErr
		case "extract-blueprint":
			if t, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); t != "application/json" {
				fail(http.StatusUnsupportedMediaType, "请以 JSON 格式提交业务流程提取请求。")
				return
			}
			var req ontologydesign.BlueprintExtractRequest
			decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
			decoder.DisallowUnknownFields()
			if decoder.Decode(&req) != nil || decoder.Decode(new(any)) != io.EOF {
				fail(http.StatusBadRequest, "请提供有效的业务流程描述。")
				return
			}
			preview, extractErr := service.ExtractBlueprintFromProse(ctx, tenant, req)
			if extractErr == nil {
				writeJSONStatus(w, http.StatusOK, preview)
				return
			}
			err = extractErr
		case "diagnose-blueprint":
			bpID := strings.TrimSpace(r.PathValue("key"))
			revision := -1
			if rawRev := strings.TrimSpace(r.URL.Query().Get("revision")); rawRev != "" {
				parsed, parseErr := strconv.Atoi(rawRev)
				if parseErr != nil || parsed < 0 {
					fail(http.StatusBadRequest, "请提供有效的蓝图草稿修订号。")
					return
				}
				revision = parsed
			}
			diag, diagErr := service.DiagnoseBlueprint(ctx, tenant, bpID, revision)
			if diagErr == nil {
				writeJSONStatus(w, http.StatusOK, diag)
				return
			}
			err = diagErr
		case "critique-solution":
			bpID := strings.TrimSpace(r.PathValue("key"))
			revision := -1
			if rawRev := strings.TrimSpace(r.URL.Query().Get("revision")); rawRev != "" {
				parsed, parseErr := strconv.Atoi(rawRev)
				if parseErr != nil || parsed < 0 {
					fail(http.StatusBadRequest, "请提供有效的方案草稿修订号。")
					return
				}
				revision = parsed
			}
			critique, critErr := service.CritiqueSolution(ctx, tenant, org, bpID, revision)
			if critErr == nil {
				writeJSONStatus(w, http.StatusOK, critique)
				return
			}
			err = critErr
		case "list-solution-references":
			writeJSONStatus(w, http.StatusOK, map[string]any{
				"references": service.ListReferenceSolutions(ctx, tenant),
			})
			return
		case "export-solution-pack":
			bpID := strings.TrimSpace(r.PathValue("key"))
			base := strings.TrimSpace(r.URL.Query().Get("base"))
			revision := -1
			if rawRev := strings.TrimSpace(r.URL.Query().Get("revision")); rawRev != "" {
				parsed, parseErr := strconv.Atoi(rawRev)
				if parseErr != nil || parsed < 0 {
					fail(http.StatusBadRequest, "导出方案包前请确认有效的修订号。")
					return
				}
				revision = parsed
			}
			packBytes, filename, packErr := service.ExportSolutionPack(ctx, tenant, org, bpID, base, revision)
			if packErr == nil {
				w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
				w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
				_, _ = w.Write(packBytes)
				return
			}
			err = packErr
		case "precheck":
			base := r.URL.Query().Get("base")
			revision := 0
			if rawRev := r.URL.Query().Get("revision"); rawRev != "" || base != "" {
				parsed, parseErr := strconv.Atoi(rawRev)
				if base == "" || parseErr != nil || parsed < 0 {
					fail(http.StatusBadRequest, "预检前请确认草稿基线和修订号。")
					return
				}
				revision = parsed
			}
			report, preErr := service.Precheck(ctx, tenant, org, base, revision)
			if preErr == nil {
				report.Ready = report.Dirty && report.BlockingCount == 0 && canPublish
				writeJSONStatus(w, http.StatusOK, precheckResponse{PrecheckReport: report, CanPublish: canPublish})
				return
			}
			err = preErr
		case "publish":
			if t, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); t != "application/json" {
				fail(http.StatusUnsupportedMediaType, "请以 JSON 格式提交发布请求。")
				return
			}
			var body struct {
				Base     string `json:"base"`
				Revision *int   `json:"revision"`
				Version  string `json:"version"`
				Summary  string `json:"summary"`
			}
			decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
			decoder.DisallowUnknownFields()
			if decoder.Decode(&body) != nil || decoder.Decode(new(any)) != io.EOF || body.Base == "" || body.Revision == nil || *body.Revision < 0 {
				fail(http.StatusBadRequest, "请提供有效的草稿基线和修订号。")
				return
			}
			outcome, pubErr := service.Publish(ctx, tenant, org, actor, ontologydesign.PublishRequest{
				Base:     body.Base,
				Revision: *body.Revision,
				Version:  body.Version,
				Summary:  body.Summary,
			})
			if pubErr == nil {
				writeJSONStatus(w, http.StatusOK, publishResponse{
					Document:         outcome.Document,
					CanWrite:         canWrite,
					CanPublish:       canPublish,
					PreviousBase:     outcome.PreviousBase,
					PreviousVersion:  outcome.PreviousVersion,
					MigratedViews:    outcome.MigratedViews,
					ProvisionedViews: outcome.ProvisionedViews,
					ViewReceipts:     outcome.ViewReceipts,
				})
				return
			}
			err = pubErr
		case "export":
			base := r.URL.Query().Get("base")
			revision, parseErr := strconv.Atoi(r.URL.Query().Get("revision"))
			if base == "" || parseErr != nil || revision < 0 {
				fail(http.StatusBadRequest, "导出前请确认草稿基线和修订号。")
				return
			}
			var data []byte
			data, err = service.Export(ctx, tenant, base, revision)
			if err == nil {
				w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
				w.Header().Set("Content-Disposition", `attachment; filename="ontology.yaml"`)
				_, _ = w.Write(data)
				return
			}
		case "list-releases":
			list, listErr := service.ListReleases(ctx, tenant)
			if listErr == nil {
				writeJSONStatus(w, http.StatusOK, struct {
					*ontologydesign.ReleaseListResponse
					CanWrite   bool `json:"can_write"`
					CanPublish bool `json:"can_publish"`
				}{list, canWrite, canPublish})
				return
			}
			err = listErr
		case "diff-releases":
			diff, diffErr := service.DiffReleases(ctx, tenant, r.URL.Query().Get("from"), r.URL.Query().Get("to"))
			if diffErr == nil {
				writeJSONStatus(w, http.StatusOK, diff)
				return
			}
			err = diffErr
		case "rollback-release":
			if t, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); t != "application/json" {
				fail(http.StatusUnsupportedMediaType, "请以 JSON 格式提交回滚请求。")
				return
			}
			var req ontologydesign.RollbackRequest
			decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
			decoder.DisallowUnknownFields()
			if decoder.Decode(&req) != nil || decoder.Decode(new(any)) != io.EOF {
				fail(http.StatusBadRequest, "请提供有效的目标快照摘要与当前基线。")
				return
			}
			if req.DryRun {
				preview, prevErr := service.PreviewRollback(ctx, tenant, org, req.CurrentBase, req.TargetDigest)
				if prevErr == nil {
					if preview.Precheck != nil {
						preview.Precheck.Ready = preview.Precheck.Dirty && preview.Precheck.BlockingCount == 0 && canPublish
					}
					writeJSONStatus(w, http.StatusOK, struct {
						*ontologydesign.RollbackPreview
						CanPublish bool `json:"can_publish"`
					}{preview, canPublish})
					return
				}
				err = prevErr
				break
			}
			rbOut, rbErr := service.Rollback(ctx, tenant, org, actor, req)
			if rbErr == nil {
				writeJSONStatus(w, http.StatusOK, struct {
					*ontologydesign.Document
					CanWrite          bool                          `json:"can_write"`
					CanPublish        bool                          `json:"can_publish"`
					PreviousBase      string                        `json:"previous_base"`
					PreviousVersion   string                        `json:"previous_version"`
					MigratedViews     int                           `json:"migrated_views"`
					Release           ontologydesign.ReleaseSummary `json:"release"`
					PreservedLogTypes []string                      `json:"preserved_log_types,omitempty"`
				}{
					Document:          rbOut.Document,
					CanWrite:          canWrite,
					CanPublish:        canPublish,
					PreviousBase:      rbOut.PreviousBase,
					PreviousVersion:   rbOut.PreviousVersion,
					MigratedViews:     rbOut.MigratedViews,
					Release:           rbOut.Release,
					PreservedLogTypes: rbOut.PreservedLogTypes,
				})
				return
			}
			err = rbErr
		case "read":
			if relDigest := strings.TrimSpace(r.URL.Query().Get("release")); relDigest != "" {
				relDoc, relErr := service.ReadRelease(ctx, tenant, org, relDigest)
				if relErr == nil {
					writeJSONStatus(w, http.StatusOK, designResponse{relDoc, false, false})
					return
				}
				err = relErr
				break
			}
			doc, err = service.ReadForScope(ctx, tenant, org)
		default:
			if mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mediaType != "application/json" {
				fail(http.StatusUnsupportedMediaType, "请以 JSON 格式提交本体定义。")
				return
			}
			var body struct {
				ontologydesign.Change
				Revision         *int         `json:"revision"`
				AdjudicationMode relationText `json:"adjudication_mode"`
				Direction        relationText `json:"direction"`
				ForwardLabel     relationText `json:"forward_label"`
				ReverseLabel     relationText `json:"reverse_label"`
			}
			decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
			decoder.DisallowUnknownFields()
			if decoder.Decode(&body) != nil || decoder.Decode(new(any)) != io.EOF || body.Base == "" || body.Revision == nil || *body.Revision < 0 {
				fail(http.StatusBadRequest, "请提供有效的草稿基线和变更内容。")
				return
			}
			change := body.Change
			change.Revision = *body.Revision
			change.AdjudicationMode = body.AdjudicationMode.value
			change.Direction = body.Direction.value
			change.ForwardLabel = body.ForwardLabel.value
			change.ReverseLabel = body.ReverseLabel.value
			key, owner := r.PathValue("key"), r.PathValue("owner")
			if (change.Kind != "" && change.Kind != kind) || (change.Action != "" && change.Action != action) ||
				(change.Owner != "" && change.Owner != owner) || (key != "" && change.Key != "" && key != change.Key) {
				fail(http.StatusBadRequest, "请求的对象与编辑目标不符。")
				return
			}
			change.Kind, change.Action, change.Owner = kind, action, owner
			if key != "" {
				change.Key = key
			}
			doc, err = service.ChangeForScope(ctx, tenant, org, actor, change)
		}
		switch {
		case err == nil:
			code := http.StatusOK
			if action == "create" {
				code = http.StatusCreated
			}
			writeJSONStatus(w, code, designResponse{doc, canWrite, canPublish})
		case errors.Is(err, ontologydesign.ErrConflict):
			fail(http.StatusConflict, "其他人已保存修改或切换了本体版本。请刷新并核对后重试。")
		case errors.Is(err, ontologydesign.ErrInvalid):
			fail(http.StatusUnprocessableEntity, err.Error())
		case errors.Is(err, ontologydesign.ErrNotFound):
			fail(http.StatusNotFound, "该定义已不存在，请刷新本体。")
		default:
			fail(http.StatusInternalServerError, "本体操作失败，请刷新后确认服务器上的最新版本。")
		}
	}
}
