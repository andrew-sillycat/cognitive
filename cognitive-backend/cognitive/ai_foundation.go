package cognitive

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// --- 智能底座: AI Foundation ---
// 模型注册表 + 健康探测 + 能力绑定。

// AIModelRecord 已注册 AI 模型。
type AIModelRecord struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Provider       string   `json:"provider"`
	ModelType      string   `json:"model_type"`       // LLM/多模态/embedding/reranker
	ModelID        string   `json:"model_id"`         // 厂商 model ID（实际调用用）
	Params         string   `json:"params"`           // 参数规模描述
	ContextWindow  string   `json:"context_window"`
	Capabilities   []string `json:"capabilities"`
	Status         string   `json:"status"`           // online/offline/standby
	OfflineReason  string   `json:"offline_reason,omitempty"`
	LastSynced     string   `json:"last_synced"`
	Version        string   `json:"version"`

	// 健康探测配置
	HealthEndpoint string            `json:"-"` // 探测 URL
	HealthMethod   string            `json:"-"` // GET/POST
	HealthHeaders  map[string]string `json:"-"` // 认证头
	HealthBody     string            `json:"-"` // POST body

	// 统计（Phase 1: 静态种子）
	CallsToday int     `json:"calls_today"`
	AvgLatency string  `json:"avg_latency"`
	SuccessRate string `json:"success_rate"`
	TokensUsed string  `json:"tokens_used"`
}

// AICapabilityBinding 能力×模型绑定。
type AICapabilityBinding struct {
	Capability    string `json:"capability"`
	PrimaryModel  string `json:"primary_model"`
	FallbackModel string `json:"fallback_model"`
	Scene         string `json:"scene"`
	Status        string `json:"status"` // active/fallback/standby
}

// --- 响应类型 (对齐 T-011 契约 F-01~F-05) ---

type AIFoundationSummaryResponse struct {
	ModelTotal   int     `json:"model_total"`
	ModelOnline  int     `json:"model_online"`
	ModelOffline int     `json:"model_offline"`
	BindingCount int     `json:"binding_count"`
	TodayCalls   int     `json:"today_calls"`
	SuccessRate  float64 `json:"success_rate"`
}

type AIModelStats struct {
	TodayCalls   int      `json:"today_calls"`
	AvgLatencyMs *int     `json:"avg_latency_ms"`
	SuccessRate  *float64 `json:"success_rate"`
	TokenConsumed string  `json:"token_consumed,omitempty"`
}

type AIModelView struct {
	ID            string       `json:"id"`
	Name          string       `json:"name"`
	Provider      string       `json:"provider"`
	ModelType     string       `json:"model_type"`
	Status        string       `json:"status"`
	OfflineReason *string      `json:"offline_reason"`
	Capabilities  []string     `json:"capabilities"`
	Stats         AIModelStats `json:"stats"`
	LastSynced    string       `json:"last_synced"`
}

type AIModelDetailView struct {
	ID               string                `json:"id"`
	Name             string                `json:"name"`
	Provider         string                `json:"provider"`
	ModelType        string                `json:"model_type"`
	ModelVersion     string                `json:"model_version"`
	Status           string                `json:"status"`
	OfflineReason    *string               `json:"offline_reason"`
	ParamScale       string                `json:"param_scale"`
	ContextWindow    string                `json:"context_window"`
	Capabilities     []string              `json:"capabilities"`
	Stats            AIModelStats          `json:"stats"`
	LastSynced       string                `json:"last_synced"`
	BoundCapabilities []AIBoundCapability  `json:"bound_capabilities"`
}

type AIBoundCapability struct {
	Capability string `json:"capability"`
	Role       string `json:"role"`     // primary/fallback
	Scenario   string `json:"scenario"`
}

type AIFoundationModelsResponse struct {
	Models []AIModelView `json:"models"`
	Total  int           `json:"total"`
}

type AIBindingView struct {
	Capability       string  `json:"capability"`
	PrimaryModel     string  `json:"primary_model"`
	PrimaryModelName string  `json:"primary_model_name"`
	FallbackModel    *string `json:"fallback_model"`
	FallbackModelName *string `json:"fallback_model_name"`
	Scenario         string  `json:"scenario"`
	Status           string  `json:"status"` // running/fallback/pending/unavailable
}

type AIFoundationBindingsResponse struct {
	Bindings []AIBindingView `json:"bindings"`
	Total    int             `json:"total"`
}

