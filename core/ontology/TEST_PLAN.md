# Cognitive Ontology 验证

## 一、测试边界

在本目录运行模块测试。需要 Go、CGO、Rust、C 编译器、Docker、`supabase/postgres:17.6.1.136` 镜像及 [CypherLite 源码](README.md)。业务验收使用临时数据库，不传入线上连接地址。`industry` 和 `localpack` 构建标签使用工作区外部资料，不属于发布包自测。

## 二、源码验证

```sh
export GOWORK=off
go mod tidy -diff
bash scripts/cypherlite/with-native.sh -- go vet ./...
bash scripts/cypherlite/with-native.sh -- go test -count=1 ./...
```

下文保留早期测试设计样例。测试覆盖范围以当前可执行测试为准。独立消费者见第五节。

## 三、缺失的单元测试清单

每个 package 的测试策略：

### `schema/` — YAML 序列化/反序列化

```go
// schema/types_test.go
func TestRoundTrip(t *testing.T) {
    model := OntologyModel{
        Version: "1.0", Domain: "test",
        EntityTypes: map[string]EntityTypeDef{
            "TestEntity": {
                IdentityFields: []string{"id"},
                Properties: map[string]PropertyDef{
                    "id":   {Type: "string", Required: true},
                    "year": {Type: "integer", Validation: &ValidationDef{Min: floatPtr(2000), Max: floatPtr(2030)}},
                },
            },
        },
    }
    // 序列化 → 反序列化 → 断言相等
}
```

### `loader/` — YAML 加载 + 校验

```go
// loader/loader_test.go
func TestLoadYAML_Success(t *testing.T) {
    // 用 os.WriteFile 写临时 YAML → LoadYAML → 断言
}

func TestLoadYAML_MissingIdentityField(t *testing.T) {
    // identity_field 指向不存在的 property → 期望 error
}

func TestLoadYAML_EmptyEntityTypes(t *testing.T) {
    // at least one entity_type is required → 期望 error
}
```

### `validation/` — 属性校验引擎

```go
// validation/engine_test.go
func TestValidateEntity_Required(t *testing.T)
func TestValidateEntity_Range(t *testing.T)
func TestValidateEntity_Enum(t *testing.T)   // enum 目前未实现但 schema 有定义
func TestValidateEntity_TypeMatch(t *testing.T)  // float vs int vs string

// validation/convert_test.go
func TestToFloat64(t *testing.T)  // 覆盖 int/int64/float32/float64/invalid
```

### `projection/` — 视图投影

```go
// projection/projector_test.go
func TestSchedulerView(t *testing.T) {
    // entity type 不存在 → nil
    // entity type 存在 → 正确提取 sources + freshness
}
func TestValidatorView(t *testing.T) {
    // 正确收集 required fields + validation rules
}
func TestStorageView(t *testing.T) {
    // 正确提取 storage routing + conflict_strategy
}
```

### `registry/` — 身份计算 + 内容哈希

```go
// registry/identity_test.go
func TestComputeEntityID_SameInputsSameOutput(t *testing.T)      // 幂等性
func TestComputeEntityID_DifferentOrderSameKey(t *testing.T)     // map 无序但 hash 应一致
func TestComputeEntityID_DifferentInputsDifferentOutput(t *testing.T)
func TestComputeContentHash(t *testing.T)                         // SHA-256 确定性
```

### `internal/memstore/` — 内存实现测试（最关键，因为被集成测试使用）

```go
// internal/memstore/registry_test.go
func TestRegistryStore_CRUD(t *testing.T)
func TestRegistryStore_FindByIdentity(t *testing.T)
func TestRegistryStore_Query_ByQualityState(t *testing.T)
func TestRegistryStore_Query_ByEntityType(t *testing.T)
func TestRegistryStore_Query_Pagination(t *testing.T)            // offset/limit（当前未实现）

// internal/memstore/provenance_test.go
func TestProvenanceStore_RecordAndRetrieve(t *testing.T)
func TestProvenanceStore_ListMutations(t *testing.T)
func TestProvenanceStore_ConcurrentRecord(t *testing.T)          // 竞态检测
```

### `quality/` — 状态机转移

```go
// quality/state_test.go
func TestCanTransition(t *testing.T) {
    // unverified → verified: true
    // verified → unverified: true
    // unverified → rejected: true
    // rejected → verified: false    // 当前白名单未包含，应验证被拦截
}
```

### `conflict/` — 仲裁策略

```go
// conflict/latest_wins_test.go
func TestLatestWins_Resolve(t *testing.T) {
    // incoming 应直接覆盖 existing
}
// conflict/highest_trust_test.go（当前与 latest_wins 相同，Phase 2 扩展）
```

### `provenance/` — Tracker 接口契约

无需独立测试（纯接口，无实现），验证由 memstore 实现覆盖即可。

---

## 四、扩展集成测试

现有 `TestFullLoop` 是 Happy Path。需要补充 **失败路径 + 边界条件**：

