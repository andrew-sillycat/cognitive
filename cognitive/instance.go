package cognitive

import "dintal.io/harvest/foundry/instances"

// 实例视图服务已迁入 foundry/instances，本文件仅保留恒等别名与单行委托兼容。确认仓内外无消费者后随 cognitive 兼容层整体删除。

type InstanceService = instances.InstanceService

func NewInstanceService(snapshot SnapshotProvider, oagClient OAGClient) *InstanceService {
	return instances.NewInstanceService(snapshot, oagClient)
}