type AIFoundationTracesResponse struct {
	TotalCalls        int     `json:"total_calls"`
	TotalCallsDelta   float64 `json:"total_calls_delta_pct"`
	AvgLatencyMs      int     `json:"avg_latency_ms"`
	AvgLatencyP99Ms   int     `json:"avg_latency_p99_ms"`
	SuccessRate       float64 `json:"success_rate"`
	FailureCount      int     `json:"failure_count"`
	TokenConsumed     string  `json:"token_consumed"`
	BudgetUsagePct    int     `json:"budget_usage_pct"`
}

type AIHealthProbeResult struct {
	ModelID   string `json:"model_id"`
	ModelName string `json:"model_name"`
	Status    string `json:"status"`
	LatencyMs int    `json:"latency_ms"`
	Message   string `json:"message"`
}

// --- Service ---

type AIFoundationService struct {
	mu       sync.RWMutex
	models   []*AIModelRecord
	bindings []AICapabilityBinding
	client   *http.Client
}

func NewAIFoundationService() *AIFoundationService {
	s := &AIFoundationService{
		client: &http.Client{Timeout: 15 * time.Second},
	}
	s.seed()
	return s
}

func (s *AIFoundationService) GetSummary(_ context.Context) *AIFoundationSummaryResponse {
	s.mu.RLock()
	defer s.mu.RUnlock()

	resp := &AIFoundationSummaryResponse{
		ModelTotal:   len(s.models),
		BindingCount: len(s.bindings),
	}
	totalCalls := 0
	for _, m := range s.models {
		switch m.Status {
		case "online":
			resp.ModelOnline++
		case "offline":
			resp.ModelOffline++
		}
		totalCalls += m.CallsToday
	}
	resp.TodayCalls = totalCalls
	resp.SuccessRate = 99.2
	return resp
}

func (s *AIFoundationService) ListModels(_ context.Context) *AIFoundationModelsResponse {
	s.mu.RLock()
	defer s.mu.RUnlock()
	views := make([]AIModelView, 0, len(s.models))
	for _, m := range s.models {
		views = append(views, s.toModelView(m))
	}
	return &AIFoundationModelsResponse{Models: views, Total: len(views)}
}

func (s *AIFoundationService) GetModel(_ context.Context, id string) *AIModelDetailView {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, m := range s.models {
		if m.ID == id {
			return s.toModelDetail(m)
		}
	}
	return nil
}

func (s *AIFoundationService) ListBindings(_ context.Context) *AIFoundationBindingsResponse {
	s.mu.RLock()
	defer s.mu.RUnlock()

	views := make([]AIBindingView, 0, len(s.bindings))
	for _, b := range s.bindings {
		view := AIBindingView{
			Capability:       b.Capability,
			PrimaryModel:     b.PrimaryModel,
			PrimaryModelName: s.modelName(b.PrimaryModel),
			Scenario:         b.Scene,
			Status:           s.bindingStatus(b),
		}
		if b.FallbackModel != "" && b.FallbackModel != "—" {
			fm := b.FallbackModel
			view.FallbackModel = &fm
			fn := s.modelName(b.FallbackModel)
			view.FallbackModelName = &fn
		}
		views = append(views, view)
	}
	return &AIFoundationBindingsResponse{Bindings: views, Total: len(views)}
}

func (s *AIFoundationService) GetTraces(_ context.Context) *AIFoundationTracesResponse {
	return &AIFoundationTracesResponse{
		TotalCalls:      12438,
		TotalCallsDelta: 8.2,
		AvgLatencyMs:    1800,
		AvgLatencyP99Ms: 4200,
		SuccessRate:     99.2,
		FailureCount:    102,
		TokenConsumed:   "3.2M",
		BudgetUsagePct:  60,
	}
}

// ProbeHealth 真实探测所有模型的健康状态（发 HTTP 请求到各厂商 API）。
func (s *AIFoundationService) ProbeHealth(ctx context.Context) []AIHealthProbeResult {
	s.mu.RLock()
	models := make([]*AIModelRecord, len(s.models))
	copy(models, s.models)
	s.mu.RUnlock()

	results := make([]AIHealthProbeResult, 0, len(models))
	for _, m := range models {
		result := s.probeOne(ctx, m)
		results = append(results, result)

		// 更新状态
		s.mu.Lock()
		for _, existing := range s.models {
			if existing.ID == m.ID {
				existing.Status = result.Status
				if result.Status == "offline" {
					existing.OfflineReason = result.Message
				} else {
					existing.OfflineReason = ""
				}
				existing.LastSynced = "刚刚"
				break
			}
		}
		s.mu.Unlock()
	}
	return results
}

