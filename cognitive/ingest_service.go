package cognitive

import (
	"dintal.io/harvest/foundry/factingestion"
)

// IngestService（S0-S5 知识入图流水线编排）已迁入 foundry/factingestion。
// 本文件仅保留恒等别名与单行委托兼容；确认仓内外无消费者后随 cognitive 兼容层整体删除。

type IngestService = factingestion.IngestService

type InboxFile = factingestion.InboxFile

type InboxFilesResponse = factingestion.InboxFilesResponse

type CandidateModel = factingestion.CandidateModel

type ProposeModelsResponse = factingestion.ProposeModelsResponse

type IngestCreateTaskRequest = factingestion.IngestCreateTaskRequest

type IngestRequestError = factingestion.IngestRequestError

type CommitRequest = factingestion.CommitRequest

type CommitResponse = factingestion.CommitResponse

func NewIngestService(snapshot SnapshotProvider, tasks IngestTaskStore, proposals CognitionProposalStore, inboxDir string) *IngestService {
	return factingestion.NewIngestService(snapshot, tasks, proposals, inboxDir)
}
