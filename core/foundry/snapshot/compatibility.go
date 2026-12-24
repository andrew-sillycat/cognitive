package snapshot

import (
	"fmt"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/modelpack"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// LoadStatus 装载状态（红线 4：只后端判，前端只展示）。
//
// - native_compatible：requires 与当前引擎完全匹配，原生可装载。
// - converted：旧纪元/版本已转换到当前纪元（补空位 + 标缺口 gaps），可装载但带缺口。
// - unloadable：不可恢复的兼容冲突（如引擎版本不满足），带 reason。
type LoadStatus string

const (
	LoadStatusNativeCompatible LoadStatus = "native_compatible"
	LoadStatusConverted        LoadStatus = "converted"
	LoadStatusUnloadable       LoadStatus = "unloadable"
)

// CompatResult 兼容性判定结果。
type CompatResult struct {
	Status        LoadStatus `json:"load_status"`
	Gaps          []string   `json:"gaps,omitempty"`
	Reason        string     `json:"reason,omitempty"`
	ConvertedFrom string     `json:"converted_from,omitempty"` // 旧纪元标识（converted 时填）
}

// CheckCompat 判定一个 manifest 相对当前引擎的装载状态（红线 4）。
//
// 判定顺序：
//  1. requires.ontology_engine_version 不满足当前引擎版本 → unloadable + reason
//  2. requires.metamodel_epoch 与当前引擎纪元不一致 → converted（旧纪元转换），缺口由缺口判定补
//  3. 缺口判定：active 本体已声明但包内 model 缺的字段/关系/能力 → 入 gaps
//  4. 否则 native_compatible
//
// model 可为 nil（仅做 requires/纪元判定，用于包列表里未载入模型的快速归类）。
func CheckCompat(m *modelpack.Manifest, model *schema.OntologyModel) CompatResult {
	if m == nil {
		return CompatResult{Status: LoadStatusUnloadable, Reason: "manifest is nil"}
	}

	// 1. 引擎版本语义满足性（">=0.2.0" 之类）
	if m.Requires.OntologyEngineVersion != "" {
		if !engineVersionSatisfied(EngineOntologyVersion, m.Requires.OntologyEngineVersion) {
			return CompatResult{
				Status: LoadStatusUnloadable,
				Reason: fmt.Sprintf("requires ontology_engine_version %q not satisfied by engine %q",
					m.Requires.OntologyEngineVersion, EngineOntologyVersion),
			}
		}
	}

	// 2. 纪元判定
	result := CompatResult{Status: LoadStatusNativeCompatible}
	epoch := m.Requires.MetamodelEpoch
	if epoch != "" && epoch != EngineMetamodelEpoch {
		result.Status = LoadStatusConverted
		result.ConvertedFrom = epoch
		result.Gaps = append(result.Gaps, fmt.Sprintf("metamodel_epoch %q -> %q (纪元转换补空位)", epoch, EngineMetamodelEpoch))
	}

	// 3. 缺口判定：包内 model 缺 active 已声明的对象/关系/能力
	if model != nil {
		gaps := detectGaps(model)
		if len(gaps) > 0 {
			if result.Status == LoadStatusNativeCompatible {
				result.Status = LoadStatusConverted
			}
			result.Gaps = append(result.Gaps, gaps...)
		}
	}

	if result.Gaps == nil {
		result.Gaps = []string{}
	}
	return result
}

// detectGaps 检测 model 内声明的对象是否缺少关键字段（纪元转换补空位的典型缺口）。
// 当前启发式：对象缺 description / identity_fields 视为缺口（旧纪元常见）。
// 这是有意保守的判定 —— 真实纪元迁移规则 Phase 2 再细化，Phase 1 只标可识别的空位。
func detectGaps(m *schema.OntologyModel) []string {
	if m == nil {
		return nil
	}
	var gaps []string
	for name, td := range m.EntityTypes {
		if td.Description == "" && td.NLDefinition == "" {
			gaps = append(gaps, fmt.Sprintf("entity %s: 缺 description/nl_definition（纪元转换补空位）", name))
		}
		if len(td.IdentityFields) == 0 {
			gaps = append(gaps, fmt.Sprintf("entity %s: 缺 identity_fields（纪元转换补空位）", name))
		}
	}
	return gaps
}

// engineVersionSatisfied 解析形如 ">=0.2.0" / ">0.1.0" / "0.2.0" 的约束，
// 判定 engineVer 是否满足。仅支持 >= / > / = / 无前缀四种约束，够 model_pack 用。
// 版本号按点分段数值比较（0.2.0 -> [0,2,0]）。
func engineVersionSatisfied(engineVer, constraint string) bool {
	engineVer = strings.TrimSpace(engineVer)
	constraint = strings.TrimSpace(constraint)
	if constraint == "" {
		return true
	}

	op := "="
	ver := constraint
	switch {
	case strings.HasPrefix(constraint, ">="):
		op = ">="
		ver = strings.TrimSpace(constraint[2:])
	case strings.HasPrefix(constraint, ">"):
		op = ">"
		ver = strings.TrimSpace(constraint[1:])
	case strings.HasPrefix(constraint, "="):
		op = "="
		ver = strings.TrimSpace(constraint[1:])
	}

	cmp := compareVersion(engineVer, ver)
	switch op {
	case ">=":
		return cmp >= 0
	case ">":
		return cmp > 0
	case "=":
		return cmp == 0
	}
	return false
}

// compareVersion 按 semver 点分段数值比较：a>b →1，a==b →0，a<b →-1。
// 段数不同时按已有段比，都等则段多者视为更大（0.2.0 > 0.2）。
func compareVersion(a, b string) int {
	as := versionSegments(a)
	bs := versionSegments(b)
	n := len(as)
	if len(bs) < n {
		n = len(bs)
	}
	for i := 0; i < n; i++ {
		if as[i] != bs[i] {
			if as[i] < bs[i] {
				return -1
			}
			return 1
		}
	}
	if len(as) == len(bs) {
		return 0
	}
	if len(as) < len(bs) {
		return -1
	}
	return 1
}

func versionSegments(v string) []int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	parts := strings.Split(v, ".")
	out := make([]int, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		n := 0
		neg := false
		if strings.HasPrefix(p, "-") {
			neg = true
			p = p[1:]
		}
		for _, ch := range p {
			if ch < '0' || ch > '9' {
				break
			}
			n = n*10 + int(ch-'0')
		}
		if neg {
			n = -n
		}
		out = append(out, n)
	}
	return out
}
