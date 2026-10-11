package recommend

import (
	"context"
	"math"
	"sort"
	"strconv"
	"strings"
)

// L2 数据画像探针（规格 §3 L2）—— 读实例数据样本，产出"按数据实际形态"的画像。
//
// Kind=Batch：输入是跨会话稳定的实例总体事实（某列在全量实例里的基数/分布），
// 由调度器周期预计算入 RecommendationStore，实时 Recommend() 读缓存（规格 §5）。
// ResolvedBy=data。
//
// 数据限制（诚实）：OAG 无聚合/range 原语，只能 object_search 取样本做**估计**。
// 故所有 L2 画像标注 sampled=true + sample_size，置信度反映"采样估计"而非精确统计。

// MetricProfileProbe 单探针跑全部四类画像（共用一次样本扫描，规格 §3 L2 工程要点）：
//
//	L2-1 基数分析   → 区分维度/枚举/高基数(ID/度量)
//	L2-2 分布分析   → 选聚合方式（偏态→中位数，均匀→均值）
//	L2-3 空值率     → 候选可信度下调 + 缺口提示
//	L2-4 相关性     → （实验性，预留，本版仅占位标记）
type MetricProfileProbe struct {
	SampleLimit int // 采样上限；0 用默认
}

func (p *MetricProfileProbe) ID() string         { return "l2_data_profile" }
func (p *MetricProfileProbe) Kind() ProbeKind    { return ProbeBatch }
func (p *MetricProfileProbe) ResolvedBy() string { return ResolvedByData }

const defaultProfileSampleLimit = 200

// Run 对选中实体的每个属性扫一次样本，产出画像候选。
// batch 探针：调度器调用它预计算；实时路径不直接跑（引擎读缓存）。
func (p *MetricProfileProbe) Run(ctx context.Context, rc *RecommendContext) ([]Candidate, error) {
	if rc.Model == nil || rc.Query == nil {
		return nil, nil // 无模型或无数据访问 → 优雅降级
	}
	limit := p.SampleLimit
	if limit <= 0 {
		limit = defaultProfileSampleLimit
	}

	out := []Candidate{}
	for _, eid := range rc.EntityIDs {
		et, ok := rc.Model.EntityTypes[eid]
		if !ok {
			continue
		}
		for pname, prop := range et.Properties {
			// 派生属性已是指标，画像无意义；跳过
			if prop.Supply.Kind == "derived" {
				continue
			}
			samples, err := rc.Query.SampleColumn(ctx, eid, pname, limit)
			if err != nil || len(samples) == 0 {
				continue // 取不到样本不阻塞，跳过该列
			}
			prof := profileColumn(samples)
			out = append(out, profileCandidate(eid, pname, prof, entityLabel(rc.Model, eid), propLabel(prop, pname)))
		}
	}
	return out, nil
}

// columnProfile 单列画像结果（采样估计）。
type columnProfile struct {
	sampleSize    int
	nonNull       int
	distinct      int
	nullRate      float64 // 空值率 [0,1]
	cardinalityHi bool    // 高基数（distinct/nonNull 高）→ 偏 ID/度量
	numeric       bool    // 样本是否大体可解析为数值
	skewed        bool    // 数值分布是否偏态（均值与中位数偏离大）
	suggestedAgg  string  // 据分布选的聚合：SUM/AVG/median 提示
	roleHint      string  // dimension | measure | identifier
}

