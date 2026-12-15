package glossary

import (
	"context"
	"sort"
	"strings"
)

// 本文件给术语库补「分类树 Taxonomy」——采集器归一所需的带 Kind/Aliases/ParentID 的
// 一等分类树。现有 GetCategories 只产 {Key,Label,Count,Children}，不够采集器归一用。
//
// 设计（最小侵入，不改 SourceTerm 存储）：
//   kind 编码为 term.Category 路径的根段：
//     domain/海洋金融     → kind=domain
//     dept/金融工作局      → kind=dept
//     filetype/pdf        → kind=filetype
//   GetTaxonomy(kind) 过滤该 kind 下的 term，拼树，并把每个 term 的 Aliases
//   挂到对应节点——采集器据此把文件名抽到的原始词（"区金融工作局反馈"）归一到标准节点。

// TaxonomyNode 分类树节点（带 Kind/Aliases/ParentID，供采集器归一）。
type TaxonomyNode struct {
	ID       string         `json:"id"`        // 稳定 ID = 完整 category 路径
	Name     string         `json:"name"`      // 标准词（路径末段）
	Kind     string         `json:"kind"`      // domain | dept | filetype
	ParentID string         `json:"parent_id"` // 父节点 ID（根的父为空）
	Aliases  []string       `json:"aliases"`   // 同义词（归一用）
	Count    int            `json:"count"`
	Children []TaxonomyNode `json:"children,omitempty"`
}

// TaxonomyResponse 某 kind 的分类树。
type TaxonomyResponse struct {
	Kind  string         `json:"kind"`
	Nodes []TaxonomyNode `json:"nodes"`
}

// GetTaxonomy 返回指定 kind（domain|dept|filetype）的分类树。
// kind 为空时返回所有 kind 的根。
func (s *SourceGlossaryService) GetTaxonomy(ctx context.Context, kind string) (*TaxonomyResponse, error) {
	terms, err := s.store.List(ctx, SourceTermFilter{})
	if err != nil {
		return nil, err
	}
	// 别名独立在同义词表（Synonym），按标准词建索引，挂到对应分类节点。
	synByTerm := map[string][]string{}
	if s.synonyms != nil {
		if syns, err := s.synonyms.List(ctx); err == nil {
			for _, syn := range syns {
				synByTerm[syn.Term] = syn.Aliases
			}
		}
	}
	// 收集该 kind 下的所有 term：category 以 "kind/" 开头，或 category == kind。
	type agg struct {
		name    string
		aliases map[string]struct{}
		count   int
	}
	nodes := map[string]*agg{}          // pathID -> agg
	childrenOf := map[string][]string{} // parentID -> []childID

	ensure := func(path string) *agg {
		if nodes[path] == nil {
			seg := path
			if i := strings.LastIndex(path, "/"); i >= 0 {
				seg = path[i+1:]
			}
			nodes[path] = &agg{name: seg, aliases: map[string]struct{}{}}
		}
		return nodes[path]
	}

	for _, t := range terms {
		cat := strings.TrimSpace(t.Category)
		if cat == "" {
			continue
		}
		if kind != "" && cat != kind && !strings.HasPrefix(cat, kind+"/") {
			continue
		}
		// 拼祖先链，每层建节点。
		for _, anc := range categoryAncestors(cat) {
			ensure(anc)
		}
		leaf := ensure(cat)
		leaf.count++
		for _, a := range t.Aliases {
			if trimmed := strings.TrimSpace(a); trimmed != "" && trimmed != t.Term {
				leaf.aliases[trimmed] = struct{}{}
			}
		}
		for _, a := range synByTerm[t.Term] {
			if trimmed := strings.TrimSpace(a); trimmed != "" && trimmed != t.Term {
				leaf.aliases[trimmed] = struct{}{}
			}
		}
	}

	// 建父子关系。
	for path := range nodes {
		parent := ""
		if i := strings.LastIndex(path, "/"); i >= 0 {
			parent = path[:i]
		}
		if parent != "" {
			childrenOf[parent] = append(childrenOf[parent], path)
		}
	}

	kindOf := func(path string) string {
		if i := strings.Index(path, "/"); i >= 0 {
			return path[:i]
		}
		return path
	}

	var build func(path string) TaxonomyNode
	build = func(path string) TaxonomyNode {
		a := nodes[path]
		parent := ""
		if i := strings.LastIndex(path, "/"); i >= 0 {
			parent = path[:i]
		}
		node := TaxonomyNode{
			ID: path, Name: a.name, Kind: kindOf(path), ParentID: parent,
			Aliases: keysSorted(a.aliases), Count: a.count,
		}
		kids := childrenOf[path]
		sort.Strings(kids)
		for _, k := range kids {
			node.Children = append(node.Children, build(k))
		}
		return node
	}

	// 根 = 无父的节点（kind 维度下，根段本身即根，如 "domain"）。
	var roots []string
	for path := range nodes {
		if !strings.Contains(path, "/") {
			roots = append(roots, path)
		}
	}
	sort.Strings(roots)
	resp := &TaxonomyResponse{Kind: kind}
	for _, r := range roots {
		resp.Nodes = append(resp.Nodes, build(r))
	}
	return resp, nil
}

func keysSorted(m map[string]struct{}) []string {
	if len(m) == 0 {
		return nil
	}
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
