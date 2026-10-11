package cognitive

import (
	"dintal.io/harvest/aip/recommend"
	"dintal.io/harvest/foundry/businessmap"
	platformcapability "dintal.io/harvest/platform/capability"
)

// AnalysisEngine 已迁入 foundry/businessmap，本文件仅保留恒等别名与旧构造签名兼容。
// 确认仓内外无消费者后随 cognitive 兼容层整体删除。

type AnalysisEngine = businessmap.AnalysisEngine

func NewAnalysisEngine(snapshot SnapshotProvider, oagClient OAGClient) AnalysisEngine {
	return businessmap.NewAnalysisEngine(snapshot, oagClient, newPlatformCapabilityReader(snapshot, oagClient))
}

// NewAnalysisEngineWithTwin 允许注入已配置的 TwinService（含 DataSupply/BindingStore）。
func NewAnalysisEngineWithTwin(twin *TwinService, snapshot SnapshotProvider, oagClient OAGClient) AnalysisEngine {
	return businessmap.NewAnalysisEngineWithTwin(twin, snapshot, oagClient, newPlatformCapabilityReader(snapshot, oagClient))
}

// newPlatformCapabilityReader 装配平台能力读取服务（含 recommend 引擎），
// 保持 cognitive 兼容层的旧行为：platformCapability 由构造器内部创建。
func newPlatformCapabilityReader(snapshot SnapshotProvider, oagClient OAGClient) businessmap.PlatformCapabilityReader {
	return platformcapability.NewPlatformCapabilityService(snapshot, oagClient).WithRecommendEngine(recommend.NewDefaultEngine(nil))
}
