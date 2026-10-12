package cognitive

import "dintal.io/harvest/foundry/businessmap"

// 业务孪生总览已迁入 foundry/businessmap，本文件仅保留恒等别名与单行委托兼容。确认仓内外无消费者后随 cognitive 兼容层整体删除。

type TwinNode = businessmap.TwinNode

type TwinEdge = businessmap.TwinEdge

type TwinDomainStat = businessmap.TwinDomainStat

type TwinGraph = businessmap.TwinGraph

type TwinService = businessmap.TwinService

func NewTwinService(snapshot SnapshotProvider, oagClient OAGClient) *TwinService {
	return businessmap.NewTwinService(snapshot, oagClient)
}
