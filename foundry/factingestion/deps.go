package factingestion

import (
	"dintal.io/harvest/foundry/entityworkbench"
	"dintal.io/harvest/foundry/snapshot"
)

// 跨包依赖别名（deps.go 模式，与 entityworkbench 一致）：显式 fact-ingestion 编排
// 所依赖的 snapshot 与 entityworkbench 类型面。foundry/pipeline 的存储契约与 DTO 在
// 各文件中以 pipeline.X 显式引用，不在此再别名。

type SnapshotProvider = snapshot.Provider

type CognitionProposalStore = entityworkbench.CognitionProposalStore

type CognitionProposal = entityworkbench.CognitionProposal
