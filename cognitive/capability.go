package cognitive

import "dintal.io/harvest/foundry/businessmap"

// 平台自省能力服务已迁入 foundry/businessmap，本文件仅保留恒等别名与单行委托兼容。

const CapabilityOntologyHealth = businessmap.CapabilityOntologyHealth

type CapabilityService = businessmap.CapabilityService

func NewCapabilityService(snapshot SnapshotProvider, oagClient OAGClient) *CapabilityService {
	return businessmap.NewCapabilityService(snapshot, oagClient)
}
