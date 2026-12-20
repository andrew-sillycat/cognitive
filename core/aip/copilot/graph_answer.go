package copilot

import (
	"fmt"
	"slices"
	"strings"

	graph "dintal.io/harvest/foundry/graphreasoning"
)

// Build the answer from the exact response used to render the canvas. Never
// ask an LLM to reconstruct edges, ownership weights or observation counts.
func graphAnswer(r *graph.QueryResponse, anchor, anchorLabel string, receipt *SkillReceipt) string {
	labels := map[string]string{}
	edges := map[string]graph.Edge{}
	if anchorLabel != "" {
		labels[anchor] = anchorLabel
	}
	for _, n := range r.Graph.Nodes {
		labels[n.ID] = n.Label
	}
	for _, e := range r.Graph.Edges {
		edges[e.ID] = e
	}
	label := func(id string) string {
		if labels[id] != "" {
			return labels[id]
		}
		return id
	}
	evidence := func(ids ...string) {
		for _, id := range ids {
			if len(receipt.Evidence) < 24 && !slices.Contains(receipt.Evidence, id) {
				receipt.Evidence = append(receipt.Evidence, id)
			}
		}
	}
	path := func(nodes, links []string) string {
		if len(nodes) == 0 {
			return ""
		}
		var b strings.Builder
		b.WriteString(label(nodes[0]))
		for i, id := range links {
			if i+1 >= len(nodes) {
				break
			}
			e, ok := edges[id]
			switch {
			case !ok:
				fmt.Fprintf(&b, " —[%s]— ", id)
			case e.From == nodes[i]:
				fmt.Fprintf(&b, " —%s→ ", e.Label)
			default:
				fmt.Fprintf(&b, " ←%s— ", e.Label)
			}
			b.WriteString(label(nodes[i+1]))
			evidence(id)
		}
		return b.String()
	}
	var lines []string
	add := func(format string, a ...any) { lines = append(lines, fmt.Sprintf(format, a...)) }
	if r.Truncated {
		add("结果已截断，仅列出已返回的内容。请缩小范围后重查。")
		if r.Mode == "paths" && len(r.Paths) == 0 || r.Mode == "penetrate" && r.Penetration == nil {
			return strings.Join(lines, "\n")
		}
	}
	switch r.Mode {
	case "paths":
		if len(r.Paths) == 0 {
			add("在当前范围和条件下未找到路径。")
			break
		}
		hops, count := r.Paths[0].Hops, 0
		for _, p := range r.Paths {
			if p.Hops == hops {
				count++
			}
		}
		if r.Truncated {
			add("已返回 %d 条路径，其中 %d 条为 %d 跳。", len(r.Paths), count, hops)
		} else {
			add("找到 %d 条路径，最短 %d 跳，共 %d 条。", len(r.Paths), hops, count)
		}
		for i, v := range r.Paths[:min(count, 5)] {
			add("%d. %s", i+1, path(v.NodeIDs, v.EdgeIDs))
		}
		if len(r.Paths) > min(count, 5) {
			add("其余路径可在画布下方逐条查看。")
		}
	case "expand":
		add("含起点共 %d 个对象、%d 条关系。", len(r.Graph.Nodes), len(r.Graph.Edges))
		for _, e := range r.Graph.Edges[:min(len(r.Graph.Edges), 6)] {
			add("%s —%s→ %s", label(e.From), e.Label, label(e.To))
			evidence(e.ID)
		}
		if len(r.Graph.Edges) > 6 {
			add("已列出前 6 条关系。")
		}
	case "penetrate":
		if r.Penetration == nil {
			add("当前没有可核验的穿透结果。")
			break
		}
		add("目标企业 · %s", r.Penetration.TargetLabel)
		count := 0
		for _, h := range r.Penetration.Holders {
			if anchor != "" && anchor != h.HolderID {
				continue
			}
			count++
			if count > 6 {
				continue
			}
			state := map[string]string{"verified_match": "达到阈值，人工核验一致", "verified_human_only": "人工已核验实控", "unverified_candidate": "达到阈值，待人工认定", "below_threshold": "未达阈值"}[h.VerificationState]
			if r.Truncated {
				state = "仅统计已返回路径，无法判定完整比例"
			}
			add("%s　直接 %.2f%% + 间接 %.2f%% = 合计 %.2f%%（%s）", h.HolderLabel, float64(h.DirectBps)/100, float64(h.IndirectBps)/100, float64(h.TotalBps)/100, state)
			for _, v := range h.Paths[:min(len(h.Paths), 3)] {
				add("  %s · %s", path(v.NodeIDs, v.EdgeIDs), v.Formula)
			}
		}
		if count == 0 && !r.Truncated {
			add("按当前条件未找到符合的持有人。")
		} else if count > 6 {
			add("其余持有人请在穿透表中查看。")
		}
	case "cycles":
		count := 0
		var details []string
		for _, c := range r.Cycles {
			if anchor != "" && !slices.Contains(c.NodeIDs, anchor) {
				continue
			}
			count++
			if count > 5 {
				continue
			}
			detail := path(c.NodeIDs, c.EdgeIDs)
			if c.TotalAmountFen > 0 {
				detail += fmt.Sprintf("（已知金额合计 %.2f 万元）", float64(c.TotalAmountFen)/1e6)
			}
			details = append(details, detail)
		}
		if r.Truncated && count == 0 {
			add("当前数据不足以排除闭环。")
		} else if anchor == "" {
			add("在当前范围内找到 %d 个闭环。", count)
		} else {
			add("在当前范围内，%s 参与了 %d 个闭环。", label(anchor), count)
		}
		lines = append(lines, details...)
		if count > 5 {
			add("其余闭环请在画布中查看。")
		}
	}
	return strings.Join(lines, "\n")
}
