package modelcheck

import (
	"fmt"

	"dintal.io/ontology/schema"
)

// ValidateMapping 单独体检一条 SourceMapping（建模平台 Mapping API 写回前调用）。
// et 是该 mapping 所属的实体定义（取自当前模型快照），binding 是待写入的草案。
// 永远返回非 nil report；error 级 issue 表示该写回会破坏单对象约束或闭合，应拒绝落库。
func ValidateMapping(ename string, et *schema.EntityTypeDef, binding *schema.SourceMappingDef) *ModelValidationReport {
	return ValidateModelMapping(&schema.OntologyModel{}, ename, et, binding)
}

func ValidateModelMapping(m *schema.OntologyModel, ename string, et *schema.EntityTypeDef, binding *schema.SourceMappingDef) *ModelValidationReport {
	r := &ModelValidationReport{}
	if et == nil {
		r.add(SeverityError, "mapping.entity_unknown", "entity."+ename, "entity_type %q not found in current model", ename)
		r.OK = false
		return r
	}
	if binding == nil {
		r.add(SeverityError, "mapping.nil", "entity."+ename, "mapping is nil")
		r.OK = false
		return r
	}
	// 复用 checkBoundMappings 的单条逻辑：临时把待写 mapping 当作该实体的唯一 bound_source。
	probe := *et
	probe.BoundMappings = []schema.SourceMappingDef{*binding}
	checkBoundMappings(m, ename, &probe, r)
	r.OK = r.Errors == 0
	return r
}

func checkEntities(m *schema.OntologyModel, logicIDs, functionIDs, materialCodes, slotIDs map[string]struct{}, r *ModelValidationReport) {
	for _, ename := range sortedEntityNames(m.EntityTypes) {
		et := m.EntityTypes[ename]
		if err := et.NormalizeObjectFeatures(); err != nil {
			r.add(SeverityError, "entity.feature_vocabulary_conflict", "entity."+ename, "%v", err)
		}
		checkIdentity(ename, &et, r)
		checkCognitiveDomain(ename, &et, r)

		mappingKeys := make(map[string]schema.SourceMappingDef, len(et.BoundMappings))
		for _, bs := range et.BoundMappings {
			mappingKeys[bs.Key] = bs
		}

		checkPropertySupply(ename, &et, logicIDs, functionIDs, mappingKeys, r)
		checkPropertyScope(ename, &et, r)
		checkPropertyAssetSet(ename, &et, r)
		checkPropertySchedule(ename, &et, r)
		checkFederatedFeatures(ename, &et, r)
		checkObjectViewsAndProjections(ename, &et, r)
		checkBoundMappings(m, ename, &et, r)
		checkEntityVerificationExtensions(m, ename, &et, mappingKeys, materialCodes, slotIDs, r)
	}
}

func checkIdentity(ename string, et *schema.EntityTypeDef, r *ModelValidationReport) {
	loc := "entity." + ename
	if len(et.IdentityFields) == 0 {
		r.add(SeverityError, "entity.identity_missing", loc, "identity_fields is required")
		return
	}
	for _, f := range et.IdentityFields {
		if _, ok := et.Properties[f]; !ok {
			r.add(SeverityError, "entity.identity_dangling", loc, "identity field %q not declared in properties", f)
		}
	}
}

func checkCognitiveDomain(ename string, et *schema.EntityTypeDef, r *ModelValidationReport) {
	// cognitive_domain 合法值由行业包 manifest.cognitive_domains 声明，
	// loader 做闭合校验。modelcheck 只检查非空。
	if et.CognitiveDomain == "" {
		return
	}
}