// profileColumn 单遍样本扫描，一次算出基数/空值/数值分布（L2-1/2/3 共用扫描）。
func profileColumn(samples []string) columnProfile {
	prof := columnProfile{sampleSize: len(samples)}
	seen := map[string]struct{}{}
	nums := make([]float64, 0, len(samples))

	for _, v := range samples {
		t := strings.TrimSpace(v)
		if t == "" || strings.EqualFold(t, "null") {
			continue // 空值
		}
		prof.nonNull++
		seen[t] = struct{}{}
		if f, err := strconv.ParseFloat(t, 64); err == nil {
			nums = append(nums, f)
		}
	}
	prof.distinct = len(seen)
	if prof.sampleSize > 0 {
		prof.nullRate = 1 - float64(prof.nonNull)/float64(prof.sampleSize)
	}

	// L2-1 基数：distinct/nonNull 比例高 → 高基数
	if prof.nonNull > 0 {
		ratio := float64(prof.distinct) / float64(prof.nonNull)
		prof.cardinalityHi = ratio > 0.8
	}

	// 数值判定：非空样本里大部分能解析为数 → numeric
	prof.numeric = prof.nonNull > 0 && float64(len(nums))/float64(prof.nonNull) > 0.8

	// L2-2 分布：数值列算偏态，选聚合
	if prof.numeric && len(nums) > 0 {
		prof.skewed = isSkewed(nums)
		switch {
		case prof.cardinalityHi:
			prof.suggestedAgg = "SUM" // 高基数数值 → 适合求和
		case prof.skewed:
			prof.suggestedAgg = "median" // 偏态 → 中位数比均值稳
		default:
			prof.suggestedAgg = "AVG"
		}
	}

	// 角色提示（L2-1 结论）
	switch {
	case prof.cardinalityHi && prof.numeric:
		prof.roleHint = "measure"
	case prof.cardinalityHi && !prof.numeric:
		prof.roleHint = "identifier" // 高基数非数值 → 多半是 ID
	default:
		prof.roleHint = "dimension" // 低基数 → 维度/枚举
	}
	return prof
}

// isSkewed 用均值与中位数的相对偏离判定偏态（采样估计，非严格统计）。
func isSkewed(nums []float64) bool {
	n := len(nums)
	if n < 3 {
		return false
	}
	var sum float64
	for _, x := range nums {
		sum += x
	}
	mean := sum / float64(n)

	sorted := make([]float64, n)
	copy(sorted, nums)
	sort.Float64s(sorted)
	median := sorted[n/2]
	if n%2 == 0 {
		median = (sorted[n/2-1] + sorted[n/2]) / 2
	}

	scale := math.Abs(mean)
	if scale < 1e-9 {
		scale = 1
	}
	return math.Abs(mean-median)/scale > 0.2 // 偏离 > 20% 视为偏态
}

// profileCandidate 把列画像转成候选（dimension 或 measure，带采样元数据）。
func profileCandidate(eid, pname string, prof columnProfile, entityLabel, propLabel string) Candidate {
	payload := map[string]any{
		"name":        entityLabel + propLabel + "画像",
		"host_entity": eid,
		"property":    pname,
		"role_hint":   prof.roleHint, // measure | dimension | identifier
		"distinct":    prof.distinct, // 基数（采样）
		"null_rate":   round2(prof.nullRate),
		"sampled":     true, // 诚实：采样估计
		"sample_size": prof.sampleSize,
		"term_type":   roleToTermType(prof.roleHint),
	}
	if prof.numeric {
		payload["suggested_aggregation"] = prof.suggestedAgg
		payload["skewed"] = prof.skewed
	}

	// 置信度：采样估计基线 0.7；空值率高则下调（L2-3：数据质量影响可信度）
	conf := 0.7
	if prof.nullRate > 0.3 {
		conf -= 0.2
	}
	if prof.sampleSize < 30 {
		conf -= 0.1 // 样本太小，估计不稳
	}

	ev := []Evidence{{
		Label:     "数据画像",
		Ref:       "sample:" + eid + "." + pname,
		Highlight: profileSummary(prof),
	}}

	return Candidate{
		Kind:       roleToCandidateKind(prof.roleHint),
		Payload:    payload,
		Confidence: conf,
		ResolvedBy: ResolvedByData,
		ProbeID:    "l2_data_profile",
		Evidence:   ev,
	}
}

func roleToTermType(role string) string {
	if role == "measure" {
		return "measure"
	}
	return "dimension"
}

func roleToCandidateKind(role string) string {
	if role == "measure" {
		return "metric"
	}
	return "dimension"
}

func profileSummary(p columnProfile) string {
	parts := []string{
		"基数≈" + strconv.Itoa(p.distinct),
		"空值率" + strconv.FormatFloat(round2(p.nullRate)*100, 'f', 0, 64) + "%",
		"样本" + strconv.Itoa(p.sampleSize),
	}
	if p.numeric {
		parts = append(parts, "数值")
		if p.skewed {
			parts = append(parts, "偏态")
		}
	}
	return strings.Join(parts, " · ")
}

func round2(f float64) float64 {
	return math.Round(f*100) / 100
}
