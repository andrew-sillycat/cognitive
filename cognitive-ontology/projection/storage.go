package projection

// StorageView 生成存储路由视图
func (p *Projector) StorageView(entityType string) *StorageRouterView {
	et, ok := p.ontology.EntityTypes[entityType]
	if !ok {
		return nil
	}
	return &StorageRouterView{
		EntityType:       entityType,
		Primary:          et.Storage.Primary,
		Attachments:      et.Storage.Attachments,
		ConflictStrategy: et.ConflictStrategy,
	}
}
