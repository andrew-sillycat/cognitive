# 删除 provider_type 并入 supply.kind 实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 从 dintal-ontology 与 dintal-harvest 彻底删除 `source_binding_def.provider_type`（system/expert），其"由谁供给"的语义由已有的属性级来历轴 `supply.kind`（declared/sourced/derived/…）承载；让福田包恢复加载。

**Architecture:** `provider_type` 是 binding 级的冗余字段，全链路只驱动 UI 标签与同步节奏文案，不参与任何治理。SourceBinding 本身即"被 `supply.kind=sourced` 指向的供给者"，无需再标 system/expert。删除分三层：① ontology 源头层（struct 字段 / 表列 / 元字段 / modelcheck / SQL / loader）真删；② harvest 展示层保留前端 JSON 契约字段但改成中性来源标签，停止读取已删字段；③ 福田包删掉 `provider_type` 行。表列用可重入的 information_schema 探测后 `DROP COLUMN`，沿用今日 lifecycle_state 迁移手法。

**Tech Stack:** Go（纯 Go，modernc 风格），MySQL（modernc/mysql driver），YAML model pack。

---

## 文件结构（改动清单）

**dintal-ontology（源头层，真删）**
- `schema/types.go` — 删 `SourceBindingDef.ProviderType` 字段；删 `ProviderSystem`/`ProviderExpert` 常量
- `schema/meta_registry_defs.go:336,346` — 删 source_binding 元模型里 `provider_type` 字段定义与相关 constraint
- `modelcheck/entity_checks.go:116-130` — 删 `provider_type` 校验分支与 location 注释
- `loader/pack_loader.go:249,299` — 删 loader struct 的 `ProviderType` 与赋值
- `modelpack/installer.go:244-251` — INSERT 去掉 provider_type 列
- `store/mysql/bootstrap.go:61-63` — INSERT 去掉 provider_type 列
- `store/mysql/binding_store.go:27,46,85-89` — 三处 SQL 去列 + scan 去字段
- `store/mysql/schema_store.go:158,167,176` — `SourceBindingDefRow` 去字段 + SQL/scan
- `projection/meta_model.go:240` — `stats.ByCategory[sb.ProviderType]` 改用 supply 维度或删
- `store/mysql/migrate.go` — `source_binding_def` 建表去 provider_type 列；`reconcileLifecycleState` 旁加 `reconcileDropProviderType` 可重入 DROP
- `modelcheck/validate_test.go:112,133,159-168` — 删 provider_invalid 用例，改其他字段触发校验

**dintal-harvest（展示层，保契约改数据源）**
- `cognitive/data_source.go:84,108,190,201-208` — `providerTypeLabel(bs.ProviderType)` → 中性来源标签
- `cognitive/source_supply.go:204,213-218` — `providerOrSystem` 删除/改中性
- `cognitive/entity_workbench.go:396,728-742` — `req.ProviderType` 与 `buildWorkbenchSource` 改中性
- `cognitive/entity_workbench_grouped.go:83,91` — `providerTypeLabel(bs.ProviderType)` → 中性
- `cognitive/projection_entity_workbench.go:97,112,148,308-319` — `projScheduleFromBinding` 去 providerType 参数，仅看 descriptor
- `cognitive/entity_workbench_types.go:171` — `CreateSourceRequest.ProviderType` 标记 deprecated（保留 JSON 兼容，不再透传）
- `cognitive/mapping_test.go` / `source_supply_test.go` / `business_map_test.go` — 删测试里 `ProviderType: schema.ProviderSystem`

**不动**：`cognitive/twin.go:346-383`（其 `ProviderType` 来自 data supply 的 `src.Type`/`src.Category`，与 SourceBindingDef 无关，仅共享 JSON 字段名）；`cognitive/types.go:186` `SourceCoverageView.ProviderType`（前端契约字段，twin 填充，保留）。

**福田包**
- `architecture/50-model-packs/futian-oa-drafting-v0.1/ontology.yaml:43,116` — 删 `provider_type: file`
- `architecture/50-model-packs/futian-oa-drafting-v0.1/ontology/entities-core.yaml:35` — 删 `provider_type: document`

---

## Task 1: ontology schema 删字段与常量

**Files:**
- Modify: `dintal-ontology/schema/types.go:325-338`

- [ ] **Step 1: 删 SourceBindingDef.ProviderType 字段**

