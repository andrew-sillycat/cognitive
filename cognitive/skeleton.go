package cognitive

import "dintal.io/harvest/foundry/businessmap"

// 骨架视图服务已迁入 foundry/businessmap，本文件仅保留恒等别名与单行委托兼容。

type SkeletonService = businessmap.SkeletonService

func NewSkeletonService(snapshot SnapshotProvider, oagClient OAGClient) *SkeletonService {
	return businessmap.NewSkeletonService(snapshot, oagClient)
}
