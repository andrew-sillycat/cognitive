# 本体权限与不可篡改治理

## 核心原则

权限语义可以建模在本体中，但本体不是信任根。应分开三层：

```text
TBox       定义 Permission、Role、AuthorityFunction、Scope 等语义
ABox       保存具体的角色声明、职责事实、有效期和证据
Policy     定义在当前主体、对象、阶段和条件下是否允许动作
Governance  决定谁能修改、谁能批准、哪个版本可以被运行时加载
```

因此“权限在本体上”表示权限可被查询、证明和审计；不表示任何能写数据库的人都
自动拥有发布权。

## 变更链

所有本体或职责变更都走不可变变更集，不允许直接编辑生产版本：

```text
OntologyChangeSet
  ↓ 作者身份与权限检查
  ↓ schema / relation / evidence / regression 校验
  ↓ 第二人或审批组批准
  ↓ CognitiveFactory 生成新 ReasoningPackage
  ↓ 签名并登记 parent_package_digest
  ↓ 运行时只加载已批准的 artifact_digest
```

同一个 ID 的语义修改必须产生新 revision；删除采用 tombstone/deprecated，而不是
物理删除。发布包要记录：

```text
package_id
package_revision
parent_package_digest
artifact_digest
policy_digest
validation_digest
test_digest
signer
approvers
created_at
```

## 最少需要的防护

1. **源代码与知识库**：版本库分支保护、提交签名、禁止直接修改 release 分支。
2. **职责分离**：作者、审核者、发布者至少逻辑分离；生产发布不能由同一身份单独完成。
3. **构建完整性**：canonical serialization + SHA-256 digest；生产环境进一步使用
   签名和密钥轮换/撤销。摘要只能发现篡改，不能替代授权。
4. **运行时只读**：Runtime 使用只读的已发布包；Agent、Harness 和普通业务账号没有
   ontology write tool。
5. **执行侧复核**：Action Gateway 在每次写操作前重新检查 artifact、actor、scope、
   effective_at、evidence 和 approval，不能只相信模型或上游提案。
6. **追加式审计**：记录 change、approval、release、load、decision、action 和 outcome；
   检测到摘要或签名不匹配时 fail closed，并切回上一个已批准版本。

## SQLite 的位置

SQLite 可以保存本地本体版本、ABox、权限事实和审计索引，但数据库文件本身不是信任根。
生产部署至少要做到：

- 控制面拥有写权限，推理 Runtime 只读挂载发布包；
- release manifest 与 artifact 签名存放在独立的受保护位置；
- sqlite-vec 只参与候选召回，不能写入或决定权限事实；
- 高风险场景使用外部密钥管理、文件权限和备份校验，避免“拿到 SQLite 文件即可改权”。

## 对 Harness 的限制

Harness 只能调用 `context_get`、`reasoning_run`、`reasoning_explain` 和
`action_propose` 等受控接口。它不能：

- 上传或替换 TBox/ABox 发布文件；
- 修改 `RoleClaim`、`AuthorityFunction` 或 Policy；
- 自报 actor、tenant 或 approval 状态；
- 把 sqlite-vec 的相似结果当成授权依据。

如果攻击者已经取得生产主机 root 或签名私钥，单靠本体和 Python 代码无法阻止篡改；此时
需要密钥隔离、签名撤销、部署审计和主机安全。架构目标是让普通账号、Agent、Harness
或被污染的输入无法直接改变有效权限，并且任何变更都能被检测、拒绝和回滚。