`schema/types.go` 中 `SourceBindingDef` 结构体删掉这一行：
```go
	ProviderType string            `yaml:"provider_type" json:"provider_type"` // system/expert
```
结构体变为：
```go
type SourceBindingDef struct {
	Key         string            `yaml:"key" json:"key"`
	BindsEntity string            `yaml:"binds_entity" json:"binds_entity"`
	Descriptor  map[string]string `yaml:"descriptor,omitempty" json:"descriptor,omitempty"`
	FieldMap    map[string]string `yaml:"field_map,omitempty" json:"field_map,omitempty"`
	IdentityMap map[string]string `yaml:"identity_map,omitempty" json:"identity_map,omitempty"`
}
```

- [ ] **Step 2: 删 provider_type 常量块**

删掉：
```go
// provider_type 常量
const (
	ProviderSystem = "system" // 系统源: connector_ref 接运行时 Connector
	ProviderExpert = "expert" // 专家源: 值即经验, 来历是人
)
```

- [ ] **Step 3: 编译确认（预期失败，暴露所有引用点）**

Run: `cd dintal-ontology && go build ./schema/`
Expected: PASS（schema 包内无其他引用）。其余包的失败在后续 task 修复。

- [ ] **Step 4: 提交**

```bash
cd dintal-ontology && git add schema/types.go && git commit -m "refactor(schema): remove SourceBindingDef.provider_type field"
```

---

## Task 2: ontology 元模型与 modelcheck 删 provider_type

**Files:**
- Modify: `dintal-ontology/schema/meta_registry_defs.go:336,346`
- Modify: `dintal-ontology/modelcheck/entity_checks.go:116-130`

- [ ] **Step 1: 删元模型字段定义**

`schema/meta_registry_defs.go` 的 source_binding 元模型 Fields 里删掉：
```go
			{Name: "provider_type", Alias: "供给者类型", Type: "enum", Required: true, Description: "系统源还是专家源", EnumValues: []string{"system", "expert"}},
```
并删掉 constraints 里这一条：
```go
			"provider_type=system 时 descriptor 应包含 connector_ref 接运行时 Connector",
```

- [ ] **Step 2: 删 modelcheck 校验分支**

`modelcheck/entity_checks.go` 的 `checkBoundSources` 里删掉：
```go
		switch bs.ProviderType {
		case "", schema.ProviderSystem, schema.ProviderExpert:
		default:
			r.add(SeverityError, "binding.provider_invalid", loc+".provider_type", "provider_type %q must be system or expert", bs.ProviderType)
		}
```
并删掉函数头注释里这一行 location 说明：
```go
//	entity.{E}.bound_source.{key}.provider_type         provider_type 字段
```

- [ ] **Step 3: 编译**

Run: `cd dintal-ontology && go build ./schema/ ./modelcheck/`
Expected: PASS

- [ ] **Step 4: 提交**

```bash
cd dintal-ontology && git add schema/meta_registry_defs.go modelcheck/entity_checks.go && git commit -m "refactor(modelcheck): drop provider_type meta field and validation"
```

---

## Task 3: ontology loader 与持久化层去列

**Files:**
- Modify: `dintal-ontology/loader/pack_loader.go:249,299`
- Modify: `dintal-ontology/modelpack/installer.go:244-251`
- Modify: `dintal-ontology/store/mysql/bootstrap.go:61-63`
- Modify: `dintal-ontology/store/mysql/binding_store.go:27,46,85-89`
- Modify: `dintal-ontology/store/mysql/schema_store.go:158,167,176`
- Modify: `dintal-ontology/projection/meta_model.go:240`

- [ ] **Step 1: loader 去字段**

`loader/pack_loader.go` 删 struct 字段 `ProviderType string `yaml:"provider_type"``（line ~249），并删赋值 `ProviderType: bs.ProviderType,`（line ~299）。

- [ ] **Step 2: installer INSERT 去列**

`modelpack/installer.go:244-251` 改为：
```go
			_, err := tx.ExecContext(ctx,
				`INSERT INTO source_binding_def (entity_type, binding_key, binds_entity, descriptor, field_map, identity_map, schema_version)
				 VALUES (?,?,?,?,?,?,?)
				 ON DUPLICATE KEY UPDATE
				   binds_entity=VALUES(binds_entity),
				   descriptor=VALUES(descriptor), field_map=VALUES(field_map), identity_map=VALUES(identity_map),
				   schema_version=VALUES(schema_version)`,
				ename, bs.Key, defaultStr(bs.BindsEntity, ename),
				mustJSON(bs.Descriptor), mustJSON(bs.FieldMap), mustJSON(bs.IdentityMap), version,
			)
```

