# CognitiveFactory 源码与文档地图

根目录：`/Users/andredw/workspace/cognitive`

## 入口关系

```text
web
  └─ Vite 5175 / hash router / Vue 3
       └─ /api/* proxy → cognitive-server 9902

cmd/cognitive
  └─ Go HTTP server / storage / service wiring
       ├─ cognitive
       └─ ontology

CognitiveFactory
  ├─ Python context/solution/industry assets
  ├─ runtime/data/industries
  └─ docs/tests (历史与行业工程资产)
```

## 前端关键文件

- 路由：`web/src/router/index.ts`
- 布局：`web/src/fde/layout/CognitiveCenterLayout.vue`
- 导航：`web/src/fde/components/CognitiveNav.vue`
- 对话：`web/src/fde/components/FactoryCopilotDrawer.vue`
- 项目：`web/src/fde/views/FactoryProjectsView.vue`
- 工作台：`web/src/fde/views/FactoryWorkbenchView.vue`
- 调研：`web/src/fde/views/ResearchManagementView.vue`
- 资源接入：`web/src/fde/views/DataSourceWorkbenchView.vue`
- 语义地图：`web/src/fde/views/BusinessMapView.vue`
- 资产仓：`web/src/fde/views/EnterpriseOntologyLibraryView.vue`
- 验证：`web/src/fde/views/ValidationCenterView.vue`
- Journey 定义：`web/src/fde/views/JourneyDefinitionCatalogView.vue`
- 定义库：`web/src/fde/views/OntologyDefinitionLibraryView.vue`
- Factory API：`web/src/fde/api/factoryWorkspace.api.ts`
- 调研 API：`web/src/fde/api/research.api.ts`
- 请求封装：`web/src/fde/api/cognitiveFetch.ts`
- 主题：`packages/design-system/src/composables/useTheme.ts`

## 后端关键文件

- 服务装配：`cmd/cognitive/main.go`
- 存储选择：`cmd/cognitive/storage.go`
- 鉴权装配：`cmd/cognitive/auth_wiring.go`
- Workspace handler：`cognitive/handlers_workspace.go`
- Factory 领域服务：`cognitive/factory_*.go`、`cognitive/*factory*.go`
- 资源绑定：`cognitive/*resource*.go`、`cmd/cognitive/business_resource_wiring.go`
- 证据：`cognitive/*evidence*.go`、`cmd/cognitive/evidence_adapter.go`
- Journey：`cognitive/*journey*.go`
- Ontology schema：`ontology/schema/`
- Ontology loader：`ontology/loader/`
- 模型检查：`ontology/modelcheck/`
- 溯源：`ontology/provenance/`
- 存储：`ontology/store/`

## API 领域（以 `factoryWorkspace.api.ts` 为准）

workspace、repository、datasets、sources、cognition、semantic、artifacts、commits、releases、deployments、validate、validation cases、diff、merge、review、evidence、runs、actions、shadow-runs、batch、agents、feedback、tasks、journey、builder、copilot。

API 存在不代表每条路径都有完整前端流程。接手时先以 handler、service 和测试确认真实行为。

## 行业与 Python 工程

- 设计/上下文代码：`CognitiveFactory/cognitive_factory/`、`CognitiveFactory/context_engine/`
- 行业解决方案：`CognitiveFactory/runtime/data/industries/`
- 合同评审示例：`CognitiveFactory/runtime/data/industries/huasheng-contract-review/`
- Python 测试：`CognitiveFactory/tests/`
- Python 依赖与入口：`CognitiveFactory/pyproject.toml`、`CognitiveFactory/README.md`（如文件存在，以实际内容为准）

## 外部/可选组件

- Gitea compose：`CognitiveFactory/deployment/gitea/compose.yml`
- Onto-Model：`tools/onto-model/`，仅为可选建模工具
- Go 工作区：`go.work`
- 构建入口：`Makefile`

