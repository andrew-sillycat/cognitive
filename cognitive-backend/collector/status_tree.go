package collector

// 状态树（执行态 report）：骨架 = 术语库分类树（地基②），文件挂到归类节点，
// 红绿灯沿树按"最差灯"向上聚合。spec §2 / §5 status-tree。

// StatusNode 状态树节点。
type StatusNode struct {
	TaxonomyID string         `json:"taxonomy_id"`
	Name       string         `json:"name"`
	Kind       string         `json:"kind"` // domain | dept | filetype | root
	Light      Light          `json:"light"`
	Counts     map[string]int `json:"counts"` // {done,running,failed,queued,pending}
	Total      int            `json:"total"`
	Children   []StatusNode   `json:"children,omitempty"`
	Files      []FileItem     `json:"files,omitempty"` // 叶层或展开时带
}

// BuildStatusTree 按术语库分类树骨架建状态树，把文件挂到其归类节点（按 groupBy 维度）。
// groupBy: domain | dept | filetype —— 对应文件 Tag 的 kind。
func BuildStatusTree(root TaxonomyNode, files []FileItem, groupBy string) StatusNode {
	// 文件按其在 groupBy 维度的 TaxonomyID 分组
	byNode := map[string][]FileItem{}
	for _, f := range files {
		nodeID := ""
		for _, t := range f.Tags {
			if t.Kind == groupBy && t.TaxonomyID != "" {
				nodeID = t.TaxonomyID
				break
			}
		}
		byNode[nodeID] = append(byNode[nodeID], f) // nodeID="" = 未归类
	}

	var build func(n TaxonomyNode) StatusNode
	build = func(n TaxonomyNode) StatusNode {
		sn := StatusNode{
			TaxonomyID: n.ID, Name: n.Name, Kind: n.Kind,
			Counts: map[string]int{},
		}
		var lights []Light
		// 本节点直挂的文件
		for _, f := range byNode[n.ID] {
			sn.Files = append(sn.Files, f)
			sn.Counts[string(f.Status)]++
			sn.Total++
			lights = append(lights, lightOf(f.Status))
		}
		// 子节点递归
		for _, c := range n.Children {
			cn := build(c)
			sn.Children = append(sn.Children, cn)
			lights = append(lights, cn.Light)
			sn.Total += cn.Total
			for k, v := range cn.Counts {
				sn.Counts[k] += v
			}
		}
		sn.Light = worstLight(lights) // 最差灯聚合：一支有 failed 则整支红
		return sn
	}
	tree := build(root)
	tree.Kind = "root"
	return tree
}
