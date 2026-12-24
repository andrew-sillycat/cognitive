package ontologydesign

import (
	"fmt"
	"slices"
	"strings"

	"dintal.io/harvest/foundry/graphreasoning"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func templateIndex(items []schema.GraphReasoningPreset, id string) int {
	return slices.IndexFunc(items, func(p schema.GraphReasoningPreset) bool { return p.ID == id })
}

func (d *draft) changeGraphTemplate(c Change) error {
	items := slices.Clone(graphreasoning.EditablePresets(d.model))
	i := templateIndex(items, c.Key)
	if err := checkExistence(c, i >= 0); err != nil {
		return err
	}
	if c.Action == "delete" {
		if templateIndex(graphreasoning.EditablePresets(d.published), c.Key) >= 0 {
			return invalid("已发布的分析模板请改为下架")
		}
		items = slices.Delete(items, i, i+1)
	} else {
		if c.GraphTemplate == nil || c.GraphTemplate.ID != c.Key || strings.TrimSpace(c.GraphTemplate.Label) != c.Label || c.Label == "" || !validText(c.Label, c.GraphTemplate.Description) {
			return invalid("请检查分析模板标识、名称和说明")
		}
		p := *c.GraphTemplate
		p.Label = c.Label
		if i >= 0 && items[i].Algorithm != p.Algorithm {
			return invalid("如需更改算法，请新建模板")
		}
		if !p.Disabled {
			if err := graphreasoning.ValidateTemplate(d.model, p); err != nil {
				return invalid("分析模板「%s」%v", p.Label, err)
			}
		}
		if i < 0 {
			items = append(items, p)
		} else {
			items[i] = p
		}
	}
	d.model.GraphReasoning = &schema.GraphReasoningDef{Presets: items}
	return nil
}

func templateDiffs(base, next *schema.OntologyModel) []DraftDiffItem {
	old, current := graphreasoning.EditablePresets(base), graphreasoning.EditablePresets(next)
	var result []DraftDiffItem
	for _, p := range current {
		action, description := "added", "新增分析模板"
		if i := templateIndex(old, p.ID); i >= 0 {
			if sameDefinition(old[i], p) {
				continue
			}
			action, description = "modified", "更新计算参数或展示配置"
			if old[i].Disabled && !p.Disabled {
				description = "重新上架"
			}
		}
		if p.Disabled {
			description = "下架，已保存的子图将跳过此分析"
		}
		result = append(result, DraftDiffItem{Kind: "graph_template", Action: action, Key: p.ID, Label: p.Label, Details: []string{description}})
	}
	for _, p := range old {
		if templateIndex(current, p.ID) < 0 {
			result = append(result, DraftDiffItem{Kind: "graph_template", Action: "deleted", Key: p.ID, Label: p.Label})
		}
	}
	return result
}

func checkGraphTemplates(base, next *schema.OntologyModel) error {
	if next.GraphReasoning == nil {
		return nil
	}
	prior := graphreasoning.EditablePresets(base)
	seen := map[string]bool{}
	for _, p := range next.GraphReasoning.Presets {
		if seen[p.ID] {
			return fmt.Errorf("分析模板标识重复 %s", p.ID)
		}
		seen[p.ID] = true
		if p.Disabled {
			continue
		}
		if err := graphreasoning.ValidateTemplate(next, p); err != nil {
			// Imported legacy packs may have optional fallback fields. Block new
			// errors, but don't force their repair on unrelated draft changes.
			i := templateIndex(prior, p.ID)
			if i >= 0 && sameDefinition(prior[i], p) {
				if oldErr := graphreasoning.ValidateTemplate(base, prior[i]); oldErr != nil && err.Error() == oldErr.Error() {
					continue
				}
			}
			return fmt.Errorf("分析模板「%s」%w", p.Label, err)
		}
	}
	return nil
}