```go
// integration_test.go 追加：

func TestInvalidYAML(t *testing.T) {
    // loader.LoadYAML 不存在的文件 → error
    // loader.Parse 损坏的 YAML → error
}

func TestValidationFailures(t *testing.T) {
    // 缺少 required field → !Passed
    // year > 2030 → !Passed
    // enum 值不在列表 → !Passed
}

func TestEntityIdentityCollision(t *testing.T) {
    // 相同 identity fields → 相同 entityID
    // 同 ID Put 两次 → 后一次覆盖（验证幂等写入）
}

func TestProvenanceChain(t *testing.T) {
    // 同 entity 有多个 provenance 记录
    // mutation 按 provenanceID 正确分组
}

func TestQualityStateTransition_Invalid(t *testing.T) {
    // unverified → approved（不存在此状态）应报错
}
```

---

## 五、验证独立发布的 Go 模块

在空目录中执行以下命令。测试使用独立的模块缓存，要求 Docker 已启动且本机有 `supabase/postgres:17.6.1.136` 镜像。设置 `CYPHERLITE_SRC` 后再运行原生图测试。

```bash
export GOWORK=off
export GOMODCACHE="$(mktemp -d)"
go mod init example.com/ontology-consumer
module=github.com/andrew-sillycat/cognitive/core/ontology
go get "$module@v0.2.0"
go mod download
go mod verify
go list -m -f '{{.Path}} {{.Version}} {{.Sum}} {{if .Replace}}REPLACED{{end}}' "$module"
dir="$(go list -m -f '{{.Dir}}' "$module")"
bash "$dir/scripts/cypherlite/with-native.sh" -- go test -mod=mod -count=1 -v \
  -run '^Test(SnapshotObjectSet|GuaranteeContract|NativeTextAndReopen)$' \
  "$module/query" "$module/oag" "$module/store/cypherlite"
go mod verify
```

`TestSnapshotObjectSet/sqlite` 仅需本地文件，`TestSnapshotObjectSet/supabase` 使用独立容器。两者使用相同断言，覆盖授权快照、213 个分组、缺失值、分页、精确整数过滤、抵消及溢出。工作台另以相同三案核对两种账本的 OAG、原生图、逐笔证据、权限及 Word 报告。

预期版本为 `v0.2.0`，校验值非空且没有 `REPLACED` 标记。仓库使用 `core/ontology/v0.2.0` 标签，使用方只写版本号。发布新版本时使用新标签，保留旧版本校验值。

## 六、缺失的关键测试点

以下功能在当前代码中有接口/结构定义，但**没有实现也缺少测试**，需要特别关注：

| 功能点 | 当前状态 | 验证建议 |
|--------|---------|---------|
| `projection.StorageView` 中的 `Attachments` | 有路由定义，但无业务逻辑 | 写测试前先确定附件存取语义 |
| `query.Querier` 接口 | 仅定义，无实现 | 在 `internal/memstore` 或 ClickHouse adapter 中实现后再测 |
| `EntityFilter.Offset/Limit` | `RegistryStore.Query` 忽略分页 | 补充分页逻辑 + 测试 |
| `source.Source` | 仅类型定义，无加载逻辑 | 属于 dintal-harvest 的 SourceRegistrationManager，不在本模块范围内 |
| `enum` 校验 | `schema.ValidationDef` 有定义，但 `validation.engine.go` 未处理 `Pattern` | 先补实现再补测试 |
| `pattern` 校验（regex） | 同上 | 同上 |

---

## 七、快速复制粘贴的测试模板

对于每个 package，标准测试结构：

```go
package xxx   // 不写 xxx_test，因为需要测试 unexported（如 loader 的 validate）
              // 或写 xxx_test + 通过 exported 函数间接测

import "testing"

func TestXxx_HappyPath(t *testing.T) {
    // arrange
    // act
    // assert
}

func TestXxx_ErrorCases(t *testing.T) {
    // 边界条件、非法输入、空值
}
```

如果希望测试未导出函数（如 `loader.validate`），package 名应为 `loader_test` 时用 `export_test.go` 做桥接文件暴露私有函数。

---

## 八、验证执行优先级

**P0（本周）**：
1. `registry/identity_test.go` — entityID 和 contentHash 是下游所有存储/查询的基础，必须验证幂等性
2. `validation/engine_test.go` — 校验引擎错误会直接影响入库数据质量

**P1（下周）**：
3. `internal/memstore/*_test.go` — 集成测试依赖的内存 store 需要单独验证并发安全
4. `loader/loader_test.go` — YAML 加载是本体模型的入口

**P2**：
5. `quality/state_test.go`、`conflict/latest_wins_test.go` — 规则简单，但状态机错误影响审核流程
6. `projection/projector_test.go` — 纯数据转换，容易通过表驱动测试覆盖

---

以上方案中，最优先启动的是 **registry/identity_test.go + validation/engine_test.go**，因为它们是当前 `TestFullLoop` 隐式依赖但未独立验证的基石。