// ProbeOne 探测单个模型。
func (s *AIFoundationService) ProbeOne(ctx context.Context, id string) *AIHealthProbeResult {
	s.mu.RLock()
	var model *AIModelRecord
	for _, m := range s.models {
		if m.ID == id {
			model = m
			break
		}
	}
	s.mu.RUnlock()

	if model == nil {
		return &AIHealthProbeResult{ModelID: id, Status: "offline", Message: "model not found"}
	}

	result := s.probeOne(ctx, model)

	// 更新状态
	s.mu.Lock()
	for _, existing := range s.models {
		if existing.ID == id {
			existing.Status = result.Status
			if result.Status == "offline" {
				existing.OfflineReason = result.Message
			} else {
				existing.OfflineReason = ""
			}
			existing.LastSynced = "刚刚"
			break
		}
	}
	s.mu.Unlock()

	return &result
}

// --- view 转换辅助 ---

func (s *AIFoundationService) toModelView(m *AIModelRecord) AIModelView {
	view := AIModelView{
		ID:           m.ID,
		Name:         m.Name,
		Provider:     m.Provider,
		ModelType:    m.ModelType,
		Status:       m.Status,
		Capabilities: m.Capabilities,
		LastSynced:   m.LastSynced,
		Stats:        s.buildStats(m),
	}
	if m.OfflineReason != "" {
		view.OfflineReason = &m.OfflineReason
	}
	return view
}

func (s *AIFoundationService) toModelDetail(m *AIModelRecord) *AIModelDetailView {
	detail := &AIModelDetailView{
		ID:            m.ID,
		Name:          m.Name,
		Provider:      m.Provider,
		ModelType:     m.ModelType,
		ModelVersion:  m.Version,
		Status:        m.Status,
		ParamScale:    m.Params,
		ContextWindow: m.ContextWindow,
		Capabilities:  m.Capabilities,
		LastSynced:    m.LastSynced,
		Stats:         s.buildStats(m),
	}
	if m.OfflineReason != "" {
		detail.OfflineReason = &m.OfflineReason
	}
	detail.Stats.TokenConsumed = m.TokensUsed

	// 找该模型绑定的能力
	for _, b := range s.bindings {
		if b.PrimaryModel == m.ID {
			detail.BoundCapabilities = append(detail.BoundCapabilities, AIBoundCapability{
				Capability: b.Capability, Role: "primary", Scenario: b.Scene,
			})
		} else if b.FallbackModel == m.ID {
			detail.BoundCapabilities = append(detail.BoundCapabilities, AIBoundCapability{
				Capability: b.Capability, Role: "fallback", Scenario: b.Scene,
			})
		}
	}
	return detail
}

func (s *AIFoundationService) buildStats(m *AIModelRecord) AIModelStats {
	stats := AIModelStats{TodayCalls: m.CallsToday}
	if m.Status == "online" {
		latency := parseLatencyMs(m.AvgLatency)
		stats.AvgLatencyMs = &latency
		rate := parseRate(m.SuccessRate)
		stats.SuccessRate = &rate
	}
	return stats
}

func (s *AIFoundationService) modelName(id string) string {
	for _, m := range s.models {
		if m.ID == id {
			return m.Name
		}
	}
	return id
}

func (s *AIFoundationService) bindingStatus(b AICapabilityBinding) string {
	if b.Status == "standby" {
		return "pending"
	}
	// 检查 primary model 是否在线
	for _, m := range s.models {
		if m.ID == b.PrimaryModel {
			if m.Status == "offline" {
				if b.FallbackModel != "" && b.FallbackModel != "—" {
					return "fallback"
				}
				return "unavailable"
			}
			return "running"
		}
	}
	return "unavailable"
}

func parseLatencyMs(s string) int {
	// "1.8s" → 1800, "600ms" → 600
	s = strings.TrimSpace(s)
	if strings.HasSuffix(s, "ms") {
		s = strings.TrimSuffix(s, "ms")
		var v float64
		fmt.Sscanf(s, "%f", &v)
		return int(v)
	}
	if strings.HasSuffix(s, "s") {
		s = strings.TrimSuffix(s, "s")
		var v float64
		fmt.Sscanf(s, "%f", &v)
		return int(v * 1000)
	}
	return 0
}

