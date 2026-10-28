package collector

// FileStatus 文件状态机（4 灯）。
type FileStatus string

const (
	FileQueued  FileStatus = "queued"  // ⚪ 排队/跳过
	FileRunning FileStatus = "running" // 🟡 进行中
	FilePending FileStatus = "pending" // 🟡 待确认（LLM 产候选，待人工）
	FileFailed  FileStatus = "failed"  // 🔴 失败，可重试
	FileDone    FileStatus = "done"    // 🟢 已 profile，写入 Dataset
)

// Light 红绿灯。
type Light string

const (
	LightWhite  Light = "w" // ⚪
	LightYellow Light = "y" // 🟡
	LightRed    Light = "r" // 🔴
	LightGreen  Light = "g" // 🟢
)

// lightOf 单文件状态 → 灯。
func lightOf(s FileStatus) Light {
	switch s {
	case FileRunning, FilePending:
		return LightYellow
	case FileFailed:
		return LightRed
	case FileDone:
		return LightGreen
	default:
		return LightWhite
	}
}

// FileItem 目录中的一个文件。
type FileItem struct {
	ID            string     `json:"id"`
	Name          string     `json:"name"`
	Ext           string     `json:"ext"`
	Status        FileStatus `json:"status"`
	Tags          []Tag      `json:"tags"` // 文件名规则抽取+归一后的标签
	Imp           ImpLevel   `json:"imp"`
	UsageTags     []string   `json:"usage_tags,omitempty"`
	Mtime         string     `json:"mtime,omitempty"`
	ProfiledAt    string     `json:"profiled_at,omitempty"`
	ErrorReason   string     `json:"error_reason,omitempty"`   // failed 时
	DatasetID     string     `json:"dataset_id,omitempty"`     // profile 成功后
	NeedsClassify bool       `json:"needs_classify,omitempty"` // 分类0命中/多命中歧义 → 待确认(P2 LLM/人裁)
	Retry         int        `json:"retry"`
}

// Tag 归一后的分类标签。
type Tag struct {
	Kind       string `json:"kind"`        // domain | dept | filetype | date | docno
	Value      string `json:"value"`       // 归一后的标准词
	Raw        string `json:"raw"`         // 文件名抽到的原始词
	TaxonomyID string `json:"taxonomy_id"` // 命中的术语库节点 ID
}

// CanTransit 校验状态转移合法性（spec §2 转移表）。
func CanTransit(from, to FileStatus) bool {
	switch from {
	case FileQueued:
		return to == FileRunning
	case FileRunning:
		return to == FileDone || to == FilePending || to == FileFailed
	case FilePending:
		return to == FileDone
	case FileFailed:
		return to == FileRunning // 次夜重试
	default:
		return false
	}
}

// worstLight 聚合：最差灯优先（failed > pending/running > queued > done）。
// 一支有 failed 则整支红。
func worstLight(lights []Light) Light {
	rank := map[Light]int{LightRed: 4, LightYellow: 3, LightWhite: 2, LightGreen: 1}
	worst := LightGreen
	for _, l := range lights {
		if rank[l] > rank[worst] {
			worst = l
		}
	}
	return worst
}
