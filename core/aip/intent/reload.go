package intent

import (
	"context"
	"log"

	"github.com/andrew-sillycat/cognitive/core/ontology/runtime"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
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

	// 同步刷新持久化缓存:本体变更后,把内存全量向量写回 cache(按新 model.Version)。
	// 这是"修改同步刷新"的落点 — 缓存与最新本体保持一致。
	if si.cache != nil && newModel.Version != "" {
		items := si.ExportItems()
		if err := si.cache.PutVectors(context.Background(), newModel.Version, items); err != nil {
			log.Printf("semantic: reload cache sync failed: %v", err)
		} else {
			log.Printf("semantic: reload cache synced (version=%s, items=%d)", newModel.Version, len(items))
		}
	}
}
