package intent

import (
	"dintal.io/ontology/runtime"
	"dintal.io/ontology/schema"
)

// RegisterReloadHook 注册本体热加载回调 — 本体变更时重建索引
func RegisterReloadHook(kernel *runtime.Kernel, router *Router) {
	kernel.OnReload(func(old, new *runtime.Snapshot) {
		// L0: 重建同义词索引
		newSynonym := BuildSynonymIndex(new.Model)
		newSynonym.CompileIfDirty()
		router.Synonym = newSynonym

		// L2: 增量更新向量
		rebuildSemanticVectors(router.Semantic, old.Model, new.Model)
	})
}

func rebuildSemanticVectors(si *SemanticIndex, oldModel, newModel *schema.OntologyModel) {
	if si == nil || si.encoder == nil {
		return
	}

	for name, td := range newModel.EntityTypes {
		oldTD, existed := oldModel.EntityTypes[name]
		if !existed || oldTD.Description != td.Description || oldTD.Alias != td.Alias {
			text := name + " " + td.Alias + " " + td.Description + " " + td.NLDefinition
			if vec, err := si.encoder.Encode(text); err == nil {
				si.UpdateEntity(name, text, vec)
			}
		}
	}

	for _, rel := range newModel.Relations {
		text := rel.Type + " " + rel.Alias + " " + rel.Description
		if vec, err := si.encoder.Encode(text); err == nil {
			si.UpdateRelation(rel.Type, vec)
		}
	}
}
