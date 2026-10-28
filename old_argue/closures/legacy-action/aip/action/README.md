
`dsl2skill.go` 将 ActionDef 的声明、输入投影和输出 schema 渲染为可审计的 LLM 指令；它只生成提示，不执行副作用。

`orchestration_service.go` 是旧的短流程编排兼容服务，负责读取旧
`OrchestrationDef`、草稿和运行记录。它不代表新的业务本体模型：新的长任务
应使用 Journey，动态执行计划由 AIP 运行时生成；这里仅保留已有包和接口的
迁移兼容能力。