- [ ] **Step 3: bootstrap INSERT 去列**

`store/mysql/bootstrap.go:61-63` 改为：
```go
				`INSERT INTO source_binding_def (entity_type,binding_key,binds_entity,descriptor,field_map,identity_map,schema_version)
				 VALUES (?,?,?,?,?,?,?) ON DUPLICATE KEY UPDATE binds_entity=VALUES(binds_entity),descriptor=VALUES(descriptor),field_map=VALUES(field_map),identity_map=VALUES(identity_map),schema_version=VALUES(schema_version)`,
				name, bs.Key, binds, mustJSON(bs.Descriptor), mustJSON(bs.FieldMap), mustJSON(bs.IdentityMap), m.Version,
```

- [ ] **Step 4: binding_store 三处 SQL + scan 去列**

`store/mysql/binding_store.go`：
- GetBinding (line 27): `"SELECT binding_key,binds_entity,descriptor,field_map,identity_map FROM source_binding_def WHERE entity_type=? AND binding_key=?"`；scan 改 `row.Scan(&b.Key, &b.BindsEntity, &desc, &fm, &im)`
- ListBindings (line 46): `"SELECT binding_key,binds_entity,descriptor,field_map,identity_map FROM source_binding_def WHERE entity_type=? ORDER BY binding_key"`；scan 改 `rows.Scan(&b.Key, &b.BindsEntity, &desc, &fm, &im)`
- UpsertBinding (line 85-89): INSERT 去 provider_type 列与 ON DUPLICATE 子句，参数去 `b.ProviderType`：
```go
		`INSERT INTO source_binding_def (entity_type,binding_key,binds_entity,descriptor,field_map,identity_map,schema_version)
		 VALUES (?,?,?,?,?,?,?)
		 ON DUPLICATE KEY UPDATE binds_entity=VALUES(binds_entity),descriptor=VALUES(descriptor),field_map=VALUES(field_map),identity_map=VALUES(identity_map),schema_version=VALUES(schema_version)`,
		entityType, b.Key, defaultStr(b.BindsEntity, entityType),
		mustJSON(b.Descriptor), mustJSON(b.FieldMap), mustJSON(b.IdentityMap), version,
```

- [ ] **Step 5: schema_store 去字段**

`store/mysql/schema_store.go`：删 `SourceBindingDefRow.ProviderType`（line 158）；SQL（line 167）去 provider_type 列；scan（line 176）改 `rows.Scan(&r.EntityType, &r.BindingKey, &r.BindsEntity, &desc, &fm, &im, &r.SchemaVersion)`。

- [ ] **Step 6: projection 去引用**

`projection/meta_model.go:240` 的 `stats.ByCategory[sb.ProviderType]++` 删除该行（provider 维度已无）。若上下文有依赖 `stats.ByCategory` 的 binding 计数，改为按 `sb.BindsEntity` 或直接移除该统计；确认编译通过即可。

- [ ] **Step 7: 编译全 ontology**

Run: `cd dintal-ontology && go build ./...`
Expected: PASS（测试文件仍会引用旧符号，由 Task 5 修）。

- [ ] **Step 8: 提交**

```bash
cd dintal-ontology && git add loader/ modelpack/installer.go store/mysql/bootstrap.go store/mysql/binding_store.go store/mysql/schema_store.go projection/meta_model.go && git commit -m "refactor(store): drop provider_type from source_binding_def persistence"
```

---

## Task 4: 建表去列 + 可重入 DROP COLUMN 迁移

**Files:**
- Modify: `dintal-ontology/store/mysql/migrate.go:304-318`（建表）
- Modify: `dintal-ontology/store/mysql/migrate.go`（Migrate + 新增 reconcile 函数）

- [ ] **Step 1: 建表语句去列**

`store/mysql/migrate.go` 的 `source_binding_def` CREATE TABLE 删掉：
```go
		provider_type   ENUM('system','expert') NOT NULL,
```

- [ ] **Step 2: 在 Migrate reconcile 段加 DROP**

