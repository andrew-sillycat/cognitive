package cognitive

import "context"

// 同义词独立模型（2026-06-30）：从 SourceTerm 拆出，完全独立一张表。
//
// 为什么独立而非外键引用 SourceTerm：
//   标准词和别名是"同一个概念的不同写法"，不是两个对象。拆两张表+外键等于把一个
//   概念硬拆再连；且归一治理不做，外键关系没有业务支撑，纯属多余连结。
//   故 Synonym 完全独立：自己存"标准词 + 它的所有写法"，不引用 SourceTerm。
//   代价是标准词名在两表冗余，但标准词名极少改，换来完全解耦、查询不 join、独立演进。
//
// 边界：
//   - SourceTerm 管"词的释义/责任单位/备注"（知识属性）
//   - Synonym 管"这个词有哪些写法、归到哪个标准写法"（语言属性，采集器归一用）
//   - 两者各管各，不连

// Synonym 同义词组 — 一个标准词 + 它的别名写法。完全独立，不引用 SourceTerm。
type Synonym struct {
	ID       string   `json:"id"`
	Term     string   `json:"term"`               // 标准词（代表写法）
	Aliases  []string `json:"aliases"`            // 别名/其他写法（归一用）
	Category string   `json:"category,omitempty"` // 分类路径，与 SourceTerm 同形（冗余但解耦）
	Note     string   `json:"note,omitempty"`     // 备注（可选）
}

// SynonymStore 同义词仓储。独立于 SourceTermStore。
type SynonymStore interface {
	List(ctx context.Context) ([]Synonym, error)
	GetByID(ctx context.Context, id string) (*Synonym, error)
	Lookup(ctx context.Context, alias string) (*Synonym, bool, error) // 别名或标准词命中 → 所属同义词组
	Save(ctx context.Context, s *Synonym) error                       // upsert
	Delete(ctx context.Context, id string) error
}