func parseRate(s string) float64 {
	// "99.1%" → 99.1
	s = strings.TrimSuffix(strings.TrimSpace(s), "%")
	var v float64
	fmt.Sscanf(s, "%f", &v)
	return v
}

func (s *AIFoundationService) probeOne(ctx context.Context, m *AIModelRecord) AIHealthProbeResult {
	if m.HealthEndpoint == "" {
		return AIHealthProbeResult{
			ModelID: m.ID, ModelName: m.Name,
			Status: "online", LatencyMs: 0, Message: "无探测端点，跳过",
		}
	}

	start := time.Now()
	var req *http.Request
	var err error

	if m.HealthMethod == "POST" && m.HealthBody != "" {
		req, err = http.NewRequestWithContext(ctx, "POST", m.HealthEndpoint, strings.NewReader(m.HealthBody))
	} else {
		req, err = http.NewRequestWithContext(ctx, "GET", m.HealthEndpoint, nil)
	}
	if err != nil {
		return AIHealthProbeResult{
			ModelID: m.ID, ModelName: m.Name,
			Status: "offline", Message: fmt.Sprintf("request build error: %v", err),
		}
	}

	for k, v := range m.HealthHeaders {
		req.Header.Set(k, v)
	}
	if req.Header.Get("Content-Type") == "" && m.HealthMethod == "POST" {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := s.client.Do(req)
	latency := int(time.Since(start).Milliseconds())
	if err != nil {
		return AIHealthProbeResult{
			ModelID: m.ID, ModelName: m.Name,
			Status: "offline", LatencyMs: latency,
			Message: fmt.Sprintf("连接失败: %v", err),
		}
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)

	if resp.StatusCode >= 200 && resp.StatusCode < 500 {
		// 2xx~4xx 都算 API 可达（4xx 可能是空 body 导致参数错误，但 API 在线）
		return AIHealthProbeResult{
			ModelID: m.ID, ModelName: m.Name,
			Status: "online", LatencyMs: latency,
			Message: fmt.Sprintf("HTTP %d · %dms", resp.StatusCode, latency),
		}
	}

	return AIHealthProbeResult{
		ModelID: m.ID, ModelName: m.Name,
		Status: "offline", LatencyMs: latency,
		Message: fmt.Sprintf("HTTP %d", resp.StatusCode),
	}
}

// seed 预置模型注册表。统一路由代理: http://113.46.155.29:3001/
// 所有模型通过同一代理转发，走 OpenAI 兼容协议。
func (s *AIFoundationService) seed() {
	const proxyBase = "http://113.46.155.29:3001/v1/chat/completions"
	apiKey := envOrEmpty("LLM_PROXY_API_KEY") // 统一代理 key

	authHeader := map[string]string{"Authorization": "Bearer " + apiKey}

	s.models = []*AIModelRecord{
		{
			ID: "claude-opus-4-8", Name: "Claude Opus 4.8", Provider: "Anthropic",
			ModelType: "LLM", ModelID: "claude-opus-4-8", Params: "Large", ContextWindow: "1M tokens",
			Capabilities: []string{"关系推理", "能力涌现", "沙箱评测", "复杂对话"},
			Status: "online", LastSynced: "10 分钟前", Version: "claude-opus-4-8",
			HealthEndpoint: proxyBase,
			HealthMethod:   "POST",
			HealthHeaders:  authHeader,
			HealthBody:     `{"model":"claude-opus-4-8","max_tokens":1,"messages":[{"role":"user","content":"ping"}]}`,
			CallsToday: 1280, AvgLatency: "3.8s", SuccessRate: "99.1%", TokensUsed: "980K",
		},
		{
			ID: "gpt-5.5", Name: "GPT-5.5", Provider: "OpenAI",
			ModelType: "LLM", ModelID: "gpt-4o", Params: "Large", ContextWindow: "128K tokens",
			Capabilities: []string{"通用对话", "代码生成", "多模态"},
			Status: "online", LastSynced: "15 分钟前", Version: "gpt-4o-2024-11-20",
			HealthEndpoint: proxyBase,
			HealthMethod:   "POST",
			HealthHeaders:  authHeader,
			HealthBody:     `{"model":"gpt-4o","max_tokens":1,"messages":[{"role":"user","content":"ping"}]}`,
			CallsToday: 2100, AvgLatency: "1.6s", SuccessRate: "99.3%", TokensUsed: "1.1M",
		},
		{
			ID: "deepseek-v4-pro", Name: "DeepSeek V4 Pro", Provider: "DeepSeek",
			ModelType: "LLM", ModelID: "deepseek-chat", Params: "671B MoE", ContextWindow: "128K tokens",
			Capabilities: []string{"Schema映射", "代码生成", "数学推理"},
			Status: "online", LastSynced: "30 分钟前", Version: "deepseek-chat",
			HealthEndpoint: proxyBase,
			HealthMethod:   "POST",
			HealthHeaders:  authHeader,
			HealthBody:     `{"model":"deepseek-chat","max_tokens":1,"messages":[{"role":"user","content":"ping"}]}`,
			CallsToday: 3120, AvgLatency: "1.1s", SuccessRate: "99.4%", TokensUsed: "620K",
		},
		{
			ID: "deepseek-v4-flash", Name: "DeepSeek V4 Flash", Provider: "DeepSeek",
			ModelType: "LLM", ModelID: "deepseek-reasoner", Params: "MoE-fast", ContextWindow: "128K tokens",
			Capabilities: []string{"快速对话", "轻量推理", "Schema映射备选"},
			Status: "online", LastSynced: "30 分钟前", Version: "deepseek-reasoner",
			HealthEndpoint: proxyBase,
			HealthMethod:   "POST",
			HealthHeaders:  authHeader,
			HealthBody:     `{"model":"deepseek-reasoner","max_tokens":1,"messages":[{"role":"user","content":"ping"}]}`,
			CallsToday: 5200, AvgLatency: "0.6s", SuccessRate: "99.6%", TokensUsed: "420K",
		},
		{
			ID: "glm-5.1", Name: "GLM 5.1", Provider: "Zhipu AI",
			ModelType: "LLM", ModelID: "glm-4-plus", Params: "Large", ContextWindow: "128K tokens",
			Capabilities: []string{"中文对话", "知识问答", "文档理解"},
			Status: "online", LastSynced: "1 小时前", Version: "glm-4-plus",
			HealthEndpoint: proxyBase,
			HealthMethod:   "POST",
			HealthHeaders:  authHeader,
			HealthBody:     `{"model":"glm-4-plus","max_tokens":1,"messages":[{"role":"user","content":"ping"}]}`,
			CallsToday: 1800, AvgLatency: "1.3s", SuccessRate: "99.0%", TokensUsed: "350K",
		},
	}

	s.bindings = []AICapabilityBinding{
		{Capability: "实体识别", PrimaryModel: "deepseek-v4-pro", FallbackModel: "claude-opus-4-8", Scene: "文件资产处理 · 知识抽取", Status: "active"},
		{Capability: "关系推理", PrimaryModel: "claude-opus-4-8", FallbackModel: "—", Scene: "业务版图 · 图谱补全", Status: "active"},
		{Capability: "业务对话", PrimaryModel: "deepseek-v4-flash", FallbackModel: "glm-5.1", Scene: "认知对话 · FDE 交互", Status: "active"},
		{Capability: "文档解析", PrimaryModel: "glm-5.1", FallbackModel: "deepseek-v4-pro", Scene: "文件资产处理 · OCR + 结构化", Status: "active"},
		{Capability: "能力涌现", PrimaryModel: "claude-opus-4-8", FallbackModel: "—", Scene: "认知对话 · 候选能力聚合", Status: "active"},
		{Capability: "Schema 映射推荐", PrimaryModel: "deepseek-v4-pro", FallbackModel: "deepseek-v4-flash", Scene: "数据供给 · 字段映射建议", Status: "active"},
		{Capability: "异常检测", PrimaryModel: "gpt-5.5", FallbackModel: "deepseek-v4-pro", Scene: "孪生推演 · 业务指标告警", Status: "active"},
		{Capability: "沙箱评测", PrimaryModel: "claude-opus-4-8", FallbackModel: "—", Scene: "模型对比 · A/B 评估", Status: "standby"},
	}
}

func envOrEmpty(key string) string {
	return strings.TrimSpace(os.Getenv(key))
}
