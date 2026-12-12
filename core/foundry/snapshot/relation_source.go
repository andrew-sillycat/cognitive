package snapshot

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"dintal.io/harvest/foundry/datasupply/domain"
	"dintal.io/ontology/schema"
)

// RelationCatalog reads dataset profiles only. No relationship instances are
// created, counted or approved by the model activation check.
type RelationCatalog interface {
	Get(context.Context, string) (*domain.Dataset, error)
}

type RelationSourceCheck struct {
	Status string `json:"status"` // blocked | empty | checked
	Detail string `json:"detail"`
}

func blocked(reason string) RelationSourceCheck { return RelationSourceCheck{"blocked", reason} }

// CheckRelationSources is shared by the design projection and SwitchActive.
// Re-read the catalog per request. A saved draft is never evidence of readiness.
func CheckRelationSources(ctx context.Context, m *schema.OntologyModel, catalog RelationCatalog) map[string]RelationSourceCheck {
	results := map[string]RelationSourceCheck{}
	profiles := map[string]*domain.Dataset{}
	counts := map[string]int{}
	for _, r := range m.Relations {
		counts[r.Type]++
	}
	for _, r := range m.Relations {
		if schema.RelationCardinalityCode(r.Cardinality) != "M:N" {
			continue
		}
		b := r.Mapping
		switch {
		case counts[r.Type] != 1:
			results[r.Type] = blocked("关系标识重复，请在模型包中区分后再绑定。")
		case r.LinkKind == schema.LinkKindDerivedClue || r.Derivation != (schema.RelationDerivationDef{}) || r.Discovery.Rule != "" || (r.Discovery.Mode != "" && r.Discovery.Mode != "explicit" && r.Discovery.Mode != "explicit_human_only"):
			results[r.Type] = blocked("需验证推导规则与输入来源，当前无法自动核验。")
		case b == nil || b.Mode == "direct" || b.Mode == "unconfigured" || b.Mode == "":
			results[r.Type] = blocked("请绑定关联数据集，指定起点和终点的对象 ID 列。")
		case b.Mode == "backing_object":
			results[r.Type] = blocked("需验证中间对象和两条 N:1 关系的供数，目前仅有结构定义。")
		case b.Mode == "api" || b.Mode == "manual":
			results[r.Type] = blocked("仅声明写入方式，尚无可验证的供数配置。可改用关联数据集。")
		case b.Mode != "join_table":
			results[r.Type] = blocked("多对多关系不能使用单列外键，请选择关联数据集。")
		default:
			if _, ok := profiles[b.Dataset]; !ok && catalog != nil && b.Dataset != "" {
				d, err := catalog.Get(ctx, b.Dataset)
				if err == nil {
					profiles[b.Dataset] = d
				} else {
					profiles[b.Dataset] = nil
				}
			}
			results[r.Type] = checkJoinProfile(r, profiles[b.Dataset])
		}
	}
	return results
}

func checkJoinProfile(r schema.RelationDef, d *domain.Dataset) RelationSourceCheck {
	b := r.Mapping
	if d == nil || d.ID != b.Dataset || d.ID == "" || d.DataSourceID == "" || (d.Status != domain.StatusParsed && d.Status != domain.StatusImported) || d.RowCount < len(d.Rows) {
		return blocked("无法验证数据集，请选择已解析且可用的数据集。")
	}
	if b.BridgeEntity != "" || b.SourceLink != "" || b.TargetLink != "" {
		return blocked("关联表不可同时配置中间对象。")
	}
	// Identity properties distinguish multiple edges for a single endpoint pair.
	keys := append([]string{b.SourceField, b.TargetField}, r.IdentityProps...)
	fields := map[string]int{}
	for _, f := range d.Schema.Fields {
		fields[f.Name]++
	}
	required := map[string]bool{}
	for _, k := range keys {
		if strings.TrimSpace(k) == "" || k != strings.TrimSpace(k) || required[k] {
			return blocked("起点、终点和身份属性须分别对应不同的非空列。")
		}
		required[k] = true
	}
	for _, p := range r.Properties {
		if p.Required {
			required[p.Name] = true
		}
	}
	for k := range required {
		if fields[k] != 1 {
			return blocked(fmt.Sprintf("数据集缺少或重复列「%s」。", k))
		}
	}
	if d.RowCount == 0 {
		return RelationSourceCheck{"empty", "列映射有效，来源为 0 行。允许切换模型，当前没有来源记录。"}
	}
	if len(d.Rows) == 0 {
		return blocked("来源包含记录但没有可核验的样本，请重新解析数据集。")
	}
	seen := map[string]int{}
	for i, row := range d.Rows {
		for k := range required {
			if strings.TrimSpace(row[k]) == "" {
				return blocked(fmt.Sprintf("样本第 %d 行的「%s」为空。", i+1, k))
			}
		}
		values := make([]string, len(keys))
		for j, k := range keys {
			values[j] = strings.TrimSpace(row[k])
		}
		key, _ := json.Marshal(values)
		if line := seen[string(key)]; line != 0 {
			return blocked(fmt.Sprintf("样本第 %d 行与第 %d 行的关系键重复，请核对两端及身份属性。", i+1, line))
		}
		seen[string(key)] = i + 1
	}
	return RelationSourceCheck{"checked", fmt.Sprintf("来源共 %d 行，列映射及 %d 行样本通过。未核对全量对象或写入关系。", d.RowCount, len(d.Rows))}
}
