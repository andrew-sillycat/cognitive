package cluster

import (
	"sort"
	"strings"
)

// ClassifyItem 是待分类的一个元素(库表/文件/职责),Text 为其可命中文本。
type ClassifyItem struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

// ClassifyRule 是一条分类规则:命中任一 Keywords 即为该 Category 贡献 Weight 分。
type ClassifyRule struct {
	Category string   `json:"category"`
	Keywords []string `json:"keywords"`
	Weight   float64  `json:"weight"`
}

// ClassifyResult 是一个 item 的分类结果:最高分类别 + 归一化 score + 命中证据。
type ClassifyResult struct {
	ItemID   string   `json:"item_id"`
	Category string   `json:"category"`
	Score    float64  `json:"score"`    // 0-1 归一化置信度
	Evidence []string `json:"evidence"` // 命中的关键词
}

// ByRule 对每个 item 做规则分类:关键词命中数 × 权重,取最高分类别。
//
// 算法:对每条规则统计 item.Text 命中的关键词,该类别得分 = 命中数 × Weight;
// 取得分最高的类别为结果,score 归一化为 该类得分 / 所有类别得分之和(值域 0-1)。
// 无任何命中的 item 结果 Category 为空、Score 为 0。确定性算法,同输入同输出。
//
// 匹配为大小写不敏感子串包含(中文无大小写,英文归一)。
func ByRule(items []ClassifyItem, rules []ClassifyRule) []ClassifyResult {
	results := make([]ClassifyResult, 0, len(items))
	for _, it := range items {
		text := strings.ToLower(it.Text)

		type score struct {
			cat      string
			val      float64
			evidence []string
		}
		var scores []score
		var total float64

		for _, r := range rules {
			var hits []string
			for _, kw := range r.Keywords {
				if kw == "" {
					continue
				}
				if strings.Contains(text, strings.ToLower(kw)) {
					hits = append(hits, kw)
				}
			}
			if len(hits) == 0 {
				continue
			}
			val := float64(len(hits)) * r.Weight
			scores = append(scores, score{cat: r.Category, val: val, evidence: hits})
			total += val
		}

		res := ClassifyResult{ItemID: it.ID}
		if len(scores) > 0 {
			// 取最高分,同分按类别名稳定排序
			sort.SliceStable(scores, func(i, j int) bool {
				if scores[i].val != scores[j].val {
					return scores[i].val > scores[j].val
				}
				return scores[i].cat < scores[j].cat
			})
			best := scores[0]
			res.Category = best.cat
			res.Evidence = best.evidence
			if total > 0 {
				res.Score = best.val / total
			}
		}
		results = append(results, res)
	}
	return results
}
