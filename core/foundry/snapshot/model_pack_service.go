package snapshot

import (
	"archive/zip"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/modelpack"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// ModelPackService 模型包装载工作台服务（T-025）。
//
// 职责：本地实例换包工作台 8 端点的业务层 —— 导入/导出/换包测试/核对/diff/缓存兜底。
// 不是市场（市场归 T-013）。兼容性判定全在本服务（红线 4）。
//
// 驱动无关：取 *sql.DB（Supabase，modelpack.Install/ListInstalled 是 *sql.DB 接口），
// 取 *Live 做热换，取 repoRoot 做导入包落地目录与导出包源目录定位。
type ModelPackService struct {
	catalog  RelationCatalog
	db       *sql.DB
	snap     *Live
	repoRoot string // 本地包仓库根目录（装/导出定位包目录）
}

func (s *ModelPackService) WithRelationCatalog(c RelationCatalog) *ModelPackService {
	s.catalog = c
	return s
}

// NewModelPackService 构造装载工作台服务。
//   - db: 已 migrate 的 *sql.DB（驱动无关）
//   - snap: 可热换的 LiveSnapshot，换包经 SetModel 原子提交
//   - repoRoot: 本地包仓库根目录（包以 repoRoot/<name>/ 子目录形式存在）
func NewModelPackService(db *sql.DB, snap *Live, repoRoot string) *ModelPackService {
	return &ModelPackService{db: db, snap: snap, repoRoot: repoRoot}
}

// ============================================================
// 响应 DTO（对齐 spec §6 Data Binding）
// ============================================================

// PackStats 包统计。
type PackStats struct {
	Entities          int `json:"entities"`
	Relations         int `json:"relations"`
	Rules             int `json:"rules"`
	Actions           int `json:"actions"`
	Orchestrations    int `json:"orchestrations"`
	Journeys          int `json:"journeys"`
	AnalysisSpecs     int `json:"analysis_specs"`
	AnalysisMethods   int `json:"analysis_methods"`
	ReportSections    int `json:"report_sections"`
	ReportTemplates   int `json:"report_templates"`
	Workflows         int `json:"workflows"`
	ResourceBindings  int `json:"resource_bindings"`
	HarnessBindings   int `json:"harness_bindings"`
	DeliveryManifests int `json:"delivery_manifests"`
}

// ActivePackResponse 当前激活包元数据 + 统计（GET /model-packs/active）。
type ActivePackResponse struct {
	Name           string     `json:"name"`
	Version        string     `json:"version"`
	MetamodelEpoch string     `json:"metamodel_epoch"`
	Domain         string     `json:"domain"`
	LoadStatus     LoadStatus `json:"load_status"`
	Stats          PackStats  `json:"stats"`
}

// PackListItem 包列表项（GET /model-packs）。
type PackListItem struct {
	ID             string     `json:"id"`
	Name           string     `json:"name"`
	Version        string     `json:"version"`
	MetamodelEpoch string     `json:"metamodel_epoch"`
	LoadStatus     LoadStatus `json:"load_status"`
	Gaps           []string   `json:"gaps"`
	Stats          PackStats  `json:"stats"`
	IsActive       bool       `json:"is_active"`
}

// PackListResponse 包列表响应。
type PackListResponse struct {
	Items []PackListItem `json:"items"`
}

// ImportRequest 导入请求（multipart zip 或本地目录路径二选一）。
type ImportRequest struct {
	Path string `json:"path,omitempty"` // 本地目录路径（与 zip 二选一）
}

// ImportResponse 导入响应。
type ImportResponse struct {
	PackID           string     `json:"pack_id,omitempty"`
	Name             string     `json:"name,omitempty"`
	Version          string     `json:"version,omitempty"`
	LoadStatus       LoadStatus `json:"load_status"`
	Gaps             []string   `json:"gaps"`
	ConvertedFrom    string     `json:"converted_from,omitempty"`
	AlreadyInstalled bool       `json:"already_installed,omitempty"`
	Reason           string     `json:"reason,omitempty"` // unloadable 时填
}

// SwitchRequest 切换 active 包请求。
type SwitchRequest struct {
	PackID string `json:"pack_id"`
}

// SwitchResponse 切换响应（成功返回新 active；失败返回核对清单 + 保留旧包提示）。
type SwitchResponse struct {
	Success      bool                `json:"success"`
	Active       *ActivePackResponse `json:"active,omitempty"`
	Verify       []VerifyItem        `json:"verify,omitempty"`
	OldPreserved bool                `json:"old_preserved,omitempty"`
	Message      string              `json:"message,omitempty"`
}

// VerifyItem 重载核对清单项。
type VerifyItem struct {
	Item   string `json:"item"`
	Status string `json:"status"` // pass | fail | wait
	Detail string `json:"detail"`
}

// VerifyResponse 核对清单响应。
type VerifyResponse struct {
	Items []VerifyItem `json:"items"`
}

// DiffResponse 前后 diff 响应。
type DiffResponse struct {
	From             string      `json:"from"`
	To               string      `json:"to"`
	Identical        bool        `json:"identical"`
	Summary          DiffSummary `json:"summary"`
	Entities         []DiffEntry `json:"entities"`
	CognitiveDomains []DiffEntry `json:"cognitive_domains"`
}

// DiffSummary diff 汇总。
type DiffSummary struct {
	EntitiesAdded   int `json:"entities_added"`
	EntitiesRemoved int `json:"entities_removed"`
	DomainsAdded    int `json:"domains_added"`
	DomainsRemoved  int `json:"domains_removed"`
}

// DiffEntry 单条增删改。
type DiffEntry struct {
	Type  string `json:"type"` // added | removed
	Name  string `json:"name"`
	Label string `json:"label,omitempty"`
}

// CacheInvalidateRequest 缓存复位请求。
type CacheInvalidateRequest struct {
	Scope string `json:"scope"` // ontology | capability | all
}

// CacheInvalidateResponse 缓存复位响应。
type CacheInvalidateResponse struct {
	Scope   string `json:"scope"`
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// ============================================================
// 1. GET active
// ============================================================

// GetActive 返回当前激活包（snap.CurrentModel()）的元数据 + 统计。
// 无激活包时返回 (nil, nil) —— 供前端渲染 Empty 态（spec State Matrix：未装载任何包）。
func (s *ModelPackService) GetActive(ctx context.Context) (*ActivePackResponse, error) {
	model := s.snap.CurrentModel()
	if model == nil || (model.Version == "" && model.Domain == "" && len(model.EntityTypes) == 0) {
		return nil, nil
	}
	return &ActivePackResponse{
		Name:           s.activeName(),
		Version:        model.Version,
		MetamodelEpoch: EngineMetamodelEpoch,
		Domain:         model.Domain,
		LoadStatus:     LoadStatusNativeCompatible,
		Stats:          modelStats(model),
	}, nil
}

// activeName 从已安装包里找版本与当前模型一致的包名（active 包不落库 is_active 列，
// 运行时靠 snap 持模型；包名从 model_pack 表按 version 匹配回填展示）。
func (s *ModelPackService) activeName() string {
	model := s.snap.CurrentModel()
	if model == nil || s.db == nil {
		return ""
	}
	var name string
	_ = s.db.QueryRowContext(context.Background(),
		`SELECT name FROM model_pack WHERE version=$1 AND status='installed' ORDER BY installed_at DESC LIMIT 1`,
		model.Version,
	).Scan(&name)
	return name
}

// ============================================================
// 2. GET list
// ============================================================

// ListPacks 列本地仓库所有已装包，每包带后端判定的 load_status + gaps（红线 4/8）。
func (s *ModelPackService) ListPacks(ctx context.Context) (*PackListResponse, error) {
	packs, err := modelpack.ListInstalled(ctx, s.db)
	if err != nil {
		return nil, fmt.Errorf("list installed packs: %w", err)
	}
	activeVersion := ""
	if m := s.snap.CurrentModel(); m != nil {
		activeVersion = m.Version
	}

	items := make([]PackListItem, 0, len(packs))
	for _, p := range packs {
		manifest, model := s.loadPackMetadata(ctx, p)
		compat := CompatResult{Status: LoadStatusNativeCompatible, Gaps: []string{}}
		if manifest != nil {
			compat = CheckCompat(manifest, model)
		}
		isActive := activeVersion != "" && p.Version == activeVersion
		items = append(items, PackListItem{
			ID:             p.ID,
			Name:           p.Name,
			Version:        p.Version,
			MetamodelEpoch: manifestEpoch(manifest),
			LoadStatus:     compat.Status,
			Gaps:           compat.Gaps,
			Stats:          statsFromPack(p, model),
			IsActive:       isActive,
		})
	}
	return &PackListResponse{Items: items}, nil
}

// loadPackMetadata 从本地包目录重读 manifest + model（用于判兼容）。
// 包目录约定 repoRoot/<name>/；读不到则降级只用 DB 元数据（兼容判定退化为只看 DB 行）。
func (s *ModelPackService) loadPackMetadata(_ context.Context, p *modelpack.Pack) (*modelpack.Manifest, *schema.OntologyModel) {
	dir := s.packDir(p)
	if dir == "" {
		return nil, nil
	}
	loaded, err := loader.LoadPack(dir)
	if err != nil {
		return nil, nil
	}
	return loaded.Manifest, loaded.Model
}

func (s *ModelPackService) packDir(p *modelpack.Pack) string {
	if s.repoRoot == "" || p == nil {
		return ""
	}
	// 优先 repoRoot/<name>/；其次 repoRoot/<name>-<version>/。
	cand := filepath.Join(s.repoRoot, p.Name)
	if _, err := os.Stat(filepath.Join(cand, "manifest.yaml")); err == nil {
		return cand
	}
	cand2 := filepath.Join(s.repoRoot, p.Name+"-"+p.Version)
	if _, err := os.Stat(filepath.Join(cand2, "manifest.yaml")); err == nil {
		return cand2
	}
	return ""
}

func manifestEpoch(m *modelpack.Manifest) string {
	if m == nil {
		return ""
	}
	return m.Requires.MetamodelEpoch
}

func statsFromPack(p *modelpack.Pack, model *schema.OntologyModel) PackStats {
	if model != nil {
		return modelStats(model)
	}
	return PackStats{
		Entities:  p.EntityCount,
		Relations: p.RelationCount,
		Rules:     p.RuleCount,
		Actions:   p.ActionCount,
	}
}

func modelStats(m *schema.OntologyModel) PackStats {
	if m == nil {
		return PackStats{}
	}
	return PackStats{
		Entities:          len(m.EntityTypes),
		Relations:         len(m.Relations),
		Rules:             len(m.Logic),
		Actions:           len(m.Actions),
		Orchestrations:    len(m.Orchestrations),
		Journeys:          len(m.Journeys),
		AnalysisSpecs:     len(m.AnalysisSpecs),
		AnalysisMethods:   len(m.AnalysisMethods),
		ReportSections:    len(m.ReportSections),
		ReportTemplates:   len(m.ReportTemplates),
		Workflows:         len(m.Workflows),
		ResourceBindings:  len(m.ResourceBindings),
		HarnessBindings:   len(m.HarnessBindings),
		DeliveryManifests: len(m.DeliveryManifests),
	}
}

// ============================================================
// 3. POST import
// ============================================================

// Import 导入包：接 zip(multipart) 或本地目录路径。
// 流程：解析 manifest → CheckCompat → loader.LoadPack（含校验）→ modelpack.Install（不激活，红线 3）。
// 返回 load_status + gaps + converted_from。绝不自动激活。
func (s *ModelPackService) Import(ctx context.Context, req *ImportRequest, zipReader io.Reader) (*ImportResponse, error) {
	if req == nil && zipReader == nil {
		return nil, errors.New("import: need path or zip")
	}

	// 准备包目录：zip 解压到 repoRoot 临时子目录；path 直接用。
	var packDir string
	var cleanup func()
	var err error

	if zipReader != nil {
		packDir, cleanup, err = s.extractZip(zipReader)
		if err != nil {
			return nil, fmt.Errorf("import: extract zip: %w", err)
		}
		defer cleanup()
	} else if req.Path != "" {
		packDir = req.Path
		if _, err := os.Stat(filepath.Join(packDir, "manifest.yaml")); err != nil {
			return nil, fmt.Errorf("import: %s: manifest.yaml not found: %w", packDir, err)
		}
	} else {
		return nil, errors.New("import: empty path and no zip")
	}

	loaded, err := loader.LoadPack(packDir)
	if err != nil {
		// 装载/校验失败 → 不可装载
		return &ImportResponse{
			LoadStatus: LoadStatusUnloadable,
			Gaps:       []string{},
			Reason:     err.Error(),
		}, nil
	}

	compat := CheckCompat(loaded.Manifest, loaded.Model)
	if compat.Status == LoadStatusUnloadable {
		resp := &ImportResponse{
			Name:       loaded.Manifest.Name,
			Version:    loaded.Manifest.Version,
			LoadStatus: LoadStatusUnloadable,
			Gaps:       []string{},
			Reason:     compat.Reason,
		}
		return resp, nil
	}

	// 落库（不激活）。Install 幂等：同 name+version+hash 跳过。
	report, err := modelpack.Install(ctx, s.db, &modelpack.InstallInput{
		Manifest:    loaded.Manifest,
		Model:       loaded.Model,
		ContentHash: loaded.ContentHash,
	}, false)
	if err != nil {
		return nil, fmt.Errorf("import: install: %w", err)
	}

	return &ImportResponse{
		PackID:           report.PackID,
		Name:             report.Name,
		Version:          report.Version,
		LoadStatus:       compat.Status,
		Gaps:             compat.Gaps,
		ConvertedFrom:    compat.ConvertedFrom,
		AlreadyInstalled: report.AlreadyInstalled,
	}, nil
}

// extractZip 把上传 zip 解压到 repoRoot 下的临时目录，返回目录路径 + cleanup。
func (s *ModelPackService) extractZip(r io.Reader) (string, func(), error) {
	body, err := io.ReadAll(io.LimitReader(r, 64<<20)) // 64MB 上限
	if err != nil {
		return "", nil, err
	}
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return "", nil, fmt.Errorf("open zip: %w", err)
	}
	tmp, err := os.MkdirTemp(s.repoRoot, "import-")
	if err != nil {
		// repoRoot 可能不存在/不可写，退回系统临时目录
		tmp, err = os.MkdirTemp("", "import-")
		if err != nil {
			return "", nil, err
		}
	}
	for _, f := range zr.File {
		// 防 zip slip
		if strings.Contains(f.Name, "..") {
			continue
		}
		dst := filepath.Join(tmp, f.Name)
		if !strings.HasPrefix(filepath.Clean(dst)+string(os.PathSeparator), filepath.Clean(tmp)+string(os.PathSeparator)) {
			continue
		}
		if f.FileInfo().IsDir() {
			os.MkdirAll(dst, 0o755)
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			os.RemoveAll(tmp)
			return "", nil, err
		}
		rc, err := f.Open()
		if err != nil {
			os.RemoveAll(tmp)
			return "", nil, err
		}
		out, err := os.Create(dst)
		if err != nil {
			rc.Close()
			os.RemoveAll(tmp)
			return "", nil, err
		}
		if _, err := io.Copy(out, rc); err != nil {
			rc.Close()
			out.Close()
			os.RemoveAll(tmp)
			return "", nil, err
		}
		rc.Close()
		out.Close()
	}
	cleanup := func() { os.RemoveAll(tmp) }

	// 若 zip 根含单一子目录（常见打包形态），下钻一层。
	if entries, err := os.ReadDir(tmp); err == nil && len(entries) == 1 && entries[0].IsDir() {
		if _, err := os.Stat(filepath.Join(tmp, entries[0].Name(), "manifest.yaml")); err == nil {
			return filepath.Join(tmp, entries[0].Name()), cleanup, nil
		}
	}
	return tmp, cleanup, nil
}

// ============================================================
// 4. GET export
// ============================================================

// Export 按范围打包声明资产为 zip（红线 5：绝不含实例数据）。
// scope: full（manifest+ontology+capabilities+orchestrations+seed）/ declarative（不含 seed）/ manifest（仅 manifest）。
// 返回 zip 字节流，由 handler 写 Content-Type: application/zip。
func (s *ModelPackService) Export(ctx context.Context, packID, scope string) ([]byte, *modelpack.Manifest, error) {
	p, err := s.findPackByID(ctx, packID)
	if err != nil {
		return nil, nil, err
	}
	dir := s.packDir(p)
	if dir == "" {
		return nil, nil, fmt.Errorf("export: pack %s local directory not found", packID)
	}
	loaded, err := loader.LoadPack(dir)
	if err != nil {
		return nil, nil, fmt.Errorf("export: reload pack: %w", err)
	}

	// 收集要打包的相对路径（声明资产，按 scope 过滤）。
	assets := s.declaredAssets(loaded.Manifest, scope)
	// full 范围补充 ontology/entities-* 等所有 manifest 引用文件 + seed。
	// 直接复用 LoadedPack.Files（已 WalkDir 全量），按声明资产白名单过滤。
	include := make(map[string]bool, len(assets))
	for _, a := range assets {
		include[a] = true
	}

	buf := &bytes.Buffer{}
	zw := zip.NewWriter(buf)
	added := map[string]bool{}
	addFile := func(rel string) error {
		if added[rel] {
			return nil
		}
		full := filepath.Join(dir, rel)
		data, err := os.ReadFile(full)
		if err != nil {
			return nil // 缺文件跳过，不 fatal
		}
		w, err := zw.Create(rel)
		if err != nil {
			return err
		}
		if _, err := w.Write(data); err != nil {
			return err
		}
		added[rel] = true
		return nil
	}

	// manifest.yaml 永远打包
	_ = addFile("manifest.yaml")
	for _, rel := range loaded.Files {
		if include[rel] || scope == "full" && s.isDeclaredAsset(rel, loaded.Manifest) {
			_ = addFile(rel)
		}
	}
	if err := zw.Close(); err != nil {
		return nil, nil, err
	}
	return buf.Bytes(), loaded.Manifest, nil
}

// declaredAssets 按 scope 返回 manifest 声明的资产相对路径白名单。
func (s *ModelPackService) declaredAssets(m *modelpack.Manifest, scope string) []string {
	if scope == "" {
		scope = "full"
	}
	var assets []string
	add := func(f string) {
		if f != "" {
			assets = append(assets, filepath.ToSlash(f))
		}
	}
	add(m.RelationsFile)
	add(m.RulesFile)
	add(m.ActionsFile)
	add(m.ProvenanceFile)
	add(m.CapabilitiesFile)
	add(m.OrchestrationsFile)
	add(m.AnalysisSpecsFile)
	add(m.AnalysisMethodsFile)
	add(m.ReportSectionsFile)
	add(m.ReportTemplatesFile)
	add(m.WorkflowsFile)
	add(m.FunctionsFile)
	add(m.EvidenceTypesFile)
	add(m.JourneysFile)
	add(m.ResourceBindingsFile)
	add(m.HarnessBindingsFile)
	add(m.DeliveryManifestsFile)
	if scope == "full" {
		for _, sd := range m.SeedData {
			add(sd)
		}
	}
	// ontology/entities-* 在 full/declarative 都打包（属声明资产），由 isDeclaredAsset 按目录前缀判。
	return assets
}

// isDeclaredAsset 判定一个相对路径是否属声明资产（manifest 引用的文件 / ontology 目录 / seed）。
// 排除实例运行时数据（DB 里的 entity 行，不在文件系统里，本来也不会进 zip）。
func (s *ModelPackService) isDeclaredAsset(rel string, m *modelpack.Manifest) bool {
	rel = filepath.ToSlash(rel)
	if rel == "manifest.yaml" {
		return true
	}
	declared := []string{m.RelationsFile, m.RulesFile, m.ActionsFile, m.ProvenanceFile, m.CapabilitiesFile, m.OrchestrationsFile, m.AnalysisSpecsFile, m.AnalysisMethodsFile, m.ReportSectionsFile, m.ReportTemplatesFile, m.WorkflowsFile, m.FunctionsFile, m.EvidenceTypesFile, m.JourneysFile, m.ResourceBindingsFile, m.HarnessBindingsFile, m.DeliveryManifestsFile}
	for _, d := range declared {
		if d != "" && rel == filepath.ToSlash(d) {
			return true
		}
	}
	for _, sd := range m.SeedData {
		if sd != "" && rel == filepath.ToSlash(sd) {
			return true
		}
	}
	// ontology 目录下声明资产（entities-*.yaml / relations.yaml 等）
	if strings.HasPrefix(rel, "ontology/") {
		return true
	}
	return false
}

// ============================================================
// 5. POST switch-active（后端强校验：红线 1）
// ============================================================

// SwitchActive 切换 active 包。后端强校验（用户确认方案）：
//  1. CheckCompat 须非 unloadable
//  2. loader.LoadPack 重载候选模型到临时变量（不动 snap）
//  3. Verify(candidate) 跑重载核对清单
//  4. 全 pass 才 snap.SetModel(candidate) —— 原子失效+重读（红线 2）
//  5. 任一 fail 拒切，返回核对清单 + 旧 active 保留（snap 未动，旧包数据天然保留可切回）
func (s *ModelPackService) SwitchActive(ctx context.Context, req *SwitchRequest) (*SwitchResponse, error) {
	if req == nil || req.PackID == "" {
		return nil, errors.New("switch: pack_id is required")
	}
	p, err := s.findPackByID(ctx, req.PackID)
	if err != nil {
		return nil, err
	}
	dir := s.packDir(p)
	if dir == "" {
		return nil, fmt.Errorf("switch: pack %s local directory not found", req.PackID)
	}

	loaded, err := loader.LoadPack(dir)
	if err != nil {
		return &SwitchResponse{
			Success:      false,
			OldPreserved: true,
			Message:      fmt.Sprintf("候选包装载失败，保留旧 active 包: %v", err),
		}, nil
	}

	compat := CheckCompat(loaded.Manifest, loaded.Model)
	if compat.Status == LoadStatusUnloadable {
		return &SwitchResponse{
			Success:      false,
			OldPreserved: true,
			Message:      fmt.Sprintf("候选包不可装载，保留旧 active 包: %s", compat.Reason),
		}, nil
	}

	// 后端强校验：跑核对清单。红线 1 只在出现 fail 时拒切；
	// wait（如 seed 投影 Phase-1 占位）表示该维度本阶段不适用，不阻塞切换。
	items := s.verifyModel(ctx, loaded.Model)
	anyFail := false
	for _, it := range items {
		if it.Status == "fail" {
			anyFail = true
			break
		}
	}
	if anyFail {
		return &SwitchResponse{
			Success:      false,
			OldPreserved: true,
			Verify:       items,
			Message:      "模型包未通过核对，已保留当前版本。请查看失败项并修正。",
		}, nil
	}

	// 全 pass —— 原子提交（红线 2：原子失效缓存并重读；旧包数据保留可切回）
	if err := s.snap.Activate(ctx, loaded.Model); err != nil {
		return &SwitchResponse{OldPreserved: true, Message: fmt.Sprintf("日志契约未生效，保留旧模型：%v", err)}, nil
	}

	return &SwitchResponse{
		Success: true,
		Active: &ActivePackResponse{
			Name:           loaded.Manifest.Name,
			Version:        loaded.Manifest.Version,
			MetamodelEpoch: loaded.Manifest.Requires.MetamodelEpoch,
			Domain:         loaded.Model.Domain,
			LoadStatus:     compat.Status,
			Stats:          modelStats(loaded.Model),
		},
		Verify:  items,
		Message: "切换成功，缓存已原子失效并重读",
	}, nil
}

// ============================================================
// 6. GET active/verify
// ============================================================

// Verify 重载核对清单。model=nil 时核对当前 active；switch 内部传候选做预核对。
func (s *ModelPackService) Verify(ctx context.Context) (*VerifyResponse, error) {
	model := s.snap.CurrentModel()
	if model == nil {
		return &VerifyResponse{Items: []VerifyItem{{Item: "active 包", Status: "wait", Detail: "未装载任何包"}}}, nil
	}
	return &VerifyResponse{Items: s.verifyModel(ctx, model)}, nil
}

// verifyModel 跑核对清单：本体注册表/关系规则/能力编排/seed 投影/缓存原子失效。
// 红线 1：核对失败保留旧包（由 SwitchActive 消费此结果决定是否提交）。
func (s *ModelPackService) verifyModel(ctx context.Context, m *schema.OntologyModel) []VerifyItem {
	items := []VerifyItem{
		{
			Item:   "本体注册表已重载",
			Status: verifyStatus(len(m.EntityTypes) > 0, true),
			Detail: fmt.Sprintf("对象类型 %d 个", len(m.EntityTypes)),
		},
		{
			Item:   "关系/规则已重载",
			Status: verifyStatus(true, true),
			Detail: fmt.Sprintf("关系 %d · 事理规则 %d", len(m.Relations), len(m.Logic)),
		},
		{
			Item:   "Journey/方案资产已重载",
			Status: verifyStatus(true, true),
			Detail: fmt.Sprintf("Journey %d · 分析方案 %d · 方法 %d · 报告章节 %d · Workflow %d（旧编排 %d 兼容读取）", len(m.Journeys), len(m.AnalysisSpecs), len(m.AnalysisMethods), len(m.ReportSections), len(m.Workflows), len(m.Orchestrations)),
		},
		{
			Item:   "seed 投影",
			Status: "wait",
			Detail: "Phase 1 seed 投影待确认（候审事实走 TrustGate，非自动激活）",
		},
		{
			Item:   "缓存将原子失效",
			Status: "pass",
			Detail: "SetModel 原子替换，全域下次请求即重读（红线 2）",
		},
	}
	checks := CheckRelationSources(ctx, m, s.catalog)
	for _, r := range m.Relations {
		if check, ok := checks[r.Type]; ok {
			status := verifyStatus(check.Status != "blocked", true)
			if check.Status == "warning" {
				status = "wait"
			}
			items = append(items, VerifyItem{
				Item: "多对多来源 · " + r.Type, Status: status, Detail: check.Detail,
			})
			delete(checks, r.Type)
		}
	}
	return items
}

func verifyStatus(ok, _ bool) string {
	if ok {
		return "pass"
	}
	return "fail"
}

// ============================================================
// 7. GET diff
// ============================================================

// Diff 两包前后对比（只读，Phase 1 不做合并工具）。
// 对比维度：对象增删、认知域增删。
func (s *ModelPackService) Diff(ctx context.Context, fromID, toID string) (*DiffResponse, error) {
	from, err := s.findPackByID(ctx, fromID)
	if err != nil {
		return nil, fmt.Errorf("diff from: %w", err)
	}
	to, err := s.findPackByID(ctx, toID)
	if err != nil {
		return nil, fmt.Errorf("diff to: %w", err)
	}

	fromModel := s.loadModelOnly(from)
	toModel := s.loadModelOnly(to)
	if fromModel == nil || toModel == nil {
		return nil, errors.New("diff: 无法重载对比包模型（包目录缺失或校验失败）")
	}

	resp := &DiffResponse{From: fromID, To: toID}
	fromEnts := keySet(entityNames(fromModel))
	toEnts := keySet(entityNames(toModel))
	resp.Entities = diffEntries(fromEnts, toEnts, entityLabels(fromModel), entityLabels(toModel))
	resp.Summary.EntitiesAdded = countType(resp.Entities, "added")
	resp.Summary.EntitiesRemoved = countType(resp.Entities, "removed")

	fromDomains := keySet(domainKeys(fromModel))
	toDomains := keySet(domainKeys(toModel))
	resp.CognitiveDomains = diffEntries(fromDomains, toDomains, domainLabels(fromModel), domainLabels(toModel))
	resp.Summary.DomainsAdded = countType(resp.CognitiveDomains, "added")
	resp.Summary.DomainsRemoved = countType(resp.CognitiveDomains, "removed")

	resp.Identical = len(resp.Entities) == 0 && len(resp.CognitiveDomains) == 0
	return resp, nil
}

func (s *ModelPackService) loadModelOnly(p *modelpack.Pack) *schema.OntologyModel {
	dir := s.packDir(p)
	if dir == "" {
		return nil
	}
	loaded, err := loader.LoadPack(dir)
	if err != nil {
		return nil
	}
	return loaded.Model
}

func entityNames(m *schema.OntologyModel) []string {
	out := make([]string, 0, len(m.EntityTypes))
	for name := range m.EntityTypes {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

func entityLabels(m *schema.OntologyModel) map[string]string {
	out := make(map[string]string, len(m.EntityTypes))
	for name, td := range m.EntityTypes {
		label := td.Alias
		if label == "" {
			label = name
		}
		out[name] = label
	}
	return out
}

func domainKeys(m *schema.OntologyModel) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, d := range m.CognitiveDomains {
		if !seen[d.Key] {
			seen[d.Key] = true
			out = append(out, d.Key)
		}
	}
	sort.Strings(out)
	return out
}

func domainLabels(m *schema.OntologyModel) map[string]string {
	out := make(map[string]string, len(m.CognitiveDomains))
	for _, d := range m.CognitiveDomains {
		out[d.Key] = d.Label
	}
	return out
}

func keySet(items []string) map[string]bool {
	out := make(map[string]bool, len(items))
	for _, it := range items {
		out[it] = true
	}
	return out
}

func diffEntries(from, to map[string]bool, fromLabels, toLabels map[string]string) []DiffEntry {
	var entries []DiffEntry
	for name := range to {
		if !from[name] {
			entries = append(entries, DiffEntry{Type: "added", Name: name, Label: toLabels[name]})
		}
	}
	for name := range from {
		if !to[name] {
			entries = append(entries, DiffEntry{Type: "removed", Name: name, Label: fromLabels[name]})
		}
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Type != entries[j].Type {
			return entries[i].Type < entries[j].Type
		}
		return entries[i].Name < entries[j].Name
	})
	return entries
}

func countType(entries []DiffEntry, t string) int {
	n := 0
	for _, e := range entries {
		if e.Type == t {
			n++
		}
	}
	return n
}

// ============================================================
// 8. POST cache/invalidate
// ============================================================

// InvalidateCache 手动复位缓存（红线 6：兜底非主流程）。
// scope=all → snap.SetModel(CurrentModel()) 软重启认知世界（不重启进程）；
// scope=ontology/capability Phase 1 等价于 all（缓存即模型指针，重读即复位）。
func (s *ModelPackService) InvalidateCache(ctx context.Context, req *CacheInvalidateRequest) (*CacheInvalidateResponse, error) {
	scope := "all"
	if req != nil && req.Scope != "" {
		scope = req.Scope
	}
	switch scope {
	case "ontology", "capability", "all":
	default:
		return nil, fmt.Errorf("invalidate: invalid scope %q (want ontology|capability|all)", scope)
	}
	cur := s.snap.CurrentModel()
	if cur == nil {
		return &CacheInvalidateResponse{Scope: scope, Success: false, Message: "无激活包，无缓存可复位"}, nil
	}
	// 原子重读：把当前模型重新 Set 一遍，触发全域下次请求重读（红线 2 同机制）。
	if err := s.snap.Activate(ctx, cur); err != nil {
		return nil, err
	}
	return &CacheInvalidateResponse{
		Scope:   scope,
		Success: true,
		Message: "缓存已原子失效并重读（软重启认知世界，不重启进程）",
	}, nil
}

// ============================================================
// helpers
// ============================================================

// findPackByID 从 model_pack 表按 id 查包。
func (s *ModelPackService) findPackByID(ctx context.Context, packID string) (*modelpack.Pack, error) {
	packs, err := modelpack.ListInstalled(ctx, s.db)
	if err != nil {
		return nil, err
	}
	for _, p := range packs {
		if p.ID == packID {
			return p, nil
		}
	}
	return nil, fmt.Errorf("pack %s not found", packID)
}

// MarshalJSON 让 ImportResponse 在 unloadable 时带上 reason（兜底，正常路径 reason 字段已编码）。
func (r ImportResponse) MarshalJSON() ([]byte, error) {
	type alias ImportResponse
	if r.Gaps == nil {
		r.Gaps = []string{}
	}
	return json.Marshal(alias(r))
}
