# 本体驱动架构演进方案

## Phase 1: 元数据统一（2-4周）

### 1.1 增强 entities.yaml 的能力元数据

```yaml
entities:
  WorkEvent:
    alias: 工作事件
    # ── 新增：UI 生成提示 ──
    ui:
      icon: "📨"
      primary_display: [event_id, title]
      list_columns: [event_id, title, source_unit, received_at, urgency]
      form_sections:
        - name: 基本信息
          fields: [event_id, title, source_unit]
        - name: 时间信息
          fields: [document_date, received_at, due_at]
      actions: [decompose_to_items, create_routing]
    
    # ── 新增：API 生成提示 ──
    api:
      endpoints:
        - method: GET
          path: /work-events
          operation: list
        - method: POST
          path: /work-events
          operation: create
          requires: [event_id, title]
      permissions:
        read: [analyst, admin]
        write: [admin]
    
    # ── 新增：能力声明 ──
    capabilities:
      - ref: action_decompose_event
        trigger: on_create
        when: event_type in [来文事件, 督查转办]
      - ref: action_create_routing_decision
        trigger: manual
        label: 生成拟办
    
    properties:
      event_id: ...
```

### 1.2 从增强本体生成 UI

**创建 UI 生成器**：

```python
# tools/generate_ui_from_ontology.py

from pathlib import Path
import yaml

def generate_list_view(entity_name, entity_def):
    """从本体生成 Vue 列表组件"""
    ui_hints = entity_def.get('ui', {})
    
    columns = ui_hints.get('list_columns', [])
    actions = ui_hints.get('actions', [])
    
    template = f"""
<template>
  <div class="{entity_name.lower()}-list">
    <a-table 
      :columns="columns"
      :data-source="items"
      :row-key="record => record.{entity_def['identity']['fields'][0]}"
    >
      <template #action="{{record}}">
        {generate_action_buttons(actions)}
      </template>
    </a-table>
  </div>
</template>

<script setup lang="ts">
import {{ ref, onMounted }} from 'vue'
import {{ {entity_name} }} from '@/types/cognitive'

const columns = {generate_columns(columns, entity_def)}
const items = ref<{entity_name}[]>([])

onMounted(async () => {{
  // Auto-generated API call
  items.value = await fetch{entity_name}List()
}})
</script>
"""
    return template

# 遍历所有实体生成组件
for entity_name, entity_def in ontology['entities'].items():
    if 'ui' in entity_def:
        output_path = f"cognitive-app/apps/web-pc/src/features/cognitive/views/generated/{entity_name}ListView.vue"
        with open(output_path, 'w') as f:
            f.write(generate_list_view(entity_name, entity_def))
```

### 1.3 从增强本体生成 API

```go
// cognitive-backend/cognitive/generated/api.go
// Auto-generated from ontology - DO NOT EDIT MANUALLY

package generated

import (
    "github.com/gin-gonic/gin"
)

// RegisterWorkEventAPI registers auto-generated API endpoints
func RegisterWorkEventAPI(r *gin.RouterGroup, store Store) {
    // Generated from entities.WorkEvent.api.endpoints
    r.GET("/work-events", func(c *gin.Context) {
        // Auto-generated list handler
        items, err := store.ListWorkEvents(c.Request.Context())
        if err != nil {
            c.JSON(500, gin.H{"error": err.Error()})
            return
        }
        c.JSON(200, items)
    })
    
    r.POST("/work-events", func(c *gin.Context) {
        // Auto-generated create handler with validation
        var input WorkEventInput
        if err := c.ShouldBindJSON(&input); err != nil {
            c.JSON(400, gin.H{"error": err.Error()})
            return
        }
        
        // Validate required fields from ontology
        if input.EventID == "" || input.Title == "" {
            c.JSON(400, gin.H{"error": "missing required fields"})
            return
        }
        
        item, err := store.CreateWorkEvent(c.Request.Context(), input)
        // ...
    })
}
```

## Phase 2: Skill 注册自动化（1-2月）

### 2.1 统一 actions.yaml 和 capabilities.yaml

```yaml
# 新的统一格式
skills:
  - id: decompose_work_event
    name: 工作事件分解
    description: 将 WorkEvent 分解为多个 WorkItem
    
    # ── 本体关联 ──
    ontology:
      input_entity: WorkEvent
      output_entity: WorkItem
      creates_relation: WORK_EVENT_PRODUCES_ITEM
    
    # ── 实现 ──
    implementation:
      type: mcp_tool
      mcp_server: cognitive
      tool_name: decompose_event
    
    # ── 或者：内置逻辑引擎 ──
    # implementation:
    #   type: logic_engine
    #   rules: [rule_id_1, rule_id_2]
    
    # ── UI 集成 ──
    ui:
      trigger_locations:
        - entity: WorkEvent
          view: detail
          button_label: 分解事项
          button_type: primary
    
    # ── 权限 ──
    permissions:
      execute: [analyst, admin]
```

### 2.2 Skill Runtime 自动注册

