package source

import "context"

// Store 数据来源注册表接口
type Store interface {
	Get(ctx context.Context, id string) (*Source, error)
	List(ctx context.Context, targetEntity string) ([]*Source, error)
	Put(ctx context.Context, s *Source) error
}
