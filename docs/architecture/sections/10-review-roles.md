## 10.7 用户管理与审核角色集成 (Identity & Review Roles)

### 系统边界：谁管什么

```
┌─────────────────────────────────────────────────────────────────┐
│ Keycloak（身份基础设施）                                          │
│   管理：用户账号、密码、SSO、Token 签发                            │
│   存储：Realm Roles、Groups、Organizations、User Attributes       │
│   不关心：业务逻辑、审核规则、数据来源                              │
└────────────────────────┬────────────────────────────────────────┘
                         │ Admin API
                         ▼
┌─────────────────────────────────────────────────────────────────┐
│ de-identity（API 代理层，Spring Boot :12002）                     │
│   职责：封装 Keycloak Admin API，提供平台级用户/组织/分组查询       │
│   已有 API：                                                      │
│     GET /api/v2/user-profile/id/{id}                             │
│     GET /api/v2/user-profile/current                             │
│     GET /api/v2/organizations                                    │
│     GET /api/v2/organizations/{orgId}/members                    │
│   认证方式：machine2machine (client_credentials / password grant) │
│   不关心：审核流程、数据质量、采集逻辑                              │
└────────────────────────┬────────────────────────────────────────┘
                         │ HTTP (内网)
                         ▼
┌─────────────────────────────────────────────────────────────────┐
│ dintal-harvest（审核子系统）                                       │
│   职责：审核队列管理、任务分配、裁决处理、SLA 监控                  │
│   从 de-identity 获取：审核员列表、用户信息                        │
│   从 model_pack 获取：审核规则（什么触发审核、SLA、技能要求）       │
│   不管理：用户账号、角色定义、权限分配                              │
└─────────────────────────────────────────────────────────────────┘
```

**核心原则**：harvest 不管人，只管事。"谁是审核员"问 de-identity，"这条数据该不该审"问模型包。

### Keycloak 中的角色与分组设计

#### Realm Roles（新增）

| Role | 说明 | 授予对象 |
|------|------|---------|
| `ROLE_USER` | 基础用户（已有） | 所有用户 |
| `ROLE_RUNTIME_USER` | 运行时用户（已有） | Agent 使用者 |
| `ROLE_DESIGN_USER` | 设计态用户（已有） | 本体/流程设计者 |
| `ROLE_DATA_OPS` | 数据运营（新增） | 来源配置、任务监控 |
| `ROLE_REVIEWER` | 数据审核员（新增） | 审核裁决权限 |

#### Groups（新增）

```
/harvest-reviewers              ← 审核员总组
    /recall-domain              ← 召回领域审核员
    /price-domain               ← 价格领域审核员
    /policy-domain              ← 政策领域审核员
```

Group 用于**技能匹配**：模型包声明"VehicleRecall 需要 recall-domain 技能"，harvest 从对应 Group 中选人。

#### User Attributes（可选扩展）

| Attribute | 用途 | 示例 |
|-----------|------|------|
| `review_capacity` | 每日审核容量上限 | `50` |
| `review_priority` | 优先分配高优任务 | `high` |

### harvest 与 de-identity 的集成接口

#### harvest 需要调用的 API

| 场景 | 调用方式 | API |
|------|---------|-----|
| 获取审核员列表 | de-identity → Keycloak | `GET /api/v2/groups/{groupId}/members` (需新增) |
| 获取用户信息 | de-identity 已有 | `GET /api/v2/user-profile/id/{id}` |
| 验证当前用户权限 | Gateway JWT 校验 | Token 中的 realm_access.roles |

#### de-identity 需要新增的 API

```java
// OrganizationResource.java 或新建 GroupResource.java
@GetMapping("/api/v2/groups/{groupPath}/members")
@PreAuthorize("hasRole('ROLE_DATA_OPS')")
public ResponseEntity<List<GroupMemberDTO>> getGroupMembers(
    @PathVariable String groupPath
) {
    // 调用 KeycloakAdminService 获取 group 下的用户列表
}
```

#### harvest 侧的 identity client

```python
# src/core/identity_client.py
class IdentityClient:
    """调用 de-identity API 获取用户/审核员信息"""

    def __init__(self, base_url: str, client_id: str, client_secret: str):
        self.base_url = base_url  # http://de-identity:12002 或 gateway:12000
        # machine2machine token 获取（复用 Keycloak password grant）

    def get_reviewers(self, skill_tag: str) -> list[Reviewer]:
        """获取指定技能组的审核员列表"""
        # GET /api/v2/groups/harvest-reviewers/{skill_tag}/members

    def get_user(self, user_id: str) -> UserProfile:
        """获取用户信息"""
        # GET /api/v2/user-profile/id/{user_id}
```

### 审核员分配用户旅程

#### 旅程 1：管理员配置审核员

```
平台管理员
    │
    ├─ 1. 登录 Keycloak Admin Console
    ├─ 2. 创建 Group: /harvest-reviewers/recall-domain
    ├─ 3. 将用户 zhangsan 加入该 Group
    ├─ 4. 给 zhangsan 分配 ROLE_REVIEWER 角色
    └─ 完成：zhangsan 现在是召回领域审核员
```

