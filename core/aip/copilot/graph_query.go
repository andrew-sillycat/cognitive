package copilot

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	graph "dintal.io/harvest/foundry/graphreasoning"
	"github.com/andrew-sillycat/cognitive/core/ontology/query"
)

func (p *graphPlan) build(ctx context.Context, names []string) (graph.QueryRequest, string, string, error) {
	q := graph.QueryRequest{Mode: p.task.Mode, Preset: p.task.Preset, AsOf: p.page.AsOf}
	page := p.page
	ask := func(msg string) (graph.QueryRequest, string, string, error) { return q, "", msg, nil }
	if page.CanvasOnly {
		if len(page.Canvas) == 0 {
			return ask("当前画布为空。请添加对象，或在页面明确切换为全库后重试。")
		}
		if strings.Contains(p.text, "全库") || q.Mode == "expand" {
			return ask("当前限定为仅画布对象。向外查询可能找到画布外的对象，请先在页面切换到全库。")
		}
		q.ScopeNodeIDs = page.Canvas
	} else if hasAny(p.text, "仅画布", "画布内", "只看画布", "只查画布", "画布上") {
		return ask("请先在页面切换到「仅画布对象」，再按画布范围查询。")
	}
	if msg := p.options(&q); msg != "" {
		return ask(msg)
	}
	if page.ObjectSet != nil && q.Mode == "expand" && len(page.Objects) == 0 && (hasAny(p.text, "对象集") || p.text == compact(p.task.Label)) {
		if page.ObjectSet.Revision < 1 || page.ObjectSet.ID == "" {
			return q, "", "", query.ErrInvalid
		}
		q.ObjectSet = page.ObjectSet
		return q, "", "", nil
	}
	if len(names) == 0 {
		names = objectTerms(p.text, p.task)
	}
	if q.Mode == "paths" && len(page.Objects) == 2 && len(names) == 0 && page.Objects[0] == "" && page.Objects[1] == "" {
		return ask("请选择起点和终点，或填写两个不同的对象名称。")
	}
	ids := []string{}
	for _, name := range names {
		id, note, err := p.resolve(ctx, name)
		if err != nil || note != "" {
			return q, "", note, err
		}
		ids = append(ids, id)
	}
	if len(page.Objects) > 0 {
		objects := slices.Clone(page.Objects)
		if len(objects) > 1 && q.Mode != "paths" && q.Mode != "expand" {
			return q, "", "", query.ErrInvalid
		}
		for i, value := range objects {
			if value == "" {
				continue
			}
			id, msg, err := p.resolve(ctx, compact(value))
			if err != nil || msg != "" {
				return q, "", msg, err
			}
			if id == "" {
				return ask("请指定具体的对象名称或编号。")
			}
			objects[i] = id
		}
		// A single name in a follow-up fills the missing endpoint.
		if q.Mode == "paths" && len(ids) == 1 && len(objects) == 2 && objects[0] != "" && objects[1] == "" && ids[0] != objects[0] {
			ids = []string{"", ids[0]}
		}
		for i, id := range ids {
			if id != "" && i < len(objects) && objects[i] != "" && objects[i] != id {
				return ask("问题中的对象和手选对象不一致，请核对后再查。")
			}
		}
		for len(ids) < len(objects) {
			ids = append(ids, "")
		}
		for i, id := range objects {
			if id != "" {
				ids[i] = id
			}
		}
	}
	var anchor string
	first := func(list []string) string {
		if len(list) > 0 {
			return list[0]
		}
		return ""
	}
	selected := page.Selected
	switch q.Mode {
	case "paths":
		for len(ids) < 2 {
			ids = append(ids, "")
		}
		if len(ids) != 2 {
			return ask("请指定起点和终点。")
		}
		if ids[0] == "" && ids[1] == "" {
			if len(selected) == 2 && !hasAny(p.text, "正向", "反向", "双向", "只看", "还有几条", "最短") {
				ids = slices.Clone(selected)
			} else if len(selected) > 2 {
				return ask("当前选中了多个对象，请在查找路径中指定起点和终点。")
			} else {
				ids = []string{page.Paths.Source, page.Paths.Target}
			}
		}
		for i := range ids {
			if ids[i] != "" {
				continue
			}
			if len(selected) == 1 && selected[0] != ids[1-i] {
				ids[i] = selected[0]
			}
			if ids[i] == "" {
				q.SourceID, q.TargetID = ids[0], ids[1]
				return ask("请指定" + []string{"起点", "终点"}[i] + "。可以选取画布对象，或在「查找路径」中填写名称和编号。")
			}
		}
		if ids[0] == ids[1] {
			return ask("起点和终点相同，请选择两个不同的对象。")
		}
		q.SourceID, q.TargetID = ids[0], ids[1]
	case "expand":
		if first(ids) == "" {
			ids = selected
		}
		if len(ids) == 0 {
			return ask("请指定要展开的起点。可以在画布选择对象，也可以输入名称或编号。")
		}
		q.SeedIDs = ids
	case "penetrate":
		q.TargetID = first(ids)
		if q.TargetID == "" {
			if len(selected) == 1 {
				q.TargetID = selected[0]
			} else if len(selected) == 0 && page.Analysis.Preset == q.Preset {
				q.TargetID = page.Analysis.Target
			}
		}
		if q.TargetID == "" {
			return ask("请指定要穿透的目标企业。")
		}
		if len(ids) == 2 {
			anchor = ids[1]
		}
	case "cycles":
		if len(ids) > 1 {
			return ask("请指定一个参与主体，或选择查询全部闭环。")
		}
		anchor = first(ids)
		if anchor == "" && !hasAny(p.text, "全部", "所有", "全图", "整个画布") {
			if len(selected) > 1 {
				return ask("请选择一个要核查的主体，或输入「全部闭环」。")
			}
			if len(selected) == 1 {
				anchor = selected[0]
			}
		}
	}
	refs := append(slices.Clone(q.SeedIDs), q.SourceID, q.TargetID, anchor)
	for _, id := range refs {
		if id != "" && page.CanvasOnly && !slices.Contains(page.Canvas, id) {
			return ask("指定的对象不在当前画布内。请在画布内重新选择。")
		}
	}
	// Anchors are filters, not query endpoints. Verify them even on an empty result.
	if anchor != "" || q.Mode == "penetrate" {
		for _, id := range []string{anchor, q.TargetID} {
			if id == "" {
				continue
			}
			nodes, err := p.svc.SearchNodes(ctx, p.scope, id, "")
			if err != nil {
				return q, "", "", err
			}
			idx := slices.IndexFunc(nodes, func(n graph.Node) bool { return n.ID == id })
			if idx < 0 {
				return ask("未找到可读取的对象，请重新选择。")
			}
			if id == anchor {
				p.anchorLabel = nodes[idx].Label
			}
			if (q.Mode == "cycles" || id == q.TargetID) && len(p.preset.TargetTypes) > 0 && !slices.Contains(p.preset.TargetTypes, nodes[idx].EntityType) {
				return ask("「" + nodes[idx].Label + "」不适用该模板，请重新选择目标对象。")
			}
		}
	}
	return q, anchor, "", nil
}