// checkPropertySupply 校验属性来历轴闭合：
//   - derived → descriptor.function_ref 必须命中已声明 FunctionSpec
//   - 旧包的 descriptor.logic_ref 保留兼容，并提示迁移
//   - sourced → descriptor.source_ref 必须命中本实体某 bound_source
//   - relational → descriptor.relates_to 应非空
//   - stateful → descriptor.state_machine_ref 应非空
func checkPropertySupply(ename string, et *schema.EntityTypeDef, logicIDs, functionIDs map[string]struct{}, mappingKeys map[string]schema.SourceMappingDef, r *ModelValidationReport) {
	for pname, pd := range et.Properties {
		loc := fmt.Sprintf("entity.%s.property.%s", ename, pname)
		switch pd.Supply.Kind {
		case "", schema.SupplyDeclared, schema.SupplyNone:
			// declared 无需上游；none 是已知缺口，不报。
		case schema.SupplyDerived:
			functionRef := pd.Supply.Descriptor["function_ref"]
			legacyLogicRef := pd.Supply.Descriptor["logic_ref"]
			switch {
			case functionRef != "":
				if _, ok := functionIDs[functionRef]; !ok {
					r.add(SeverityError, "property.derived_function_dangling", loc, "supply=derived function_ref %q is not a declared FunctionSpec", functionRef)
				}
			case legacyLogicRef != "":
				if _, ok := logicIDs[legacyLogicRef]; !ok {
					r.add(SeverityError, "property.derived_logic_dangling", loc, "legacy supply=derived logic_ref %q is not a declared logic", legacyLogicRef)
				} else {
					r.add(SeverityWarning, "property.derived_logic_ref_deprecated", loc, "supply=derived logic_ref is deprecated; use function_ref")
				}
			default:
				r.add(SeverityWarning, "property.derived_no_function_ref", loc, "supply=derived but descriptor.function_ref is empty")
			}
		case schema.SupplySourced:
			ref := pd.Supply.Descriptor["source_ref"]
			if ref == "" {
				r.add(SeverityWarning, "property.sourced_no_source_ref", loc, "supply=sourced but descriptor.source_ref is empty")
			} else if _, ok := mappingKeys[ref]; !ok {
				r.add(SeverityError, "property.sourced_source_dangling", loc, "supply=sourced source_ref %q not in this entity's bound_mappings", ref)
			}
		case schema.SupplyRelational:
			if pd.Supply.Descriptor["relates_to"] == "" {
				r.add(SeverityWarning, "property.relational_no_relates_to", loc, "supply=relational but descriptor.relates_to is empty")
			}
		case schema.SupplyStateful:
			if pd.Supply.Descriptor["state_machine_ref"] == "" {
				r.add(SeverityWarning, "property.stateful_no_state_machine", loc, "supply=stateful but descriptor.state_machine_ref is empty")
			}
		default:
			r.add(SeverityError, "property.supply_invalid", loc, "supply.kind %q invalid", pd.Supply.Kind)
		}
	}
}

// checkBoundMappings 校验单对象约束 I1/I2 与 field_map/identity_map 闭合。
//
// location 约定：每条 issue 的 location 末段精确定位到 mapping 表单字段，供前端
// 声明式映射编辑器逐项红框高亮（I-007）。形态：
//
//	entity.{E}.bound_source.{key}                       mapping 级（key 缺失时退化为 entity.{E}）
//	entity.{E}.bound_source.{key}.binds_entity          binds_entity 字段
//	entity.{E}.bound_source.{key}.field_map.{src}       field_map 某源字段行
//	entity.{E}.bound_source.{key}.identity_map.{idf}    identity_map 某目标 identity 字段
func checkBoundMappings(m *schema.OntologyModel, ename string, et *schema.EntityTypeDef, r *ModelValidationReport) {
	for _, bs := range et.BoundMappings {
		loc := fmt.Sprintf("entity.%s.bound_source.%s", ename, bs.Key)
		if bs.Key == "" {
			r.add(SeverityError, "mapping.key_missing", "entity."+ename, "bound_source key is required")
		}
		// 单对象约束：binds_entity 必须等于属主实体（空视为默认绑定到属主，合法）。
		if bs.BindsEntity != "" && bs.BindsEntity != ename {
			r.add(SeverityError, "mapping.cross_entity", loc+".binds_entity", "binds_entity %q != owning entity %q (single-object constraint I1/I2)", bs.BindsEntity, ename)
		}
		// field_map 目标必须是属主实体的属性。location 定位到出错的源字段行。
		if err := m.CheckSourceMapping(*et, bs); err != nil {
			found := false
			for src, dst := range bs.FieldMap {
				if _, _, e := m.MappingPath(*et, dst); !bs.GroupsRows() && e != nil {
					r.add(SeverityError, "mapping.field_map_dangling", loc+".field_map."+src, "%v", e)
					found = true
				}
			}
			if !found {
				r.add(SeverityError, "mapping.field_map_conflict", loc+".field_map", "%v", err)
			}
		}
		// identity_map 目标应覆盖 identity_fields。location 定位到未覆盖的 identity 字段。
		mapped := make(map[string]struct{}, len(bs.IdentityMap))
		for _, dst := range bs.IdentityMap {
			mapped[dst] = struct{}{}
		}
		if len(bs.IdentityMap) > 0 {
			for _, idf := range et.IdentityFields {
				if _, ok := mapped[idf]; !ok {
					r.add(SeverityWarning, "mapping.identity_map_gap", loc+".identity_map."+idf, "identity_map does not cover identity field %q", idf)
				}
			}
		}
	}
}

