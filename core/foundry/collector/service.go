package collector

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"dintal.io/harvest/foundry/datasupply/domain"
	"dintal.io/harvest/foundry/datasupply/ports"
)

// 采集服务：把配置 + profile 流程 + 增量 + 写 Dataset 串起来。
// 依赖经端口注入（守解耦，装配层接真实现）：
//   - FileLister：列桶/目录文件（复用 T-026 connector 取数）
//   - StructuredParser：csv/xls 确定性解析（复用 SchemaInferenceService）
//   - LLMProfiler：pdf/word/ofd 画像（经框架 chatClient，不引 LLM SDK）
//   - IDatasetRepository：写 Dataset（地基①）
//   - TaxonomyProvider：拉术语库分类树（地基②）
//
// 夜间调度不在这里——注册为 jobcenter 的 metadata_harvest job_type（地基③），
// 调度/重试/触发链归作业中心，采集器只提供 executor。

// RawFile 列举到的源文件元信息（采集期客观，不含业务解释）。
type RawFile struct {
	Name  string
	Ext   string
	Mtime string
	Size  int64
	DocNo string // 采集期从文件名抽的文号（如 福府办〔2024〕27号），分类权威轴用
}

// FileLister 列桶/目录文件。
type FileLister interface {
	List(ctx context.Context, bucket, prefix string) ([]RawFile, error)
}

// ProfileResult 单文件 profile 产出。
type ProfileResult struct {
	Schema     domain.Schema
	RowCount   int
	SampleRows []map[string]string // bounded rows for design-time evaluation
	Confidence float64             // structured=1.0；LLM<1
	UsageTags  []string            // LLM 推导的用途（硬规则未命中时）
}

// StructuredParser csv/xls 确定性解析（conf=1.0）。
type StructuredParser interface {
	Parse(ctx context.Context, f RawFile) (ProfileResult, error)
}

// LLMProfiler pdf/word/ofd 非确定画像（conf<1，经 chatClient）。
type LLMProfiler interface {
	Profile(ctx context.Context, f RawFile, conf LlmProfileConf) (ProfileResult, error)
}

// TaxonomyProvider 拉术语库分类树（按 kind）。
type TaxonomyProvider interface {
	Tree(ctx context.Context, kind string) (TaxonomyNode, error)
}

// Service 采集服务。
// Execution snapshots are process-local, just like the collector store.
var ErrNoProfile = errors.New("当前配置暂无采集结果，请先运行采集")

type profileSnapshot struct {
	col   Collector
	items []FileItem
}

type Service struct {
	mu         sync.RWMutex
	results    map[string]profileSnapshot
	files      FileLister
	structured StructuredParser
	llm        LLMProfiler
	datasets   ports.IDatasetRepository
	taxonomy   TaxonomyProvider
	idGen      func() string
}

// NewService 构造采集服务。
func NewService(files FileLister, sp StructuredParser, llm LLMProfiler, ds ports.IDatasetRepository, tax TaxonomyProvider, idGen func() string) *Service {
	return &Service{files: files, structured: sp, llm: llm, datasets: ds, taxonomy: tax, idGen: idGen}
}

// Latest returns the last completed result for this configuration. A GET must never run a collection.
func (s *Service) Latest(col Collector) ([]FileItem, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	report, ok := s.results[col.ID]
	if !ok || report.col.ConfigRev != col.ConfigRev || report.col.SourceID != col.SourceID || report.col.Bucket != col.Bucket || report.col.Prefix != col.Prefix {
		return nil, ErrNoProfile
	}
	return append([]FileItem{}, report.items...), nil
}

// handlerFor 按 A 类型路由选 handler。
func handlerFor(ext string, routes []TypeRoute) HandlerKind {
	for _, r := range routes {
		for _, e := range r.Extensions {
			if e == ext {
				return r.Handler
			}
		}
	}
	return HandlerFallback
}

