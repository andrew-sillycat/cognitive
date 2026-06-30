package collector

import (
	"regexp"
	"strings"
)

// 分类器（P1：确定性分档,零 LLM）。依据"分类规则=声明契约 + 执行分档"方案。
//
// 档1 命名直配:文件名命中 keywords/doc_no,且不命中 exclude → 归(置信1.0)
// 档2 同义词归一:文件名抽到的词经别名归一到标准节点 → 归
// 0命中 → 待定(P1 进人工队列;P2 再上 LLM 兜底)
//
// 规则是声明在节点上的契约,可复算可审计;LLM 不参与 P1。

// ClassifyRule 分类节点的判据契约。
type ClassifyRule struct {
	Keywords  []string `json:"keywords,omitempty"`   // 命中即归(正例词/品牌名)
	DocNoPat  string   `json:"doc_no_pat,omitempty"` // 文号正则 → 权威轴
	Exclude   []string `json:"exclude,omitempty"`    // 边界:命中则不归(挡宽匹配)
	Threshold float64  `json:"threshold,omitempty"`  // LLM 置信阈值(P2 用)
	Multi     bool     `json:"multi,omitempty"`      // 是否允许多挂
	OnZeroHit string   `json:"on_zero_hit,omitempty"` // content | pending（0命中策略,P2 用）
}

// ClassNode 带规则的分类节点（taxonomy 节点 + ClassifyRule）。
type ClassNode struct {
	ID      string       `json:"id"`
	Name    string       `json:"name"`
	Kind    string       `json:"kind"`
	Aliases []string     `json:"aliases,omitempty"` // 来自独立同义词表（档2 归一）
	Rule    ClassifyRule `json:"rule"`
}

// ClassMatch 一条命中。
type ClassMatch struct {
	NodeID     string  `json:"node_id"`
	Name       string  `json:"name"`
	Kind       string  `json:"kind"`
	Confidence float64 `json:"confidence"`
	Via        string  `json:"via"`        // keyword | doc_no | alias | name
	MatchedOn  string  `json:"matched_on"` // 实际命中的词(最长匹配 tie-break 用)
}

// ClassifyResult 分类结果。
type ClassifyResult struct {
	Matches []ClassMatch `json:"matches"`
	Pending bool         `json:"pending"`         // 0命中 → 待定
	Reason  string       `json:"reason,omitempty"`
}

// Classify 对一份文件跑确定性分档（P1）。docNo 可空（采集期已从文件名抽出）。
func Classify(filename, docNo string, nodes []ClassNode) ClassifyResult {
	var matches []ClassMatch

	for _, n := range nodes {
		// 边界:命中 exclude 直接跳过本节点（挡宽匹配）
		if hitAny(filename, n.Rule.Exclude) {
			continue
		}
		// 档1-a:文号正则
		if n.Rule.DocNoPat != "" && docNo != "" {
			if ok, _ := regexp.MatchString(n.Rule.DocNoPat, docNo); ok {
				matches = append(matches, ClassMatch{n.ID, n.Name, n.Kind, 1.0, "doc_no", docNo})
				continue
			}
		}
		// 档1-b:关键词命中(取最长命中词)
		if hit := longestHit(filename, n.Rule.Keywords); hit != "" {
			matches = append(matches, ClassMatch{n.ID, n.Name, n.Kind, 1.0, "keyword", hit})
			continue
		}
		// 节点名命中
		if n.Name != "" && strings.Contains(filename, n.Name) {
			matches = append(matches, ClassMatch{n.ID, n.Name, n.Kind, 1.0, "name", n.Name})
			continue
		}
		// 档2:同义词归一(文件名含某别名 → 归该节点标准词)
		if hit := longestHit(filename, n.Aliases); hit != "" {
			matches = append(matches, ClassMatch{n.ID, n.Name, n.Kind, 1.0, "alias", hit})
			continue
		}
	}

	if len(matches) == 0 {
		return ClassifyResult{Pending: true, Reason: "命名0命中,待 LLM 兜底或人工(P1 进待定)"}
	}
	return ClassifyResult{Matches: dedupLongest(matches)}
}