`Migrate` 函数里，在 `reconcileLifecycleState` 调用之后加：
```go
	if err := reconcileDropProviderType(ctx, db); err != nil {
		return fmt.Errorf("migrate reconcile drop provider_type: %w", err)
	}
```

- [ ] **Step 3: 实现可重入 DROP**

在 migrate.go 加（复用已有 `columnExists`）：
```go
// reconcileDropProviderType 删除已废弃的 source_binding_def.provider_type 列（可重入）。
// 该字段语义并入属性级 supply.kind；历史库自动清理。
func reconcileDropProviderType(ctx context.Context, db *sql.DB) error {
	has, err := columnExists(ctx, db, "source_binding_def", "provider_type")
	if err != nil {
		return err
	}
	if !has {
		return nil
	}
	if _, err := db.ExecContext(ctx, "ALTER TABLE source_binding_def DROP COLUMN provider_type"); err != nil {
		return fmt.Errorf("drop provider_type: %w", err)
	}
	return nil
}
```

- [ ] **Step 4: 编译**

Run: `cd dintal-ontology && go build ./store/mysql/`
Expected: PASS

- [ ] **Step 5: 提交**

```bash
cd dintal-ontology && git add store/mysql/migrate.go && git commit -m "refactor(migrate): drop source_binding_def.provider_type column (reentrant)"
```

---

## Task 5: 修 ontology 测试

**Files:**
- Modify: `dintal-ontology/modelcheck/validate_test.go:112,133,159-168`

- [ ] **Step 1: 删 provider_type 用例字段**

`validate_test.go` 中所有 `ProviderType: schema.ProviderSystem` 字段从 SourceBindingDef 字面量删除（line ~112, ~133）。

- [ ] **Step 2: 删 provider_invalid 断言**

删掉构造 `ProviderType: "bogus"` 的 binding（line ~159）以及断言 `binding.provider_invalid` location 的整段（line ~167-168）。若该测试函数仅为验证 provider_invalid，整函数删除；若混在其他断言里，仅删 provider 相关行。

- [ ] **Step 3: 跑 ontology 全量测试**

Run: `cd dintal-ontology && go vet ./... && go test ./...`
Expected: PASS

- [ ] **Step 4: 提交**

```bash
cd dintal-ontology && git add modelcheck/validate_test.go && git commit -m "test(modelcheck): drop provider_type assertions"
```

---

## Task 6: harvest 展示层改中性来源标签

**Files:**
- Modify: `dintal-harvest/cognitive/data_source.go:84,108,190,201-208`
- Modify: `dintal-harvest/cognitive/source_supply.go:204,213-218`
- Modify: `dintal-harvest/cognitive/entity_workbench.go:396,727-742`
- Modify: `dintal-harvest/cognitive/entity_workbench_grouped.go:83,91`
- Modify: `dintal-harvest/cognitive/projection_entity_workbench.go:97,112,148,307-319`

- [ ] **Step 1: data_source.go — 标签函数中性化**

`providerTypeLabel` 不再依赖 provider 值。SourceBinding 即数据源，统一返回 `"数据源"`：
```go
func providerTypeLabel(_ string) string {
	return "数据源"
}
```
三处调用点 `providerTypeLabel(bs.ProviderType)` / `providerTypeLabel(b.ProviderType)` / `providerTypeLabel(binding.ProviderType)`（line 84,108,190）改为 `providerTypeLabel("")`（保持函数签名最小改动，或直接内联 `"数据源"`）。`DataSourceSummary.ProviderType` / `DataSourceSchema.ProviderType` JSON 字段保留。

- [ ] **Step 2: source_supply.go — 去 providerOrSystem**

line 204 `ProviderType: providerOrSystem(b.ProviderType),` 改为 `ProviderType: "数据源",`；删除 `providerOrSystem` 函数（line 213-218）。

- [ ] **Step 3: entity_workbench.go — CreateSource 与 buildWorkbenchSource**