```go
// cognitive-backend/cognitive/skill_runtime.go

type SkillRuntime struct {
    skills map[string]*Skill
    ontology *OntologyModel
    mcpClient *MCPClient
}

func (sr *SkillRuntime) LoadFromOntology(skillsPath string) error {
    var skillDefs []SkillDefinition
    // Load skills.yaml
    
    for _, def := range skillDefs {
        skill := &Skill{
            ID: def.ID,
            Name: def.Name,
            InputEntity: def.Ontology.InputEntity,
            OutputEntity: def.Ontology.OutputEntity,
        }
        
        // Auto-register handler based on implementation type
        switch def.Implementation.Type {
        case "mcp_tool":
            skill.Handler = sr.createMCPHandler(def.Implementation)
        case "logic_engine":
            skill.Handler = sr.createLogicHandler(def.Implementation.Rules)
        case "http_webhook":
            skill.Handler = sr.createWebhookHandler(def.Implementation.URL)
        }
        
        sr.skills[def.ID] = skill
    }
    
    return nil
}

// Execute skill with full traceability
func (sr *SkillRuntime) Execute(ctx context.Context, skillID string, input any) (*SkillResult, error) {
    skill := sr.skills[skillID]
    
    // 1. Validate input against ontology
    if err := sr.ontology.Validate(skill.InputEntity, input); err != nil {
        return nil, fmt.Errorf("input validation failed: %w", err)
    }
    
    // 2. Execute handler
    output, err := skill.Handler(ctx, input)
    if err != nil {
        return nil, err
    }
    
    // 3. Validate output
    if err := sr.ontology.Validate(skill.OutputEntity, output); err != nil {
        return nil, fmt.Errorf("output validation failed: %w", err)
    }
    
    // 4. Create provenance record
    sr.recordProvenance(skillID, input, output)
    
    return &SkillResult{Output: output}, nil
}
```

## Phase 3: 深度本体推理（3-6月）

### 3.1 Workflow 自动生成

```python
# 从本体推导 workflow DAG
from rdflib import Graph
from semantica import ContextGraph

g = Graph()
g.parse('ontology.ttl', format='turtle')

# SPARQL 查询：哪些 skill 可以串联？
query = """
PREFIX cognitive: <https://cognitive.ai/ontology/>

SELECT ?skill1 ?skill2
WHERE {
  ?skill1 cognitive:produces ?entity .
  ?skill2 cognitive:consumes ?entity .
}
"""

results = g.query(query)

# 自动构建 workflow
workflow = WorkflowBuilder()
for skill1, skill2 in results:
    workflow.add_edge(skill1, skill2)

workflow.execute(initial_input)
```

### 3.2 逻辑规则用 SHACL

```turtle
# 将 logic.yaml 的条件转为 SHACL
cognitive:WorkEventValidationShape a sh:NodeShape ;
    sh:targetClass cognitive:WorkEvent ;
    sh:property [
        sh:path cognitive:WorkEvent.event_id ;
        sh:minCount 1 ;
        sh:message "event_id is required"@zh
    ] ;
    sh:property [
        sh:path cognitive:WorkEvent.urgency ;
        sh:in ("特急" "急件" "平件") ;
        sh:message "urgency must be one of 特急/急件/平件"@zh
    ] .
```

然后用 Semantica 验证：

```python
from semantica.ontology import validate_ontology

result = validate_ontology(
    data_graph='work_events.ttl',
    shacl_graph='shacl_constraints.ttl'
)

if not result.conforms:
    for violation in result.violations:
        print(f"Violation: {violation.message}")
```

## 收益评估

| 维度 | 当前 | Phase 1 | Phase 2 | Phase 3 |
|------|------|---------|---------|---------|
| 代码行数 | 100% | 80% | 60% | 40% |
| 新实体上线时间 | 2天 | 4小时 | 1小时 | 30分钟 |
| 本体→UI同步 | 手工 | 自动 | 自动 | 自动 |
| Skill 注册 | 手工 | 手工 | 自动 | 自动+推理 |
| 多租户支持 | 困难 | 中等 | 简单 | 简单 |

## 风险控制

### 1. 性能不降级

- 生成的代码保持编译时优化
- 关键路径（如拟办生成）保留手写优化版
- 本体推理只用于非实时场景

### 2. 渐进迁移

- 新功能用本体驱动
- 旧功能逐步重构
- 两种模式共存（手写 + 生成）

### 3. 可观测性

```yaml
# 生成的代码自带 tracing
skill_execution:
  trace_id: abc123
  skill_id: decompose_work_event
  input_entity: WorkEvent#001
  ontology_validation: PASS
  execution_time_ms: 123
  output_entity: [WorkItem#001, WorkItem#002]
  provenance_recorded: true
```

## 实施建议

**本周内**:
1. 给 2-3 个实体添加 `ui` 和 `api` 元数据
2. 写一个简单的 UI 生成器验证可行性
3. 评估生成代码的质量

**本月内**:
4. 完成 Phase 1 的全部实体
5. 前端改为加载生成的组件
6. 测量开发效率提升

**下季度**:
7. 实现 SkillRuntime
8. 迁移 3-5 个能力到新架构
9. 评估是否继续 Phase 3

## 工具链

```bash
# 本体 → 生成物 pipeline
cognitive-backend/
├── tools/
│   ├── ontology_to_semantica.py      # 已有
│   ├── generate_ui_from_ontology.py  # 新增
│   ├── generate_api_from_ontology.py # 新增
│   └── validate_ontology.py          # 新增
└── Makefile
    codegen: ## Generate code from ontology
        python3 tools/generate_ui_from_ontology.py
        python3 tools/generate_api_from_ontology.py
        go generate ./...
```

---

**结论**: 本体驱动是正确方向，但不要"大爆炸"式重构。从增强元数据、自动生成 UI/API 开始，逐步演进到 Skill Runtime，最后才考虑深度推理。

这样既享受本体驱动的收益，又规避了激进重构的风险。
