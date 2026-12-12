package pipeline

// firstNonEmpty 与 foundry/businessmap/twin.go 的 firstNonEmptyRaw 同源（自 cognitive
// 迁出时分别拷贝，改动需同步）：不做空白裁剪，供文档解析/抽取与外部进程 Provider 取首个非空串。
func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
