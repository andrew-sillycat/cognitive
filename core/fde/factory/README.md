# FDE Factory

项目空间的设计态控制服务：Agent 配置、变更集评审门禁和运行反馈回流。

这些服务只操作 FDE workspace 的项目元数据，不修改企业本体发布快照，也不执行外部 Action。

`source_evidence.go` 管理材料锚点和解析后的证据片段；文档解析契约由 `foundry/pipeline` 提供，候选本体和发布仍由 FDE 变更流程负责。

`builder.go` 和 `copilot.go` 负责 AI 辅助的候选语义生成与项目对话。它们只产生可审查的候选、引用和审计记录，不直接写入已发布本体，也不执行外部业务动作。

`pack_import.go` 把已登记的行业方案包投影为项目草稿和验证案例；它不创建第二套本体存储，导入内容仍须经过项目验证、评审和发布门禁。

`commit.go`、`diff.go` 和 `merge.go` 管理项目语义草稿的提交、对比和三方合并。它们只处理设计态 ChangeSet，不发布运行版本，也不执行外部 Action。

`validation.go` 是项目级质量门禁：检查候选原语结构、来源、关系闭包、运行契约，并按用户选择的数据集或人工案例做只读评测、模拟和 What-if。它只记录验证结果，不调用外部 Action。

`release.go` 负责把经过评审和验证的设计态草稿固化为不可变 Release、语义投影和产物血缘。部署记录只是交给外部 Harness 的绑定信息，不在 Factory 内启动运行时或执行 Action。
