# Action—Logic 关系设计

## 问题
`ActionDef` 当前只有前置条件和效果声明，但没有明确声明执行该动作时必须应用哪些校验、计算和决策规则。这导致：
1. 无法回答"这个 Logic 被哪些 Action 使用"
2. 修改 Logic 时不知道影响哪些 Action
3. 运行时无法自动组装 Action 需要的规则集

## 方案

### Schema 变更

在 `ActionDef` 中增加 `AppliedLogics` 字段：

```go
type ActionDef struct {
    // ... existing fields ...
    
    // AppliedLogics 该动作执行时必须应用的规则列表
    // 区分不同阶段：校验（pre）、计算（during）、决策（during）、验证（post）
    AppliedLogics []AppliedLogicRef `yaml:"applied_logics,omitempty"`
}

// AppliedLogicRef 动作引用规则的声明
type AppliedLogicRef struct {
    LogicID string `yaml:"logic_id"` // 引用 LogicDef.ID
    Stage   string `yaml:"stage"`    // pre_validation/execution/post_validation
    Purpose string `yaml:"purpose,omitempty"` // 人类可读的用途说明
    Required bool  `yaml:"required"` // 是否必须通过（false 表示可降级）
}
```

### Stage 常量

```go
const (
    LogicStagePreValidation  = "pre_validation"  // 执行前校验（前置条件）
    LogicStageExecution      = "execution"       // 执行中计算/决策
    LogicStagePostValidation = "post_validation" // 执行后验证（效果校验）
)
```

### 加载期校验

在 `modelcheck` 包中增加闭合校验：
- 所有 `AppliedLogicRef.LogicID` 必须引用存在的 `LogicDef`
- 不允许循环引用（Action → Logic → Action）

### 反向索引

在运行时 Registry 中维护反向索引：

```go
// LogicUsage 某个 Logic 被哪些 Action 使用
type LogicUsage struct {
    LogicID    string
    UsedByActions []ActionLogicUsage
}

type ActionLogicUsage struct {
    ActionID string
    Stage    string
    Required bool
}
```

## 迁移路径

1. **Schema 增强** - 增加字段，保持向后兼容（optional）
2. **加载器支持** - loader 解析 `applied_logics`，构建反向索引
3. **校验增强** - modelcheck 校验引用闭合
4. **运行时查询** - 提供 API：`GetLogicUsage(logicID) -> []ActionLogicUsage`

## 示例

```yaml
actions:
  - id: route_document
    name: 文件路由
    applied_logics:
      - logic_id: validate_document_completeness
        stage: pre_validation
        purpose: 确保文件必填字段完整
        required: true
      - logic_id: infer_responsible_unit
        stage: execution
        purpose: 推断承办单位
        required: true
      - logic_id: check_routing_result_coverage
        stage: post_validation
        purpose: 验证路由结果覆盖所有必要角色
        required: false
```

## 与现有模型的关系

- `LogicDef.ActionRef` - 原有字段，表示 Logic 触发的 Action（trigger 关系）
- `ActionDef.AppliedLogics` - 新增字段，表示 Action 应用的 Logic（dependency 关系）
- 两者方向相反，语义不同，都需要保留