#### 旅程 2：数据入库触发审核

```
采集管线产出 VehicleRecall 实体 (confidence=0.6, trust=industry)
    │
    ├─ 1. Validator 判定: confidence < min_confidence → quality_state = unverified
    ├─ 2. 审核触发器: 创建 ReviewTask (entity_id, priority=high, sla=2h)
    ├─ 3. 分配器:
    │      ├─ 读取 model_pack review_rules: VehicleRecall → skill_tag: recall-domain
    │      ├─ 调用 identity_client.get_reviewers("recall-domain")
    │      ├─ 返回: [zhangsan, lisi]
    │      └─ 按负载均衡选择: zhangsan (当前任务少)
    ├─ 4. ReviewTask.assignee = zhangsan
    └─ 5. 推送通知（WebSocket / 轮询）
```

#### 旅程 3：审核员执行审核

```
zhangsan 打开审核工作台
    │
    ├─ 1. 前端请求: GET /api/harvest/review/queue?assignee=me
    │      → Gateway 校验 JWT 中有 ROLE_REVIEWER
    │      → harvest 返回待审核列表
    ├─ 2. 查看详情: 原始数据 + AI 建议 + 溯源链 + 冲突对比
    ├─ 3. 操作: 通过 / 拒绝 / 修正值
    │      POST /api/harvest/review/{taskId}/verdict
    │      body: { action: "approve" | "reject" | "correct", corrected_value?: ... }
    ├─ 4. harvest 处理裁决:
    │      ├─ approve → quality_state = verified
    │      ├─ reject  → quality_state = rejected
    │      └─ correct → 更新 props + verified + 写 provenance_mutation
    └─ 5. 记录审核日志 (actor=zhangsan, action, reason, timestamp)
```

### harvest 审核子系统改造清单

| 组件 | 当前状态 | 需要做什么 |
|------|---------|-----------|
| `src/core/identity_client.py` | 不存在 | 新建：封装 de-identity API 调用 |
| `src/review/assignment.py` | 目录结构已有 | 实现：读取 review_rules + 调用 identity_client + 负载均衡 |
| `src/review/queue.py` | 目录结构已有 | 实现：审核队列 CRUD（MySQL 持久） |
| `src/review/verdict.py` | 目录结构已有 | 实现：裁决处理 + 状态流转 + provenance_mutation |
| `src/api/review.py` | 不存在 | 新建：审核工作台 REST API |
| `model_packs/auto_retail/review_rules.yaml` | 不存在 | 新建：按实体类型声明审核策略 |
| de-identity `GroupResource.java` | 不存在 | 新建：Group 成员查询 API |
| Keycloak 配置 | 无 harvest 相关 | 新增：ROLE_REVIEWER + harvest-reviewers Group |

### review_rules.yaml 示例

```yaml
# model_packs/auto_retail/review_rules.yaml
review_rules:
  VehicleRecall:
    auto_verify:
      conditions:
        - trust_level: official
          min_confidence: 0.9
    manual_review:
      skill_tag: recall-domain
      sla_hours: 2
      priority: high

  VehicleTrim:
    auto_verify:
      conditions:
        - trust_level: official
          min_confidence: 0.9
        - trust_level: industry
          min_confidence: 0.95
          cross_validated: true
    manual_review:
      skill_tag: price-domain
      sla_hours: 24
      priority: normal

  SubsidyPolicy:
    auto_verify:
      conditions:
        - trust_level: official
          min_confidence: 0.85
    manual_review:
      skill_tag: policy-domain
      sla_hours: 8
      priority: high
```

### 认证流程

```
审核员浏览器
    │
    ├─ 1. 登录（Keycloak OIDC → 获取 JWT）
    │      JWT payload: { sub: "zhangsan-uuid", realm_access: { roles: ["ROLE_REVIEWER"] } }
    │
    ├─ 2. 请求审核 API
    │      Authorization: Bearer <jwt>
    │      → de-gateway:12000 路由到 harvest
    │
    └─ 3. harvest 校验
           ├─ 验证 JWT 签名（Keycloak 公钥）
           ├─ 检查 roles 包含 ROLE_REVIEWER
           └─ 从 JWT sub 获取 user_id 用于审核日志
```

harvest 不自建认证，复用平台 Keycloak + Gateway 的 JWT 校验链路。

### 不属于本体的理由（设计决策记录）

| 候选方案 | 否决理由 |
|---------|---------|
| 在 ontology 中定义 Reviewer 实体类型 | 审核员不是业务领域知识，是系统运营角色 |
| 在 ontology 中定义 Role 关系 | 角色跨所有 Master 共享，不属于单个模型包 |
| harvest 自建用户表 | 重复建设，与 Keycloak 数据不一致 |
| 在 model_pack 中硬编码审核员 ID | 人员变动频繁，不应写入声明式配置 |

**正确边界**：Keycloak 管"谁是谁"，de-identity 管"怎么查"，model_pack 管"什么规则"，harvest 管"怎么执行"。

