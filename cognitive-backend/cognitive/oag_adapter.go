package cognitive

import (
	"context"

	"dintal.io/ontology/oag"
	"dintal.io/ontology/schema"
)

// ServiceOAGClient 把 ontology *oag.Service 适配为 OAGClient 接口。
// 业务版图所有 L1 取数都走这个适配器，不直连 Registry。
type ServiceOAGClient struct {
	Service *oag.Service
}

func (c ServiceOAGClient) BusinessGraphQuery(ctx context.Context, req oag.QueryRequest) (*oag.OAGQueryResult, error) {
	return c.Service.Query(ctx, req)
}

// StaticSnapshot 把单一 *schema.OntologyModel 适配为 SnapshotProvider。
//
// 生产环境应改注入 ontology runtime.Kernel（支持热重载）；
// demo、test、单进程命令用 StaticSnapshot 已足。
type StaticSnapshot struct {
	Model *schema.OntologyModel
}

func (s StaticSnapshot) CurrentModel() *schema.OntologyModel { return s.Model }