line 396：删 `ProviderType: firstNonEmpty(req.ProviderType, schema.ProviderSystem),`（SourceBindingDef 已无该字段）。
`buildWorkbenchSource`（line 727-742）改为：
```go
func buildWorkbenchSource(bs schema.SourceBindingDef, et schema.EntityTypeDef) WorkbenchSource {
	identityMapText := buildIdentityMapText(bs.IdentityMap, et.IdentityFields)
	suppliedKnowledge := buildSuppliedKnowledgeText(bs.FieldMap, et)
	schedule := bs.Descriptor["schedule"]
	if schedule == "" {
		schedule = "按需"
	}
	return WorkbenchSource{
		Key:               bs.Key,
		Name:              bs.Key,
		ProviderType:      "数据源",
		IdentityMap:       identityMapText,
		SuppliedKnowledge: suppliedKnowledge,
		Schedule:          schedule,
		PendingConfirm:    false,
	}
}
```
（保留 WorkbenchSource 后续字段不变；若原结构体有更多字段，照原样补齐。）

- [ ] **Step 4: entity_workbench_grouped.go — 中性标签**

line 83,91 `sourceType: providerTypeLabel(bs.ProviderType),` / `providerTypeLabel(b.ProviderType),` 改为 `sourceType: "数据源",`。

- [ ] **Step 5: projection_entity_workbench.go — 去 providerType 参数**

`projScheduleFromBinding` 改签名为只看 descriptor：
```go
// projScheduleFromBinding 从 binding descriptor 推导同步频率描述。
func projScheduleFromBinding(descriptor map[string]string) string {
	if s := descriptor["schedule"]; s != "" {
		return s
	}
	return ""
}
```
三处调用（line 97,112,148）去掉第二参数：`projScheduleFromBinding(bs.Descriptor)` / `projScheduleFromBinding(b.Descriptor)`。

- [ ] **Step 6: 编译 harvest**

Run: `cd dintal-harvest && go build ./cognitive/...`
Expected: PASS（测试文件由 Task 7 修）

- [ ] **Step 7: 提交**

```bash
cd dintal-harvest && git add cognitive/data_source.go cognitive/source_supply.go cognitive/entity_workbench.go cognitive/entity_workbench_grouped.go cognitive/projection_entity_workbench.go && git commit -m "refactor(cognitive): neutral source label, stop reading provider_type"
```

---

## Task 7: 修 harvest 测试并标记 deprecated 请求字段

**Files:**
- Modify: `dintal-harvest/cognitive/mapping_test.go:75,94,111,123`
- Modify: `dintal-harvest/cognitive/source_supply_test.go:49,73,140`
- Modify: `dintal-harvest/cognitive/business_map_test.go:20,21`
- Modify: `dintal-harvest/cognitive/entity_workbench_types.go:171`

- [ ] **Step 1: 删测试里 ProviderType 字段**

上述三个测试文件中所有 `ProviderType: schema.ProviderSystem,`（作为 `schema.SourceBindingDef` 字面量字段）删除。注意保留同字面量的其他字段（Key/BindsEntity/Descriptor 等）。

- [ ] **Step 2: 标记请求字段 deprecated**

`entity_workbench_types.go:171` `CreateSourceRequest.ProviderType` 加注释（保留 JSON 兼容，不再透传到 binding）：
```go
	// Deprecated: provider_type 已废弃，由属性级 supply.kind 承载；保留仅为前端 JSON 兼容，后端忽略。
	ProviderType string            `json:"provider_type,omitempty"`
```

- [ ] **Step 3: 跑 harvest 全量构建与测试**

Run: `cd dintal-harvest && go vet ./cognitive/... && go test ./cognitive/...`
Expected: PASS

- [ ] **Step 4: 提交**

```bash
cd dintal-harvest && git add cognitive/mapping_test.go cognitive/source_supply_test.go cognitive/business_map_test.go cognitive/entity_workbench_types.go && git commit -m "test(cognitive): drop provider_type; mark request field deprecated"
```

---

## Task 8: 福田包删 provider_type

**Files:**
- Modify: `架构文档真实路径/50-model-packs/futian-oa-drafting-v0.1/ontology.yaml:43,116`
- Modify: `架构文档真实路径/50-model-packs/futian-oa-drafting-v0.1/ontology/entities-core.yaml:35`

> 真实路径（避开 symlink）：`/Users/andredw/workspace/dintal-document/architecture/50-model-packs/futian-oa-drafting-v0.1`

- [ ] **Step 1: 删三处 provider_type 行**

- `ontology.yaml` 第 43 行 `        provider_type: file` 删除
- `ontology.yaml` 第 116 行 `        provider_type: file` 删除
- `ontology/entities-core.yaml` 第 35 行 `        provider_type: document` 删除

