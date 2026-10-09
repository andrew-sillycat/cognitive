package collector

import (
	"regexp"
	"strings"
)

// 规则引擎：D 排除 / B 文件名→归一 / C 重要性 / F 用途。全部确定性，正则+字典。
// 归一依赖术语库 taxonomy（地基②），由调用方注入分类树。

// TaxonomyNode 是术语库分类树节点的本地视图（避免直接耦合 cognitive 包）。
// 调用方从 GET /glossary/taxonomy 拿到后转成本类型注入。
type TaxonomyNode struct {
	ID       string
	Name     string
	Kind     string
	ParentID string
	Aliases  []string
	Children []TaxonomyNode
}

// Excluded 报告文件是否命中 D 排除规则（命中直接跳过，不入队）。
func Excluded(name string, rules []ExcludeRule) bool {
	lower := strings.ToLower(name)
	for _, r := range rules {
		switch r.Kind {
		case ExcludeExt:
			if strings.HasSuffix(lower, strings.ToLower(r.Value)) {
				return true
			}
		case ExcludePrefix:
			if strings.HasPrefix(name, r.Value) {
				return true
			}
		case ExcludeDir:
			if strings.Contains(name, strings.Trim(r.Value, "/")+"/") {
				return true
			}
		}
	}
	return false
}

// Importance 按 C 规则判重要性，默认 mid。
func Importance(name string, rules []ImpRule) ImpLevel {
	for _, r := range rules {
		if r.Pattern == "" {
			continue
		}
		if ok, _ := regexp.MatchString(r.Pattern, name); ok {
			return r.Level
		}
	}
	return ImpMid
}

// ResolveUsageHard 按 F 硬规则判用途（短路 LLM）。命中返回标签，否则空（留给 LLM 推导）。
func ResolveUsageHard(name string, rules []UsageRule) []string {
	var tags []string
	for _, r := range rules {
		if r.Pattern == "" {
			continue
		}
		if ok, _ := regexp.MatchString(r.Pattern, name); ok {
			tags = append(tags, r.Usage)
		}
	}
	return tags
}

// ExtractTags 按 B 文件名规则抽标签，并归一到术语库标准词。
// trees: 各 kind 的分类树根（domain/dept/filetype），用于别名归一。
func ExtractTags(name string, rules []NameRule, trees map[string]TaxonomyNode) []Tag {
	var tags []Tag
	for _, r := range rules {
		if r.Pattern == "" {
			continue
		}
		re, err := regexp.Compile(r.Pattern)
		if err != nil {
			continue
		}
		m := re.FindStringSubmatch(name)
		if m == nil {
			continue
		}
		raw := m[0]
		if len(m) > 1 {
			raw = m[1] // 有捕获组取第一组
		}
		tag := Tag{Kind: r.Tag, Raw: raw, Value: raw}
		// dept/domain/filetype 归一到术语库标准节点
		if root, ok := trees[r.Tag]; ok {
			if node, hit := normalize(raw, root); hit {
				tag.Value = node.Name
				tag.TaxonomyID = node.ID
			}
		}
		tags = append(tags, tag)
	}
	return tags
}

// normalize 在分类树里按 Name/Aliases 把原始词归一到标准节点。
// "区金融工作局反馈" → 命中别名 "金融局" → 标准节点 "金融工作局"。
func normalize(raw string, root TaxonomyNode) (TaxonomyNode, bool) {
	var walk func(n TaxonomyNode) (TaxonomyNode, bool)
	walk = func(n TaxonomyNode) (TaxonomyNode, bool) {
		// 名字或别名是 raw 的子串（政务命名常带前后缀，如"区XX局反馈"）
		if n.Name != "" && strings.Contains(raw, n.Name) {
			return n, true
		}
		for _, a := range n.Aliases {
			if a != "" && strings.Contains(raw, a) {
				return n, true
			}
		}
		for _, c := range n.Children {
			if hit, ok := walk(c); ok {
				return hit, true
			}
		}
		return TaxonomyNode{}, false
	}
	// 根本身通常是 kind 容器，从子节点开始匹配
	for _, c := range root.Children {
		if hit, ok := walk(c); ok {
			return hit, true
		}
	}
	return TaxonomyNode{}, false
}