// Profile 对一个 Collector 跑一遍 profile。返回处理出的 FileItem 列表。
// 这是 metadata_harvest job 的核心逻辑（被 jobcenter executor 调）。
func (s *Service) Profile(ctx context.Context, col Collector) ([]FileItem, error) {
	raws, err := s.files.List(ctx, col.Bucket, col.Prefix)
	if err != nil {
		return nil, fmt.Errorf("collector: list files: %w", err)
	}
	// 预拉分类树（B 归一用）
	trees := map[string]TaxonomyNode{}
	for _, kind := range []string{"domain", "dept", "filetype"} {
		if t, err := s.taxonomy.Tree(ctx, kind); err == nil {
			trees[kind] = t
		}
	}

	// 分类节点（契约驱动 Classify 用）：把各 kind 树展开成带规则的 ClassNode。
	var classNodes []ClassNode
	for _, t := range trees {
		classNodes = append(classNodes, FlattenToClassNodes(t)...)
	}
	classByID := map[string]ClassNode{}
	for _, n := range classNodes {
		classByID[n.ID] = n
	}

	var items []FileItem
	for _, rf := range raws {
		// D 排除：命中直接跳过，不入队
		if Excluded(rf.Name, col.Config.ExcludeRules) {
			continue
		}
		item := FileItem{
			ID: s.idGen(), Name: rf.Name, Ext: rf.Ext, Mtime: rf.Mtime,
			Status: FileQueued,
			Tags:   ExtractTags(rf.Name, col.Config.NameRules, trees), // B 正则抽取
			Imp:    Importance(rf.Name, col.Config.ImpRules),          // C
		}
		// 分类：契约驱动 Classify（档1命名直配+档2归一），叠加到 Tags。
		cls := ResolveMulti(Classify(rf.Name, rf.DocNo, classNodes), classByID)
		for _, m := range cls.Matches {
			item.Tags = append(item.Tags, Tag{Kind: m.Kind, Value: m.Name, Raw: m.MatchedOn, TaxonomyID: m.NodeID})
		}
		// 0命中或多命中歧义 → 标待确认（P2 接 LLM 兜底/人裁）
		if cls.Pending {
			item.NeedsClassify = true
		}
		// F 用途：硬规则优先（短路 LLM）
		item.UsageTags = ResolveUsageHard(rf.Name, col.Config.UsageRules)

		// A 类型路由 → handler
		item.Status = FileRunning
		res, perr := s.runHandler(ctx, rf, col.Config)
		item.ProfiledAt = time.Now().UTC().Format(time.RFC3339)
		if perr != nil {
			item.Status = FileFailed
			item.ErrorReason = perr.Error()
			items = append(items, item)
			continue
		}
		// LLM 低置信 → 盲区/待确认，不落图
		if res.Confidence > 0 && res.Confidence < col.Config.LlmProfile.ConfidenceThr {
			item.Status = FilePending
			items = append(items, item)
			continue
		}
		// 硬规则没命中用途时，采纳 LLM 推导
		if len(item.UsageTags) == 0 {
			item.UsageTags = res.UsageTags
		}
		// 写 Dataset（地基①）
		dsID, werr := s.writeDataset(ctx, col, rf, res, item.UsageTags)
		if werr != nil {
			item.Status = FileFailed
			item.ErrorReason = werr.Error()
			items = append(items, item)
			continue
		}
		item.DatasetID = dsID
		item.Status = FileDone
		items = append(items, item)
	}
	s.mu.Lock()
	if s.results == nil {
		s.results = make(map[string]profileSnapshot)
	}
	s.results[col.ID] = profileSnapshot{col: col, items: append([]FileItem{}, items...)}
	s.mu.Unlock()
	return items, nil
}

func (s *Service) runHandler(ctx context.Context, rf RawFile, cfg CollectConfig) (ProfileResult, error) {
	switch handlerFor(rf.Ext, cfg.TypeRoutes) {
	case HandlerStructured:
		return s.structured.Parse(ctx, rf) // conf=1.0
	case HandlerLLM, HandlerOFDConvert:
		if s.llm == nil || !cfg.LlmProfile.Enabled {
			return ProfileResult{}, fmt.Errorf("llm profiler not available for %s", rf.Name)
		}
		return s.llm.Profile(ctx, rf, cfg.LlmProfile)
	default:
		return ProfileResult{}, fmt.Errorf("fallback: 不支持的类型 %s", rf.Ext)
	}
}

// writeDataset 把 profile 结果落成 Dataset（Kind=file），带用途标签 + 增量 mtime。
func (s *Service) writeDataset(ctx context.Context, col Collector, rf RawFile, res ProfileResult, usage []string) (string, error) {
	id := s.idGen()
	ds, err := domain.NewDataset(id, col.SourceID, rf.Name, domain.KindFile)
	if err != nil {
		return "", err
	}
	ds.MarkParsed(res.Schema, res.RowCount)
	ds.UsageTags = usage      // F 用途路由
	ds.SourceMtime = rf.Mtime // G 增量
	ds.SourceSize = rf.Size
	ds.Provenance = domain.Provenance{DataSourceID: col.SourceID, Kind: domain.KindFile, AcquiredAt: rf.Mtime}
	if len(res.SampleRows) > 500 {
		ds.Rows = append([]map[string]string(nil), res.SampleRows[:500]...)
	} else {
		ds.Rows = append([]map[string]string(nil), res.SampleRows...)
	}
	profileFingerprint, _ := json.Marshal(struct {
		Schema domain.Schema
		Rows   int
		Sample []map[string]string
		Mtime  string
		Size   int64
	}{Schema: res.Schema, Rows: res.RowCount, Sample: ds.Rows, Mtime: rf.Mtime, Size: rf.Size})
	digest := sha256.Sum256(profileFingerprint)
	ds.Digest = "sha256:" + hex.EncodeToString(digest[:])
	ds.Revision = "profile-" + hex.EncodeToString(digest[:8])
	if err := s.datasets.Save(ctx, ds); err != nil {
		return "", err
	}
	return id, nil
}