// checkPropertyScope 校验 scope 约束：
//   - scope=type 时: type 必须为 string, carrier=inline, shape=point, supply.kind∈{declared,sourced}
func checkPropertyScope(ename string, et *schema.EntityTypeDef, r *ModelValidationReport) {
	for pname, pd := range et.Properties {
		if pd.Scope == "" || pd.Scope == schema.ScopeInstance {
			continue
		}
		if pd.Scope != schema.ScopeType {
			loc := fmt.Sprintf("entity.%s.property.%s", ename, pname)
			r.add(SeverityError, "property.scope_invalid", loc, "scope %q must be instance or type", pd.Scope)
			continue
		}
		loc := fmt.Sprintf("entity.%s.property.%s", ename, pname)
		if pd.Type != "string" {
			r.add(SeverityError, "property.scope_type_mismatch", loc, "scope=type requires type=string, got %q", pd.Type)
		}
		if pd.Carrier != "" && pd.Carrier != "inline" {
			r.add(SeverityError, "property.scope_carrier_mismatch", loc, "scope=type requires carrier=inline, got %q", pd.Carrier)
		}
		if pd.Shape != "" && pd.Shape != "point" {
			r.add(SeverityError, "property.scope_shape_mismatch", loc, "scope=type requires shape=point, got %q", pd.Shape)
		}
		switch pd.Supply.Kind {
		case schema.SupplyDeclared, schema.SupplySourced, "":
			// OK
		default:
			r.add(SeverityError, "property.scope_supply_mismatch", loc, "scope=type only allows supply.kind=declared/sourced, got %q", pd.Supply.Kind)
		}
	}
}

// checkPropertyAssetSet 校验 type=asset_set 约束：
//   - asset_meta 必填, sub_properties 至少 1 项
//   - carrier=ref, shape=object_ref, scope=instance
//   - asset_meta.media_type 必须合法
//   - sub_properties key 唯一
func checkPropertyAssetSet(ename string, et *schema.EntityTypeDef, r *ModelValidationReport) {
	for pname, pd := range et.Properties {
		if pd.Type != "asset_set" {
			continue
		}
		loc := fmt.Sprintf("entity.%s.property.%s", ename, pname)

		if pd.AssetMeta == nil {
			r.add(SeverityError, "property.asset_set_no_meta", loc, "type=asset_set requires asset_meta")
			continue
		}
		if len(pd.AssetMeta.SubProperties) == 0 {
			r.add(SeverityError, "property.asset_set_no_sub_props", loc, "asset_meta.sub_properties must have at least 1 item")
		}
		if pd.Carrier != "" && pd.Carrier != "ref" {
			r.add(SeverityError, "property.asset_set_carrier", loc, "type=asset_set requires carrier=ref, got %q", pd.Carrier)
		}
		if pd.Shape != "" && pd.Shape != "object_ref" {
			r.add(SeverityError, "property.asset_set_shape", loc, "type=asset_set requires shape=object_ref, got %q", pd.Shape)
		}
		if pd.Scope == schema.ScopeType {
			r.add(SeverityError, "property.asset_set_scope", loc, "type=asset_set only allows scope=instance")
		}
		switch pd.AssetMeta.MediaType {
		case schema.AssetMediaImage, schema.AssetMediaDocument, schema.AssetMediaAudioVideo:
			// OK
		case "":
			r.add(SeverityWarning, "property.asset_meta_no_media_type", loc, "asset_meta.media_type is empty, pipeline routing may fail")
		default:
			r.add(SeverityError, "property.asset_meta_media_invalid", loc, "asset_meta.media_type %q must be image/document/audio_video", pd.AssetMeta.MediaType)
		}
		// sub_properties key 唯一性
		seen := make(map[string]struct{})
		for _, sp := range pd.AssetMeta.SubProperties {
			if sp.Key == "" {
				r.add(SeverityError, "property.asset_sub_prop_no_key", loc, "asset_meta.sub_properties item has empty key")
				continue
			}
			if _, dup := seen[sp.Key]; dup {
				r.add(SeverityError, "property.asset_sub_prop_dup_key", loc, "asset_meta.sub_properties duplicate key %q", sp.Key)
			}
			seen[sp.Key] = struct{}{}
		}
	}
}

// checkPropertySchedule 校验 supply.schedule 约束：
//   - 仅 supply.kind=sourced 时有效
//   - shape=series_ref 时 sync_mode 无意义
func checkPropertySchedule(ename string, et *schema.EntityTypeDef, r *ModelValidationReport) {
	for pname, pd := range et.Properties {
		if pd.Supply.Schedule == nil {
			continue
		}
		loc := fmt.Sprintf("entity.%s.property.%s", ename, pname)
		if pd.Supply.Kind != schema.SupplySourced {
			r.add(SeverityError, "property.schedule_not_sourced", loc, "supply.schedule is only valid when supply.kind=sourced, got %q", pd.Supply.Kind)
		}
		if pd.Shape == "series_ref" && pd.Supply.Schedule.SyncMode != "" {
			r.add(SeverityWarning, "property.schedule_series_sync_mode", loc, "sync_mode is meaningless for shape=series_ref (always append)")
		}
	}
}
