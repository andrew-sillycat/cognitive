// Package cluster 是认知中心的底层聚类/分类算法能力(确定性,不走 LLM)。
//
// 两个具象能力:
//   - ByEmbedding 语义聚类:向量余弦相似度贪心归并(文件集聚类)
//   - ByRule      规则分类:关键词加权命中(库表分类画像)
//
// 算法本体与说明(spec.go)同在本包:算法演进只改此处,总览页与编排只引用 spec 端点。
// 与 embedding、向量检索同属底层算法能力,不是治理对象,故不做平台能力卡片。
package cluster

import (
	"errors"
	"math"
	"sort"
)

// ClusterItem 是参与语义聚类的一个元素。Vec 为其 embedding 向量。
type ClusterItem struct {
	ID   string    `json:"id"`
	Text string    `json:"text,omitempty"`
	Vec  []float64 `json:"vec"`
}

// ClusterGroup 是一个聚类结果:成员 ID 列表 + 质心向量。
// Label 取组内第一个成员的 Text(若有),作为可读标签。
type ClusterGroup struct {
	Members []string  `json:"members"`
	Center  []float64 `json:"center"`
	Label   string    `json:"label,omitempty"`
}

// ByEmbedding 对带向量的 items 做语义聚类:O(n²) 余弦相似度贪心归并。
//
// 算法:遍历每个 item,与已有组的质心比相似度,≥threshold 归入最相似的组并更新质心;
// 无匹配组则新建组。结果按组大小降序。threshold 值域 (0,1],越大聚得越细。
//
// 余弦相似度由本包私有 cosineSim 提供(与 aip/intent.CosineSim 同源,避免 foundry→aip 依赖)。
// 量小(百~千)无压力;上万需换 ANN,当前不引。
func ByEmbedding(items []ClusterItem, threshold float64) ([]ClusterGroup, error) {
	if threshold <= 0 || threshold > 1 {
		return nil, errors.New("cluster: threshold must be in (0,1]")
	}
	if len(items) == 0 {
		return []ClusterGroup{}, nil
	}

	type acc struct {
		members []string
		labels  []string
		center  []float64
		count   int
	}
	var groups []*acc

	for _, it := range items {
		if len(it.Vec) == 0 {
			return nil, errors.New("cluster: item " + it.ID + " has empty vec")
		}
		bestIdx := -1
		bestScore := threshold // 必须 ≥ threshold 才归入
		for i, g := range groups {
			score := cosineSim(it.Vec, g.center)
			if score >= bestScore {
				bestScore = score
				bestIdx = i
			}
		}
		if bestIdx < 0 {
			// 新建组,拷贝向量避免共享底层数组
			center := make([]float64, len(it.Vec))
			copy(center, it.Vec)
			groups = append(groups, &acc{
				members: []string{it.ID},
				labels:  []string{it.Text},
				center:  center,
				count:   1,
			})
			continue
		}
		g := groups[bestIdx]
		g.members = append(g.members, it.ID)
		g.labels = append(g.labels, it.Text)
		g.count++
		// 增量更新质心均值(仅在等长时;不等长保持原质心)
		if len(g.center) == len(it.Vec) {
			n := float64(g.count)
			for i := range g.center {
				g.center[i] = (g.center[i]*(n-1) + it.Vec[i]) / n
			}
		}
	}

	out := make([]ClusterGroup, 0, len(groups))
	for _, g := range groups {
		label := ""
		for _, l := range g.labels {
			if l != "" {
				label = l
				break
			}
		}
		out = append(out, ClusterGroup{Members: g.members, Center: g.center, Label: label})
	}
	// 按组大小降序,同大小按首成员 ID 稳定排序
	sort.SliceStable(out, func(i, j int) bool {
		if len(out[i].Members) != len(out[j].Members) {
			return len(out[i].Members) > len(out[j].Members)
		}
		return out[i].Members[0] < out[j].Members[0]
	})
	return out, nil
}

// cosineSim 计算两个等长向量的余弦相似度,值域 [-1,1]。
// 长度不等或为空返回 0。与 aip/intent.CosineSim 同源(实现逐字一致),内联以避免 foundry→aip 依赖。
func cosineSim(a, b []float64) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}
	var dot, normA, normB float64
	for i := range a {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	denom := math.Sqrt(normA) * math.Sqrt(normB)
	if denom == 0 {
		return 0
	}
	return dot / denom
}
