package collector

import (
	"context"
	"errors"
)

// 未配置占位：OBS 列桶 / blob 取文件未接入时用。
// 路由存在、但 profile 明确报错（fail-closed，不静默假装成功）。OBS connector 到位后替换。

// ErrNotConfigured 标记依赖未接入。
var ErrNotConfigured = errors.New("collector: 依赖未配置（待接 OBS connector / blob store）")

type unconfiguredLister struct{}

// NewUnconfiguredLister 返回一个报错的 FileLister（OBS 未接入）。
func NewUnconfiguredLister() FileLister { return unconfiguredLister{} }

func (unconfiguredLister) List(context.Context, string, string) ([]RawFile, error) {
	return nil, ErrNotConfigured
}

type unconfiguredParser struct{}

// NewUnconfiguredParser 返回一个报错的 StructuredParser（blob 取文件未接入）。
func NewUnconfiguredParser() StructuredParser { return unconfiguredParser{} }

func (unconfiguredParser) Parse(context.Context, RawFile) (ProfileResult, error) {
	return ProfileResult{}, ErrNotConfigured
}
