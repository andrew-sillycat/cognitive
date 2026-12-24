package transport

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"

	"dintal.io/harvest/aip/copilot"
	"dintal.io/harvest/foundry/ontologydesign"
	"dintal.io/harvest/foundry/sceneview"
	"dintal.io/harvest/platform/authn"
)

func (s *server) handleCopilot(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	fail := func(status int, code, message string) {
		writeJSONStatus(w, status, map[string]string{"code": code, "message": message})
	}
	ctx := r.Context()
	tenant, org, user := strings.TrimSpace(TenantID(ctx)), strings.TrimSpace(OrgID(ctx)), strings.TrimSpace(UserID(ctx))
	realm := "bridge"
	if _, ok := authn.PrincipalFromContext(ctx); ok {
		realm = "oidc"
	} else if tenant == "" && org == "" && user == "" {
		if id, ok := s.localDemoID(w, r); ok {
			realm, tenant, org, user = "demo", "local-demo:"+id, "demo", "demo:"+id
		}
	}
	if tenant == "" || org == "" || user == "" {
		fail(401, "identity_required", "请登录后使用个人助手。")
		return
	}
	if !hasFactoryPermission(r, "factory:read") {
		fail(403, "forbidden", "当前账号没有本体读取权限。")
		return
	}
	service := s.deps.Copilot
	if service == nil {
		fail(503, "unavailable", "全局助手服务未启用。")
		return
	}
	if s.deps.LocalBrowserDemo && (!s.deps.LocalCopilot || realm != "demo") {
		service = service.Offline()
	} else if realm == "demo" && !localCopilotRequest(r) {
		fail(403, "local_only", "请从本机的 Cognitive 页面使用助手。")
		return
	}
	identity, _ := json.Marshal([]string{realm, tenant, org, user})
	sum := sha256.Sum256(identity)
	owner := hex.EncodeToString(sum[:])
	id := r.PathValue("id")
	var convo *copilot.Conversation
	var err error
	switch {
	case r.Method == http.MethodGet && id == "":
		var items []copilot.Summary
		items, err = service.List(ctx, owner)
		if err == nil {
			writeJSON(w, map[string]any{
				"model_available":       service.ModelAvailable(),
				"model_name":            service.ModelName(),
				"models":                service.Models(),
				"scene_model_available": service.SceneModelAvailable(),
				"conversations":         items,
			})
			return
		}
	case r.Method == http.MethodGet:
		convo, err = service.Get(ctx, owner, id)
	case r.Method == http.MethodPost && id == "":
		if media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); media != "application/json" {
			fail(415, "json_required", "请以 JSON 格式提交问题。")
			return
		}
		var req copilot.Request
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, service.RequestLimit()))
		decoder.DisallowUnknownFields()
		decodeErr := decoder.Decode(&req)
		if decodeErr == nil {
			decodeErr = decoder.Decode(new(any))
			if decodeErr == io.EOF {
				decodeErr = nil
			} else if decodeErr == nil {
				decodeErr = copilot.ErrInvalid
			}
		}
		var tooLarge *http.MaxBytesError
		if errors.As(decodeErr, &tooLarge) {
			fail(413, "request_too_large", "提交的内容过大，请拆分后再发送。")
			return
		}
		if decodeErr != nil {
			fail(400, "invalid_request", "请检查消息和对象引用。")
			return
		}
		if ref := req.Context; ref != nil && (ref.Kind == "draft_entity" || ref.Kind == "draft_relation") {
			if s.deps.OntologyDesign == nil {
				fail(503, "unavailable", "本体设计服务未启用。")
				return
			}
			doc, readErr := s.deps.OntologyDesign.Read(ctx, tenant)
			if readErr != nil {
				fail(503, "unavailable", "暂时无法读取本体设计，请刷新后重试。")
				return
			}
			req.LocalSummary, err = describeDesign(doc, *ref)
			if err != nil {
				break
			}
		}
		if ref := req.Context; ref != nil && ref.Kind == "scene_view" {
			if s.deps.SceneViews == nil {
				fail(503, "view_unavailable", "场景视图未启用。")
				return
			}
			scope := sceneview.Scope{Tenant: tenant, Org: org, User: user, Evaluator: sceneEvaluator{server: s}}
			if realm == "demo" {
				scope.DemoTenant = s.deps.OSDKDemoTenant
			}
			pub, resolveErr := s.deps.SceneViews.Published(ctx, scope, ref.Base, ref.ID, ref.Revision)
			var view sceneview.View
			var detail sceneview.Detail
			if resolveErr == nil {
				view, detail, resolveErr = pub.Detail(ctx, ref.RecordID, ref.Perspective)
			}
			switch {
			case errors.Is(resolveErr, sceneview.ErrConflict):
				fail(409, "view_changed", "视图已更新，请刷新场景后重新核对。")
				return
			case errors.Is(resolveErr, sceneview.ErrInvalid):
				fail(400, "invalid_view", "请指定已发布视图、版本和记录。")
				return
			case errors.Is(resolveErr, sceneview.ErrNotFound):
				fail(404, "view_missing", "视图或记录不存在，或当前没有访问权限。")
				return
			case resolveErr != nil:
				fail(500, "view_unavailable", "暂时无法读取场景视图。")
				return
			}
			if req.UseSceneModel && detail.SourceKind != "sample" && detail.SourceKind != "synthetic_seed" {
				fail(422, "scene_model_disabled", "真实租户实例默认关闭外部模型解读，请使用本地核对。")
				return
			}
			if !req.UseSceneModel && ref.Perspective == "" {
				view = copilot.FocusScene(view, req.Message)
			}
			req.Scene = copilot.InspectDetail(view, detail)
		}
		if req.Graph != nil {
			if req.Context != nil || req.UseSceneModel || realm != "demo" && strings.HasPrefix(tenant, "local-demo:") {
				fail(400, "invalid_graph", "关系探索不能与其他页面引用同时使用。")
				return
			}
			scope := sceneview.Scope{Tenant: tenant, Org: org, User: user}
			if realm == "demo" {
				scope.DemoTenant = s.deps.OSDKDemoTenant
			}
			req.GraphScope = objectScope(scope)
		}
		convo, err = service.Send(ctx, owner, req)
		if err != nil && req.Graph != nil && errors.Is(err, copilot.ErrGraphQuery) {
			writeGraphResult(w, r, nil, err)
			return
		}
	default:
		allow := "GET"
		if id == "" {
			allow = "GET, POST"
		}
		w.Header().Set("Allow", allow)
		fail(405, "method_not_allowed", "不支持此操作。")
		return
	}
	switch {
	case err == nil:
		writeJSON(w, convo)
	case errors.Is(err, copilot.ErrPageChanged):
		fail(409, "graph_changed", "关系探索的底稿、模型版本或可用技能已变化，请刷新页面后重新选择。")
	case errors.Is(err, copilot.ErrInvalid):
		fail(400, "invalid_request", "请检查问题长度和所选定义。本地查询和未配置上下文窗口的模型最多支持 2000 个字符。")
	case errors.Is(err, copilot.ErrNotFound):
		fail(404, "not_found", "会话不存在或不可访问。")
	case errors.Is(err, copilot.ErrUnknownRef):
		fail(404, "unknown_definition", "当前版本中找不到所选定义，请刷新后重新选择。")
	case errors.Is(err, copilot.ErrAmbiguousRef):
		fail(409, "ambiguous_definition", "同一标识对应多条关系，无法唯一定位。请在本体管理中核对起点和终点。")
	case errors.Is(err, copilot.ErrConflict):
		fail(409, "conflict", "该会话有新回复，请重新打开后再提问。")
	case errors.Is(err, copilot.ErrUnknownModel):
		fail(400, "unknown_model", "所选模型未配置，请刷新会话后重新选择。")
	case errors.Is(err, copilot.ErrTooLong):
		fail(413, "context_limit", "问题、引用内容和预留回复合计超出模型上下文窗口，请缩短问题或新建对话。")
	case errors.Is(err, copilot.ErrModel):
		fail(502, "model_unavailable", "模型暂时无法回答，本轮未保存，请稍后重试。")
	default:
		fail(500, "storage_error", "暂时无法读写个人会话。")
	}
}

