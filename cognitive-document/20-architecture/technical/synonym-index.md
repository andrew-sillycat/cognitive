---
title: L0 同义词索引 — Aho-Corasick + HashMap
status: Draft
version: v0.1
designed_at: 2026-07-17
last_updated: 2026-07-17
parent: 意图路由与本体术语解析
---

# L0 同义词索引 — Aho-Corasick + HashMap

> 服务对象：意图路由 L0 精确匹配层  
> 代码落点：`intent/synonym_index.go`

## 定位

L0 把同义词精确映射到本体标准 ID，是三层路由的第一层：

- L0：`SynonymIndex`，精确匹配，目标响应小于 1ms。
- L1：`SemanticIndex`，向量模糊匹配。
- L2：`LLM Resolver`，处理剩余的语义歧义。

## 技术约束与选择

约束是 50 万条以内、纯 Go 进程内运行、查询路径不依赖外部服务。参考实现采用 Aho-Corasick 多模自动机加 HashMap：自动机一次扫描得到所有命中 span，再由 HashMap 取得候选标准项，执行最长匹配与优先级消歧。

依赖参考：`github.com/cloudflare/ahocorasick`。依赖属于实现选择，不进入接口契约；替换实现必须保持匹配、刷新和并发读取语义。

```go
type TermKind string

const (
	TermEntity     TermKind = "entity"
	TermInstance   TermKind = "instance"
	TermProperty   TermKind = "property"
	TermRelation   TermKind = "relation"
	TermOperation  TermKind = "operation"
	TermCapability TermKind = "capability"
)

type TermEntry struct {
	Kind        TermKind
	CanonicalID string
	EntityType  string
	Priority    int
}

type SynonymIndex struct {
	terms map[string][]TermEntry
	ac    *ahocorasick.Matcher
	mu    sync.RWMutex
}
```

## 同义词来源

| 来源 | `TermKind` | 可注册表面词 |
|---|---|---|
| EntityType | entity | name、Alias、Semantic.Aliases |
| Property | property | pname、DisplayLabel、Semantic.Alias(es) |
| Relation | relation | Type、Alias |
| Instance | instance | identity_fields 值、props.name |
| Operation | operation | IntentHints.OperationKeys |
| Capability | capability | Name、Alias |

只注册明确维护的别名，不把 description 自动分词后注册为同义词。

## 匹配与消歧

1. AC 扫描得到全部 `{start, end, pattern}`。
2. 按 span 长度降序排序。
3. 去除被更长 span 完全覆盖的短 span。
4. 同一表面词的候选按 priority 降序；并列时返回歧义而非随机取值。
5. 输出包含 span、标准项与索引版本，便于追溯。

## 刷新与并发

| 场景 | 行为 |
|---|---|
| 启动 | 从已发布模型全量构建不可变快照 |
| 本体发布 | 基于新 release 构建新快照，校验后原子替换 |
| 新实例进入 | 写入增量缓冲，不原地修改正在读取的自动机 |
| 累积变更生效 | 后台重编译后切换版本；失败继续服务旧版本 |

读取路径无写锁；构建过程不阻塞现有查询。每次命中记录 `index_version`，以支持问题复现。

## 迁移路径

1. 新旧索引并行，Router 优先查询 `SynonymIndex`。
2. 记录双读差异，验证召回、歧义和时延。
3. 达到门槛后删除旧 `MatchIndex` 的路由权，保留一个版本的回退开关。
4. 回退窗口结束后删除散装 map 与线性扫描实现。
