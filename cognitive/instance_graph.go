package cognitive

import "dintal.io/harvest/foundry/instances"

// 实例图服务已迁入 foundry/instances，本文件仅保留恒等别名与单行委托兼容。确认仓内外无消费者后随 cognitive 兼容层整体删除。

type InstanceGraphRequest = instances.InstanceGraphRequest

type InstanceGraphResponse = instances.InstanceGraphResponse

type RelationFilter = instances.RelationFilter

type GraphNode = instances.GraphNode

type GraphNodeProp = instances.GraphNodeProp

type GraphNodeRelation = instances.GraphNodeRelation

type GraphLink = instances.GraphLink

type GraphDomain = instances.GraphDomain

type InstanceGraphService = instances.InstanceGraphService

func NewInstanceGraphService(snapshot SnapshotProvider, oag OAGClient, store MappingStore) *InstanceGraphService {
	return instances.NewInstanceGraphService(snapshot, oag, store)
}