每处删除后，确认其所在 `bound_sources` 条目仍保留 `key` / `binds_entity` / `descriptor` / `field_map` / `identity_map`。来文"由谁供给"已由对应属性的 `supply: {kind: sourced, source: 输入来文}` 承载，无需在 binding 上再标。

- [ ] **Step 2: dry-run 加载校验**

```bash
cd dintal-ontology && REAL=/Users/andredw/workspace/dintal-document/architecture/50-model-packs/futian-oa-drafting-v0.1
go run ./cmd/ontologyctl pack seed --dry-run --dsn "ontology:ontology@tcp(127.0.0.1:3306)/dintal-ontology?parseTime=true" "$REAL"
```
Expected: `✓ (dry-run) would load seed data ... entities: 16  relations: 16`，无 provider 报错。

---

## Task 9: 端到端验证（迁移 + 重灌 + 福田包加载）

**Files:** 无（运行验证）

- [ ] **Step 1: 触发迁移 DROP COLUMN**

重启任一连库入口即跑 Migrate。先确认列被删：
```bash
cd dintal-harvest && lsof -nP -iTCP:9902 -sTCP:LISTEN -t | xargs -r kill; sleep 2
HARVEST_LISTEN_ADDR=":9902" go run ./cmd/cognitive-server > /tmp/cs.log 2>&1 &
sleep 12
mysql -h127.0.0.1 -uontology -pontology dintal-ontology -e "SHOW COLUMNS FROM source_binding_def LIKE 'provider_type';"
```
Expected: 空结果（列已删）。

- [ ] **Step 2: 重灌福田 seed**

```bash
cd dintal-ontology && REAL=/Users/andredw/workspace/dintal-document/architecture/50-model-packs/futian-oa-drafting-v0.1
go run ./cmd/ontologyctl pack seed --dsn "ontology:ontology@tcp(127.0.0.1:3306)/dintal-ontology?parseTime=true" "$REAL"
```
Expected: `✓ loaded seed data ... entities: 16  relations: 16`

- [ ] **Step 3: 切福田包重启 cognitive-server**

```bash
cd dintal-harvest && lsof -nP -iTCP:9902 -sTCP:LISTEN -t | xargs -r kill; sleep 2
HARVEST_LISTEN_ADDR=":9902" HARVEST_MODEL_PACK="/Users/andredw/workspace/dintal-document/architecture/50-model-packs/futian-oa-drafting-v0.1" go run ./cmd/cognitive-server > /tmp/cs.log 2>&1 &
sleep 13; cat /tmp/cs.log; lsof -nP -iTCP:9902 -sTCP:LISTEN && echo LISTENING
```
Expected: 日志含 `业务版图工作台: ... model_pack=futian_oa@0.1`，端口 LISTENING，无 `provider_type` / `Data truncated` 报错。

- [ ] **Step 4: API 抽查数据源不再暴露 provider 语义**

```bash
curl -s http://localhost:9902/api/... # 数据供给/数据源列表端点，确认 provider_type 字段值为 "数据源" 中性标签，不再有 system/expert
```
Expected: JSON 仍有 `provider_type` 字段（前端契约保留），值为 `"数据源"`。

- [ ] **Step 5: 更新 evidence**

在 `architecture/40-task-packs/active/cognitive-center/` 相关 evidence 或新建 `provider-type-removal-evidence.md`，记录：实现文件、迁移命令、`SHOW COLUMNS` 证明列已删、福田包加载日志、API 抽查结果，以及 **Backend gap**：前端 JSON 契约字段 `provider_type` 现为中性占位，后续应与 Web 协调跨栈下线该字段。

---

## Self-Review 备注

- **Spec 覆盖**：源头删除（struct/常量/元模型/校验/SQL/loader/表列）→ Task 1-5；展示层保契约改数据源 → Task 6-7；福田包 → Task 8；端到端 → Task 9。全覆盖。
- **类型一致**：`providerTypeLabel` 全程保留单参数签名（传 `""`）以最小化调用点改动；`projScheduleFromBinding` 统一去掉第二参数，三处调用同步改。
- **不动项已显式列出**：`twin.go` 与 `SourceCoverageView`（数据来源不同，仅共享 JSON 名）。
- **风险**：`projection/meta_model.go:240` 的 `ByCategory[ProviderType]` 若有下游消费者，需在 Task 3 Step 6 确认；当前判断为统计展示，删除安全。