func (p graphPlan) options(q *graph.QueryRequest) string {
	t := p.text
	d := ""
	for _, word := range []string{"正向", "反向", "双向"} {
		if strings.Contains(t, word) {
			if d != "" {
				return "请只指定一个查询方向。"
			}
			d = map[string]string{"正向": "outbound", "反向": "inbound", "双向": "both"}[word]
		}
	}
	hops := 0
	if match := hopRE.FindStringSubmatch(t); match != nil {
		hops, _ = strconv.Atoi(match[1])
		if match[1] == "两" {
			hops = 2
		} else if i := strings.Index("一二三四五六七八九十", match[1]); i >= 0 {
			hops = 1 + i/3
		}
		if hops == 0 {
			return "请指定有效的跳数。"
		}
	}
	var rels, all []string
	for _, rel := range p.model.Relations {
		if !slices.Contains(all, rel.Type) {
			all = append(all, rel.Type)
		}
		if strings.Contains(t, rel.Type) || rel.Alias != "" && strings.Contains(t, rel.Alias) {
			rels = append(rels, rel.Type)
		}
	}
	if (strings.Contains(t, "只看") || strings.Contains(t, "仅看")) && len(rels) == 0 && !hasAny(t, "最短", "全部", "画布") && hops == 0 {
		return "未能确认要限定的关系，请先在页面勾选关系类型。"
	}
	switch q.Mode {
	case "paths", "expand":
		o := p.page.Paths
		fallback, lo, hi := 3, 2, 5
		if q.Mode == "expand" {
			o = p.page.Expand
			fallback, lo, hi = 1, 1, 4
			if hasAny(t, "担保了", "担保谁", "对外担保") {
				d = cmp.Or(d, "outbound")
				hops = cmp.Or(hops, 1)
			}
		}
		q.Direction = cmp.Or(d, o.Direction, "both")
		q.MaxHops = cmp.Or(hops, o.Hops, fallback)
		if q.MaxHops < lo || q.MaxHops > hi {
			return fmt.Sprintf("请指定 %d 到 %d 跳。", lo, hi)
		}
		if len(rels) > 0 {
			q.Relations = rels
		} else if o.Relations == nil {
			q.Relations = all
		} else {
			q.Relations = o.Relations
		}
		if len(q.Relations) == 0 {
			return "请至少选择一种关系。"
		}
	case "penetrate", "cycles":
		preset := p.preset
		if d != "" && d != preset.Direction {
			return "模板固定了查询方向，请按模板方向查询。"
		}
		o := p.page.Analysis
		if o.Preset != q.Preset {
			o = GraphOptions{}
		}
		fallback := 5
		if q.Mode == "penetrate" {
			fallback = 4
			q.ThresholdBps = cmp.Or(o.Threshold, preset.ThresholdBps, 5000)
			if match := thresholdRE.FindStringSubmatch(t); match != nil {
				value, _ := strconv.ParseFloat(match[1], 64)
				q.ThresholdBps = int64(math.Round(value * 100))
			}
			if q.ThresholdBps < 100 || q.ThresholdBps > 10000 {
				return "认定阈值须在 1% 至 100% 之间。"
			}
			if slices.Contains(preset.LockedParameters, "threshold_bps") && q.ThresholdBps != cmp.Or(preset.ThresholdBps, 5000) {
				return "模板已固定认定阈值，请按模板条件查询。"
			}
		} else {
			q.Relations = o.Relations
			if len(rels) > 0 {
				q.Relations = rels
			}
			if len(q.Relations) > 0 {
				allowed := slices.Clone(preset.Relations)
				for _, v := range preset.Variants {
					allowed = append(allowed, v.Relations...)
				}
				for _, rel := range q.Relations {
					if !slices.Contains(allowed, rel) {
						return "所选关系不在当前闭环模板范围内。"
					}
				}
				if slices.Contains(preset.LockedParameters, "relations") {
					if !slices.Equal(q.Relations, preset.Relations) {
						return "模板已固定关系，请按模板条件查询。"
					}
					q.Relations = nil
				}
			}
		}
		q.MaxHops = cmp.Or(hops, o.Hops, preset.MaxHops, fallback)
		if slices.Contains(preset.LockedParameters, "max_hops") && q.MaxHops != preset.MaxHops {
			return "模板已固定层级，请按模板条件查询。"
		}
		if q.MaxHops < 1 || q.MaxHops > 6 || q.Mode == "cycles" && q.MaxHops < 2 {
			return "层级超出模板支持的范围。"
		}
	}
	for _, rel := range q.Relations {
		if !slices.Contains(all, rel) {
			return "所选关系已失效，请刷新画布。"
		}
	}
	return ""
}