// dedupLongest 同维(kind)内若多命中,保留命中词最长(最具体)的一条。
// 解决子串重叠:"海洋金融业" 同时命中 海洋金融 / 金融业 → 取更具体的 海洋金融。
// 命中词等长(真·歧义)则都留,交 ResolveMulti 按 multi 裁决。
func dedupLongest(ms []ClassMatch) []ClassMatch {
	best := map[string]ClassMatch{} // kind -> 最具体命中
	multi := map[string][]ClassMatch{}
	for _, m := range ms {
		cur, ok := best[m.Kind]
		switch {
		case !ok:
			best[m.Kind] = m
			multi[m.Kind] = []ClassMatch{m}
		case len(m.MatchedOn) > len(cur.MatchedOn):
			best[m.Kind] = m
			multi[m.Kind] = []ClassMatch{m}
		case len(m.MatchedOn) == len(cur.MatchedOn):
			multi[m.Kind] = append(multi[m.Kind], m)
		}
	}
	var out []ClassMatch
	for kind, b := range best {
		if len(multi[kind]) > 1 {
			out = append(out, multi[kind]...) // 等长歧义,都留给 ResolveMulti
		} else {
			out = append(out, b)
		}
	}
	return out
}

// ResolveMulti 按各节点的 multi 契约裁决多命中。
// 同 kind 内多命中且都不允许 multi → 该 kind 进待定（需人裁主次）。
func ResolveMulti(res ClassifyResult, nodeByID map[string]ClassNode) ClassifyResult {
	byKind := map[string][]ClassMatch{}
	for _, m := range res.Matches {
		byKind[m.Kind] = append(byKind[m.Kind], m)
	}
	var kept []ClassMatch
	pending := false
	for _, ms := range byKind {
		if len(ms) <= 1 {
			kept = append(kept, ms...)
			continue
		}
		// 多命中:任一节点允许 multi → 全保留(双挂)；否则进待定
		allowMulti := false
		for _, m := range ms {
			if n, ok := nodeByID[m.NodeID]; ok && n.Rule.Multi {
				allowMulti = true
			}
		}
		if allowMulti {
			kept = append(kept, ms...)
		} else {
			pending = true
		}
	}
	out := ClassifyResult{Matches: kept, Pending: pending}
	if pending {
		out.Reason = "同维多命中且不允许多挂,需人裁主次"
	}
	return out
}

// FlattenToClassNodes 把分类树展开成带规则的分类节点。
// P1：规则从节点派生——keywords = [Name] + Aliases（来自独立同义词表）。
// 富规则（exclude/doc_no/multi）后续由 FDE 在节点上声明，这里给最小默认。
func FlattenToClassNodes(root TaxonomyNode) []ClassNode {
	var out []ClassNode
	var walk func(n TaxonomyNode)
	walk = func(n TaxonomyNode) {
		if n.Name != "" { // 跳过纯 kind 容器根
			kws := append([]string{n.Name}, n.Aliases...)
			out = append(out, ClassNode{
				ID: n.ID, Name: n.Name, Kind: n.Kind, Aliases: n.Aliases,
				Rule: ClassifyRule{Keywords: kws},
			})
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	for _, c := range root.Children {
		walk(c)
	}
	return out
}

func hitAny(s string, kws []string) bool {
	for _, k := range kws {
		if k != "" && strings.Contains(s, k) {
			return true
		}
	}
	return false
}

// longestHit 返回 kws 中命中 s 的最长词（最具体）;无命中返回空。
func longestHit(s string, kws []string) string {
	best := ""
	for _, k := range kws {
		if k != "" && strings.Contains(s, k) && len(k) > len(best) {
			best = k
		}
	}
	return best
}
