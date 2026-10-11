package cognitive

import "dintal.io/harvest/foundry/businessmap"

// 场景查询服务已迁入 foundry/businessmap，本文件仅保留恒等别名与单行委托兼容。确认仓内外无消费者后随 cognitive 兼容层整体删除。

type ScenarioService = businessmap.ScenarioService

func NewScenarioService(snapshot SnapshotProvider, oagClient OAGClient) *ScenarioService {
	return businessmap.NewScenarioService(snapshot, oagClient)
}