// Describe the selected definition directly from the caller's design view.
// Draft text and all draft turns are excluded from model prompts.
func describeDesign(doc *ontologydesign.Document, ref copilot.Reference) (string, error) {
	title := fmt.Sprintf("本体设计草稿 · %s · 修订 %d（仅在服务端读取）\n", doc.Domain, doc.Revision)
	if ref.Kind == "draft_entity" {
		for _, e := range doc.Entities {
			if e.Key != ref.ID {
				continue
			}
			fields := make([]string, 0, len(e.Properties))
			for _, p := range e.Properties {
				kind := p.Type
				if p.Required {
					kind += " · 必填"
				}
				fields = append(fields, fmt.Sprintf("%s（%s）", p.Key, kind))
			}
			identity := strings.Join(e.PrimaryKeys, "、")
			if e.PrimaryDisplay != "" {
				identity += "\n标题属性　" + e.PrimaryDisplay
			}
			return fmt.Sprintf("%s实体 %s（%s）\n%s\n标识字段　%s\n属性 %d 个　%s", title, e.Label, e.Key, e.Description, identity, len(fields), strings.Join(fields, "、")), nil
		}
	}
	if ref.Kind == "draft_relation" {
		var summary string
		for _, r := range doc.Relations {
			if r.Key == ref.ID {
				if summary != "" {
					return "", copilot.ErrAmbiguousRef
				}
				summary = fmt.Sprintf("%s关系 %s（%s）\n%s → %s　%s\n%s", title, r.Label, r.Key, r.Source, r.Target, r.Cardinality, r.Description)
			}
		}
		if summary != "" {
			return summary, nil
		}
	}
	return "", copilot.ErrUnknownRef
}
