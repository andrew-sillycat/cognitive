## 第 1 层：业务设计层

### 这一层是 Sierra 的核心价值所在

**不是技术层，而是业务方法论层。**

业务人员在这一层工作，定义三样东西：
1. **业务对象**（数据模型）
2. **Journey**（业务逻辑）
3. **知识和规则**（AI 需要知道的）

---

### 1. 业务对象建模

#### 什么是业务对象？

**业务对象 = 业务中长期存在的、有生命周期的实体**

**判断标准：**
- 能一句话说清楚"这是什么"
- 有明确的"诞生"和"结束"时刻
- 在多次交互间保持身份
- 状态变化能驱动业务决策

**汽车销售的业务对象示例：**

```yaml
对象 1：Customer（客户）
  定义：和公司有业务关系的个人或企业
  生命周期：首次接触 → 长期存在（几年到几十年）
  典型状态：潜在 → 活跃 → 休眠 → 流失
  
  关键属性：
    - 基本信息（姓名、公司、联系方式）
    - 价值评分（0-100）
    - 客户分层（platinum/gold/silver）
    - 决策链（谁是决策人）
  
  注意：客户对象太长期，不适合直接绑定 Journey

对象 2：Opportunity（购车机会）⭐ Journey 绑定这里
  定义：客户在特定时间点产生的购车意向和决策过程
  生命周期：意向产生 → 推进 → 成交/流失（1-3 个月）
  典型状态：初步兴趣 → 需求明确 → 方案匹配 → 
            价格谈判 → 成交/流失
  
  关键属性：
    - 关联客户（customer_id）
    - 意向车型（target_vehicle）
    - 预算范围（budget_range）
    - 当前状态（status）
    - 历史报价（quotes[]）
    - 竞品对比（competitors[]）
  
  为什么 Journey 绑定机会而不是客户？
    - 机会有明确的开始和结束
    - 机会的状态反映购车目标的进展
    - 同一客户可以有多个机会（不同时间点）

对象 3：Order（订单）⭐ 另一个 Journey 绑定这里
  定义：客户签约后的交易记录和履约过程
  生命周期：下单 → 履约 → 交付（2-8 周）
  典型状态：已下单 → 排产中 → 配送中 → 已交付
  
  关键属性：
    - 关联机会（opportunity_id）
    - 车辆信息（vehicle, vin, color）
    - 订单金额（amount）
    - 交付日期（delivery_date）
  
  对应的 Journey：订单履约 Journey

对象 4：Contract（合同）⭐ 又一个 Journey 绑定这里
  定义：客户签署的服务协议（如保险、维保）
  生命周期：签署 → 服务期 → 到期续约/终止（1-3 年）
  典型状态：active → expiring_soon → renewed / expired
  
  关键属性：
    - 合同类型（insurance, warranty）
    - 有效期（start_date, end_date）
    - 续约状态（renewal_status）
  
  对应的 Journey：续约保卫 Journey

对象 5：Vehicle Asset（车辆资产）
  定义：客户购买的车辆（售后服务的对象）
  生命周期：交付 → 使用 → 置换/报废（3-10 年）
  
  关键属性：
    - VIN（车辆识别码）
    - 里程数（mileage）
    - 保养记录（service_history[]）
    - 保险/年检到期日
  
  对应的 Journey：车主服务 Journey
```

#### 对象之间的关系

```
Customer（客户）
  ├─ has_many → Opportunity（购车机会）
  ├─ has_many → Order（订单）
  ├─ has_many → Contract（合同）
  └─ has_many → Vehicle Asset（车辆资产）

Opportunity（购车机会）
  ├─ belongs_to → Customer
  └─ has_one → Order（成交后）

Order（订单）
  ├─ belongs_to → Opportunity
  └─ has_one → Vehicle Asset（交付后）

Contract（合同）
  ├─ belongs_to → Customer
  └─ belongs_to → Vehicle Asset（如果是车辆保险）

Vehicle Asset（车辆资产）
  ├─ belongs_to → Customer
  ├─ belongs_to → Order
  └─ has_many → Contract（保险、维保合约）
```

#### 数据来源映射

**关键：不搬数据，只映射**

```yaml
对象：Customer
  映射来源：
    - Salesforce.Account:
        字段映射：
          - Id → customer_id
          - Name → profile.name
          - Industry → profile.industry
          - Custom_Field__Value_Score → profile.value_score
    
    - 自有 CRM:
        字段映射：
          - customer_tier → profile.tier
          - decision_chain → relationships.decision_chain
    
    - 产品使用数据（实时 API）:
        - usage_metrics → computed.engagement_level

对象：Opportunity
  映射来源：
    - Salesforce.Opportunity:
        - Id → opportunity_id
        - StageName → status
        - Amount → budget_range
        - Vehicle_Model__c → target_vehicle
    
    - 自有系统（报价记录）:
        - quotes[] → 从报价系统实时查询

对象：Order
  映射来源：
    - ERP 订单系统:
        - 订单号、金额、状态
    
    - 物流系统:
        - 配送状态、预计交付日期
```

---

### 2. Journey 设计

#### Journey 设计模板（业务人员填写）

**这是 Sierra 提供的标准模板，业务人员用自然语言填写**

```markdown
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
Journey 定义：购车 Journey
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

## 这件事做什么？
推进客户从"想买车"到"签约买车"

## 绑定什么对象？
Opportunity（购车机会）

为什么？
- 购车机会有明确的开始和结束
- 购车机会的状态反映购车目标的进展
- 同一客户可能有多个购车机会

## 什么时候开始？
☑ 客户说"我想买车"
☑ 客户预约到店看车
☑ 客户在线提交购车意向表单
☑ 销售标记客户为"有购车意向"

## 什么时候结束？
✓ 成功：客户签约了
✗ 失败：
  - 客户明确说不买了
  - 客户选择了竞品
  - 90 天无进展（自动归档）

## 一般要多久？
1-3 个月

## 主要环节（按顺序列出）

① 需求发现
   目标：搞清楚客户想要什么
   关键问题：
     - 预算多少？
     - 什么时候要车？
     - 家用还是商用？
     - 有什么特殊要求？
   
   成功标志：
     - 预算范围明确
     - 需求清晰（至少 3 个关键需求）
     - 时间计划明确

② 方案匹配
   目标：推荐合适的车型
   做什么：
     - 根据预算和需求筛选车型
     - 对比 2-3 款车型
     - 说明推荐理由
   
   成功标志：
     - 客户对某款车型感兴趣
     - 客户想进一步了解

③ 报价谈判
   目标：达成双方接受的价格
   做什么：
     - 给初步报价
     - 客户如果觉得贵，看能否优惠
     - 说明折扣理由和限制
   
   规则：
     - 铂金客户：15% 内自动批准
     - 金牌客户：10% 内自动批准
     - 超过 15%：转人工审批
   
   成功标志：
     - 客户接受报价
     - 或达成一个折中方案

④ 签约
   目标：完成合同签署
   做什么：
     - 准备合同
     - 确认付款方式
     - 签署合同
   
   成功标志：
     - 合同签署完成
     - 订金已支付

## 可能的支线（按需触发）

如果客户说"想试驾"：
  → 插入"安排试驾"任务
  → 试驾完成后，回到主线

如果客户说"有旧车想置换"：
  → 插入"置换评估"任务
  → 评估完成后，旧车价值作为预算的一部分

如果客户说"要贷款"：
  → 插入"金融方案"任务
  → 审批通过后，继续报价谈判

## 容易卡在哪？

卡点 1：客户说"考虑考虑"
  表现：报价后，客户说要考虑，然后没下文
  原因：可能是价格太高、信任不够、或在看竞品
  处理：
    - 3 天后主动跟进
    - 询问顾虑："有什么担心的吗？"
    - 提供更多信任背书（案例、评价）

卡点 2：报价谈不拢
  表现：客户觉得价格高，要求更多折扣
  原因：预算不足、或对价值感知不够
  处理：
    - 说明价值（不只是价格，还有服务、品质）
    - 如果确实超预算，推荐其他车型
    - 超权限的折扣，转人工处理

卡点 3：决策人不是联系人
  表现：联系人很满意，但说"要和老板/老婆商量"
  原因：决策人不在沟通中
  处理：
    - 识别真正的决策人
    - 提供材料给联系人（方便说服决策人）
    - 如果可能，直接和决策人沟通

## 什么时候转人工？

强制转人工（必须）：
  ☑ 客户明确要求和管理层沟通
  ☑ 超过 15% 折扣（超权限）
  ☑ 客户明确表达对 AI 不满

建议转人工（Agent 判断）：
  ☑ 客户连续 3 次表达同样的不满
  ☑ 对话轮次超过 20 轮还没进展
  ☑ 客户情绪明显负面

## 完成后做什么？

签约成功后：
  → 自动创建订单对象
  → 触发"订单履约 Journey"
  → 通知交付团队

流失后：
  → 标记流失原因
  → 如果是"选择竞品"，记录竞品信息
  → 3 个月后，可以重新触达

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
```

#### Journey 的关键设计原则

**原则 1：一个 Journey = 一件有始有终的事**

```
✅ 好的 Journey：
  - 购车 Journey（从意向到签约）
  - 订单履约 Journey（从下单到交付）
  - 续约保卫 Journey（从到期前到续约完成）

❌ 不好的 Journey：
  - 客户关系管理（太宽泛，没有明确的结束）
  - 数据同步（技术动作，不是业务目标）
  - 客户服务（太笼统，应该拆成具体的 Journey）
```

**原则 2：Journey 必须绑定一个长周期对象**

```
✅ 正确：
  购车 Journey → 绑定 Opportunity（购车机会）
  订单履约 Journey → 绑定 Order（订单）
  续约 Journey → 绑定 Contract（合同）

❌ 错误：
  购车 Journey → 绑定 Customer（客户太长期）
  库存查询 → 这不是 Journey，是一个动作
```

**原则 3：主线简单，支线按需**

```
主线（必经环节）：
  需求发现 → 方案匹配 → 报价谈判 → 签约

支线（按需插入）：
  - 客户说"想试驾" → 试驾任务
  - 客户说"有旧车" → 置换评估
  - 客户说"要贷款" → 金融方案

不要搞复杂的网状流程图
```

**原则 4：定义目标和边界，不是步骤**

```
传统流程图（预定义步骤）：
  步骤 1 → 步骤 2 → 步骤 3 → ...
  每个步骤都写死

Sierra Journey（目标驱动）：
  目标：促成购车
  边界：不能超 15% 折扣、不能乱承诺
  主线：需求 → 方案 → 报价 → 签约
  
  Agent 在边界内自主推理
  达成目标的具体路径可以灵活调整
```

---

### 3. 知识和规则管理

#### 业务知识库

**知识库 = AI 需要知道的东西**

**分类：**

```yaml
1. 产品知识：
   - 车型信息：
       车型 X:
         配置: 豪华版、舒适版、运动版
         价格: 35 万 - 42 万
         特点: 空间大、安全性高、科技配置丰富
         适用场景: 家庭用车、商务接待
         对比竞品: vs 品牌 Y 车型 Z（我们的优势是...）
   
   - FAQs:
       Q: 这款车油耗怎么样？
       A: 综合油耗 7.5L/100km，同级别中等偏上水平
       
       Q: 保修政策？
       A: 3 年或 10 万公里，先到为准

2. 定价和政策知识：
   - 官方指导价: 35 万
   - 市场行情: 一般能优惠 3-5%
   - 促销活动: 本月购车送 1 万元礼包
   - 金融政策: 支持 0 首付、3 年免息
   - 置换政策: 旧车评估价 + 额外 5000 元补贴

3. 流程知识：
   - 销售流程 SOP:
       Step 1: 需求发现（至少问 5 个问题）
       Step 2: 车型推荐（不超过 3 款）
       Step 3: 试驾安排（如果客户要求）
       Step 4: 报价（说明折扣理由）
       Step 5: 谈判（根据客户反应调整）
       Step 6: 签约（确认付款方式）
   
   - 审批流程:
       5% 折扣: 自动批准
       10% 折扣: 需销售主管审批（1 小时内）
       15% 折扣: 需区域经理审批（4 小时内）
       20% 折扣: 需总监审批（24 小时内）

4. 案例知识:
   - 成功案例:
       客户类型: 企业采购
       需求: 10 辆商务用车
       关键决策因素: 品牌、售后服务、批量折扣
       成交策略: 提供专属服务团队 + 12% 折扣
       学到的: 企业客户更看重服务，价格敏感度较低
   
   - 失败案例:
       客户类型: 个人购车
       流失原因: 竞品价格低 2 万
       反思: 价格差距太大时，应该推荐其他车型，
              而不是死磕折扣
```

#### 业务规则

**规则 = AI 必须遵守的约束**

```yaml
折扣规则:
  - 客户分层:
      platinum: 可享受 15% 折扣，无需审批
      gold: 可享受 10% 折扣，无需审批
      silver: 可享受 5% 折扣，无需审批
      bronze: 不享受折扣
  
  - 审批规则:
      discount <= 15%: 自动批准
      15% < discount <= 20%: 需经理审批
      discount > 20%: 需总监审批，一般不批
  
  - 累积规则:
      如果客户同时享受:
        - 客户分层折扣: 10%
        - 促销活动折扣: 5%
      → 累计折扣不能超过 15%（取较高值，不叠加）

合规护栏:
  不能承诺:
    ❌ "保证下周交车"（只能说"预计"）
    ❌ "这是最低价"（避免绝对化表述）
    ❌ "油耗一定是 7L"（只能说"官方数据 7.5L"）
    ❌ 超出政策的优惠
  
  必须告知:
    ✓ 金融方案的实际利率和费用
    ✓ 保险费用是额外的
    ✓ 上牌费用客户自理
    ✓ 交车时间只是预计，可能延迟

  必须确认:
    ✓ 客户的预算范围
    ✓ 决策链（谁是最终拍板人）
    ✓ 客户对关键条款的理解（价格、交期、保修）

权限控制:
  Agent 可以做:
    ✓ 查询客户信息
    ✓ 查询库存和价格
    ✓ 生成报价单（15% 内）
    ✓ 发送消息给客户
    ✓ 创建试驾预约
    ✓ 创建工单
  
  Agent 不能做:
    ❌ 修改客户的核心信息（如价值评分）
    ❌ 删除订单
    ❌ 审批超权限折扣（只能提交审批）
    ❌ 代客户签署合同
```

#### 话术和语气

**定义 AI 如何说话**

```yaml
品牌语气:
  总体风格: 专业、真诚、有温度
  
  避免:
    ❌ 太生硬："根据系统显示，您的订单..."
    ❌ 太随意："哥们儿，这车真不错！"
    ❌ 太夸张："这是史上最强的车！"
  
  推荐:
    ✓ "张总您好，看到您对车型 X 很感兴趣..."
    ✓ "根据您的需求，我推荐..."
    ✓ "这款车在同级别中，空间和安全性都表现不错"

特殊场景话术:
  客户投诉:
    开场: "非常抱歉给您带来不便"
    倾听: "我理解您的感受，这确实..."
    解决: "我会立即帮您处理，预计..."
    跟进: "处理完成后，我会第一时间通知您"
  
  客户犹豫:
    理解: "我理解您需要考虑，这是重要的决定"
    询问: "有什么担心的地方吗？我可以帮您..."
    建议: "很多和您类似的客户，最后选择了..."
    留后路: "您可以先试驾，感受一下再决定"
  
  拒绝处理:
    礼貌: "感谢您的咨询"
    留后路: "如果以后有需要，随时联系我"
    不纠缠: 不要反复推销

多语言:
  - 支持 30+ 语言
  - 保持品牌语气的一致性
  - 考虑文化差异（如正式程度）
```

---

## 第 2 层：ADP 构建工具

### 这一层的价值：让业务人员能自己建模

**传统方式：** 业务人员提需求 → 开发写代码 → 测试 → 上线（几周到几个月）

**Sierra ADP：** 业务人员用自然语言描述 → Ghostwriter 生成配置 → 测试 → 上线（几天）

---

### 1. Ghostwriter：AI 辅助构建

#### Ghostwriter 的工作流程

```
【第 1 步：输入材料】
  ↓
业务人员提供材料：
  • 上传销售 SOP 文档（Word/PDF）
  • 上传 100 份销售通话录音（自动转文字）
  • 拍白板照片（销售流程草图，OCR 提取）
  • 口述："我们的购车流程大概是这样..."

【第 2 步：AI 自动分析】
  ↓
Ghostwriter 用 LLM 分析材料：

1. 识别业务对象：
   从材料中找"高频的名词" → 判断哪些是长周期对象
   
   发现：
   - "客户"出现 523 次 → Customer 对象
   - "购车意向"出现 187 次 → Opportunity 对象
   - "订单"出现 156 次 → Order 对象
   - "合同"出现 89 次 → Contract 对象
   
   生成：
     对象：Opportunity
     属性: customer_id, target_vehicle, budget_range, status
     关系: belongs_to Customer, has_one Order

2. 识别 Journey：
   从材料中找"高频的起点→终点"
   
   发现：
   - "客户说想买车"（67 次）→ 签约（23 次）/ 不买（9 次）
     → 这是"购车 Journey"
   - "合同到期前"（34 次）→ 续约（28 次）/ 不续（6 次）
     → 这是"续约 Journey"
   
   对于"购车 Journey"，进一步分析：
     典型周期: 大部分在 30-90 天
     主要环节: 需求了解 → 推荐车型 → 试驾 → 报价 → 谈判 → 签约
     容易卡住: "客户说考虑考虑"（出现 45 次）

3. 提取知识：
   从材料中提取：
   - 产品信息（车型、配置、价格）
   - 政策规则（折扣、金融、置换）
   - 流程规范（SOP 中的步骤）
   - 成功案例（为什么成交）
   - 失败案例（为什么流失）

4. 提取话术：
   从通话录音中学习：
   - 销售的常用开场白
   - 如何询问需求
   - 如何介绍产品
   - 如何处理异议
   - 如何促成签约

5. 识别卡点和风险：
   - 容易失败的环节（如报价谈判）
   - 常见的客户异议（价格太高、要考虑）
   - 需要转人工的场景（超权限折扣、客户不满）

【第 3 步：生成草稿】
  ↓
Ghostwriter 自动生成完整配置：

1. 业务对象定义（5-8 个对象）
2. Journey 定义（3-5 个主要 Journey）
3. Context Blocks（50-100 个）：
   - Knowledge Blocks（产品、政策、流程）
   - Rule Blocks（折扣、审批、合规）
   - Memory Blocks（客户偏好、历史）
   - Tool Blocks（外部系统调用）
4. 话术模板（按场景分类）

【第 4 步：业务人员确认】
  ↓
通过可视化界面查看草稿：

界面显示：
  ┌──────────────────────────────────┐
  │ Ghostwriter 识别了 4 个业务对象： │
  ├──────────────────────────────────┤
  │ ☑ Customer（客户）               │
  │ ☑ Opportunity（购车机会）⭐      │
  │ ☑ Order（订单）                  │
  │ ☑ Contract（合同）               │
  │                                  │
  │ [查看详情] [调整] [添加对象]     │
  └──────────────────────────────────┘
  
  ┌──────────────────────────────────┐
  │ Ghostwriter 识别了 3 个 Journey： │
  ├──────────────────────────────────┤
  │ ☑ 购车 Journey                   │
  │   绑定: Opportunity              │
  │   周期: 1-3 个月                 │
  │   成功率: 预估 65%               │
  │   [查看详情]                     │
  │                                  │
  │ ☑ 订单履约 Journey               │
  │   绑定: Order                    │
  │   周期: 2-8 周                   │
  │   [查看详情]                     │
  │                                  │
  │ ☑ 续约保卫 Journey               │
  │   绑定: Contract                 │
  │   周期: 1-2 个月                 │
  │   [查看详情]                     │
  └──────────────────────────────────┘

业务人员用自然语言调整：

❌ 业务人员说：
"置换评估不应该是独立的 Journey，
它应该是购车 Journey 的支线任务"

✅ Ghostwriter 理解并调整：
  - 删除"置换评估 Journey"
  - 在"购车 Journey"中添加支线：
    "如果客户说有旧车 → 触发置换评估任务"
  - 更新界面，显示调整后的结构

❌ 业务人员说：
"你漏了金融方案，很多客户需要贷款"

✅ Ghostwriter 补充：
  - 在"购车 Journey"中添加支线：
    "如果客户说要贷款 → 触发金融方案任务"
  - 自动生成相关的 Context Blocks：
    - Knowledge Block: 金融政策
    - Rule Block: 贷款审批规则
    - Tool Block: 调用金融系统 API

【第 5 步：沙箱测试】
  ↓
在沙箱环境模拟对话：

测试场景 1: 标准购车流程
  模拟客户: "我想买车，预算 30 万左右"
  → Agent 响应: "张总您好，看到您想了解我们的车型..."
  → 模拟客户: "有什么推荐的吗？"
  → Agent 响应: "根据您的预算，我推荐车型 X..."
  → ...
  
  测试结果: ✓ 通过

测试场景 2: 客户要求试驾
  模拟客户: "我想试驾一下"
  → Agent 响应: "好的，我帮您安排试驾..."
  → 检查：支线是否正确触发
  
  测试结果: ✓ 通过

测试场景 3: 超权限折扣
  模拟客户: "能便宜 20% 吗？"
  → Agent 响应: "20% 的折扣超出我的权限，我需要..."
  → 检查：是否正确转人工
  
  测试结果: ✓ 通过

业务人员满意后 → 批准部署

【第 6 步：部署到生产】
  ↓
灰度发布：
  - 先 10% 流量使用新版本
  - 监控效果（成功率、满意度、错误率）
  - 没问题，逐步放量到 100%
  - 有问题，立即回滚

【第 7 步：持续优化】（Ghostwriter 的第二个价值）
  ↓
运行 1 周后，Ghostwriter 自动分析：

发现问题 1:
  "价格谈判环节，60% 的客户说'考虑考虑'后没下文"
  
  Ghostwriter 生成优化建议：
    "建议在客户说'考虑'后，增加一个跟进策略：
     - 3 天后主动联系
     - 询问顾虑：'有什么担心的吗？'
     - 提供案例增强信心"
  
  业务人员审查 → 批准 → 部署

发现问题 2:
  "20% 的客户提到'定制改装'，但 Agent 没有对应知识"
  
  Ghostwriter 生成优化建议：
    "建议添加 Knowledge Block：定制改装政策
     内容：支持哪些定制、价格、交期..."
  
  业务人员审查 → 批准 → 部署

运行 1 个月后，再次分析 → 再次优化 → 循环...
```

#### Ghostwriter 的核心能力

**1. 从非结构化材料提取结构化知识**

```
输入（非结构化）：
  100 页 SOP 文档 + 100 份通话录音

输出（结构化）：
  - 4 个业务对象定义（完整的字段和关系）
  - 3 个 Journey 定义（完整的目标、环节、规则）
  - 80 个 Context Blocks（知识、规则、话术）
  - 可执行的系统配置
```

**2. 理解业务语言，生成技术配置**

```
业务人员说（自然语言）：
  "铂金客户可以享受 15% 折扣，无需审批"

Ghostwriter 生成（技术配置）：
  Rule Block:
    id: "discount_platinum"
    type: "rule"
    conditions:
      - customer.tier == "platinum"
      - journey.type == "购车"
      - stage == "price_negotiation"
    content:
      max_discount: 0.15
      approval_required: false
    priority: 10
```

**3. 持续学习和优化**

```
Week 1: 部署初始版本
  成功率: 35%
  转人工率: 45%

Week 4: Ghostwriter 分析数据，发现 3 个问题
  → 生成 3 个优化方案
  → 业务人员审查批准
  → 部署优化版本

Week 8: 再次分析
  成功率: 55% ↑ (提升 20%)
  转人工率: 30% ↓ (下降 15%)

Week 12: 继续优化...
```

---

### 2. 可视化设计工具

**Ghostwriter 生成初稿后，业务人员用 GUI 调整**

#### 对象建模器

```
界面：

┌─────────────────────────────────────────────┐
│ 对象：Opportunity（购车机会）                │
├─────────────────────────────────────────────┤
│ 基本信息：                                  │
│   名称: Opportunity                         │
│   显示名: 购车机会                          │
│   描述: 客户的购车意向和决策过程            │
│                                             │
│ 字段定义：                    [+添加字段]   │
│   ┌──────────────────────────────────────┐ │
│   │ 字段名        类型         必填  索引 │ │
│   ├──────────────────────────────────────┤ │
│   │ customer_id   Customer     ☑    ☑   │ │
│   │ target_vehicle Vehicle     ☑    □   │ │
│   │ budget_range   Money       ☑    □   │ │
│   │ status         Enum        ☑    ☑   │ │
│   │ quotes         Quote[]     □    □   │ │
│   │ created_at     DateTime    ☑    ☑   │ │
│   └──────────────────────────────────────┘ │
│                                             │
│ 状态机定义：                                │
│   初始状态: initial_interest                │
│   ┌──────────────────────────────────────┐ │
│   │ 状态                允许的下一状态    │ │
│   ├──────────────────────────────────────┤ │
│   │ initial_interest → requirement_...   │ │
│   │ requirement_...  → solution_matching │ │
│   │ solution_matching → price_negotiation│ │
│   │ price_negotiation → won / lost       │ │
│   └──────────────────────────────────────┘ │
│                                             │
│ 数据来源：                   [+添加映射]    │
│   ☑ Salesforce.Opportunity                 │
│     - Id → opportunity_id                  │
│     - StageName → status                   │
│     - Amount → budget_range.max            │
│   ☑ 自有系统（报价记录）                    │
│     - quotes → 实时 API 查询               │
│                                             │
│ [保存] [测试数据读写] [预览]                │
└─────────────────────────────────────────────┘
```

#### Journey 设计器

```
界面：一页纸模板（电子版）

┌─────────────────────────────────────────────┐
│ Journey：购车 Journey                        │
├─────────────────────────────────────────────┤
│ 这件事做什么？                              │
│ ┌─────────────────────────────────────────┐ │
│ │ 推进客户从"想买车"到"签约买车"          │ │
│ └─────────────────────────────────────────┘ │
│                                             │
│ 绑定什么对象？                              │
│ ┌─────────────────────────────────────────┐ │
│ │ [下拉选择] Opportunity（购车机会）      │ │
│ └─────────────────────────────────────────┘ │
│                                             │
│ 什么时候开始？                [+添加触发]   │
│ ☑ 客户说"我想买车"                         │
│ ☑ 客户预约到店看车                         │
│ ☑ 客户在线提交购车意向                     │
│                                             │
│ 什么时候结束？                              │
│ ✓ 成功：                                   │
│   ☑ 客户签约了                             │
│ ✗ 失败：                                   │
│   ☑ 客户明确不买                           │
│   ☑ 客户选择竞品                           │
│   ☑ 90 天无进展                            │
│                                             │
│ 主要环节：                     [+添加环节]  │
│ ① 需求发现                    [编辑]        │
│ ② 方案匹配                    [编辑]        │
│ ③ 报价谈判                    [编辑]        │
│ ④ 签约                        [编辑]        │
│                                             │
│ 支线任务：                     [+添加支线]  │
│ • 试驾安排（客户说"想试驾"）               │
│ • 置换评估（客户说"有旧车"）               │
│ • 金融方案（客户说"要贷款"）               │
│                                             │
│ [保存] [沙箱测试] [部署]                    │
└─────────────────────────────────────────────┘
```

#### 知识库管理器

```
界面：

┌─────────────────────────────────────────────┐
│ 知识库                         [+上传文档]  │
├─────────────────────────────────────────────┤
│                                             │
│ 📁 产品知识                                 │
│   📄 车型 X 产品手册.pdf                    │
│      状态: ✓ 已解析（生成 3 个 Blocks）    │
│      [查看] [编辑] [重新解析]              │
│                                             │
│   📄 定价政策 2026.docx                     │
│      状态: ✓ 已解析（生成 5 个 Blocks）    │
│      [查看] [编辑]                         │
│                                             │
│ 📁 流程规范                                 │
│   📄 销售 SOP v3.pdf                        │
│      状态: ✓ 已解析（生成 8 个 Blocks）    │
│                                             │
│ 📁 业务规则               [+手动添加规则]   │
│   📝 折扣审批规则                           │
│      铂金客户: 15% 内自动批准               │
│      金牌客户: 10% 内自动批准               │
│      [编辑] [测试]                         │
│                                             │
│   📝 合规护栏                               │
│      不能承诺: 交车时间、最低价...          │
│      必须告知: 金融利率、额外费用...        │
│      [编辑] [测试]                         │
│                                             │
│ 📁 话术库                                   │
│   📝 开场话术                               │
│   📝 需求询问话术                           │
│   📝 异议处理话术                           │
│                                             │
│ [全局搜索] [版本历史]                       │
└─────────────────────────────────────────────┘
```

---

## 第 3 层：AIP 智能平台

### 这一层的价值：让业务设计能够执行

**业务人员不需要关心这一层的技术细节**

**这一层是 Sierra 的技术基础设施**

---

### 1. 数据对象运行时

#### Customer Object Registry（客户对象注册中心）

**职责：** 存储和管理所有客户对象

**技术实现推测：**

```python
class CustomerRegistry:
    """客户对象注册中心"""
    
    def __init__(self):
        # 主存储：MongoDB（文档数据库，适合客户对象）
        self.db = MongoDB(database="sierra_production",
                         collection="customers")
        
        # 热数据缓存：Redis（最活跃的 10000 个客户）
        self.cache = Redis(host="cache-cluster")
        
        # 冷数据归档：S3（长期不活跃客户）
        self.archive = S3(bucket="sierra-customer-archive")
    
    def get(self, customer_id):
        """获取客户对象"""
        
        # 1. 先查缓存
        if customer_id in self.cache:
            return self.cache.get(customer_id)
        
        # 2. 查主存储
        customer_doc = self.db.find_one({"_id": customer_id})
        
        if customer_doc:
            customer = Customer.from_dict(customer_doc)
            # 放入缓存
            self.cache.set(customer_id, customer, ttl=3600)
            return customer
        
        # 3. 查归档（如果主存储没有）
        archived = self.archive.get(f"customers/{customer_id}.json")
        if archived:
            customer = Customer.from_json(archived)
            return customer
        
        raise CustomerNotFound(customer_id)
    
    def save(self, customer):
        """保存客户对象"""
        
        # 乐观锁：基于版本号
        customer._version += 1
        customer._updated_at = now()
        
        # 更新主存储
        result = self.db.update_one(
            {
                "_id": customer.id,
                "_version": customer._version - 1  # 必须匹配旧版本
            },
            {"$set": customer.to_dict()}
        )
        
        if result.matched_count == 0:
            raise ConcurrentModificationError(
                f"Customer {customer.id} was modified by another process"
            )
        
        # 更新缓存
        self.cache.set(customer.id, customer, ttl=3600)
        
        # 发布变更事件
        self.event_bus.publish(Event(
            type="customer_updated",
            customer_id=customer.id,
            changes=customer.get_changes()
        ))
```

**客户对象的存储结构：**

```javascript
// MongoDB 文档结构

{
  _id: "customer_7a8b9c0d",
  _type: "Customer",
  _version: 23,
  _created_at: ISODate("2023-01-15T08:30:00Z"),
  _updated_at: ISODate("2026-09-18T14:25:33Z"),
  
  profile: {
    name: "张伟",
    email: "zhang.wei@example.com",
    // ... 其他基本信息
  },
  
  relationships: {
    decision_chain: [...],
    contacts: [...],
    account_team: {...}
  },
  
  business_objects: {
    opportunities: [
      {
        id: "opp_20260901_001",
        status: "price_negotiation",
        // ... 其他字段
      }
    ],
    orders: [...],
    contracts: [...],
    vehicles: [...]
  },
  
  interactions: {
    messages: [...],  // 最近 100 条
    calls: [...],     // 最近 50 条
    // 更早的交互存储在另一个集合
  },
  
  active_contexts: [
    {
      journey_instance_id: "journey_purchase_001",
      journey_type: "购车",
      bound_object_id: "opp_20260901_001",
      activated_at: ISODate("2026-09-01T10:00:00Z")
    }
  ],
  
  memory: {
    preferences: {...},
    facts: {...},
    history: {...}
  },
  
  computed: {
    health_score: 78,
    churn_risk: "medium",
    lifetime_value: 1500000,
    // 这些字段可以定期重新计算
  }
}
```

---

### 2. Context Engine（上下文引擎）

#### 核心能力：上下文投影

**不是"把所有数据都给 Agent"，而是"按需投影相关上下文"**

```python
class ContextEngine:
    """上下文引擎 = 投影引擎"""
    
    def project(self, customer, journey, event):
        """
        从客户对象投影出上下文
        
        这是 Context Engine 的核心方法
        """
        context = {}
        
        # ===== 第 1 步：基础上下文（总是加载）=====
        context["customer_id"] = customer.id
        context["customer_name"] = customer.profile.name
        context["customer_tier"] = customer.profile.tier
        context["customer_value_score"] = customer.profile.value_score
        
        # ===== 第 2 步：根据 Journey focus_dimensions 投影 =====
        # Journey 定义了关注哪些维度
        for dimension in journey.focus_dimensions:
            context[dimension] = self.extract_dimension(
                customer,
                dimension
            )
        
        # 示例：购车 Journey 的 focus_dimensions
        # ["profile", "opportunities", "interactions.recent", 
        #  "memory.facts", "computed.health_score"]
        
        # ===== 第 3 步：查找匹配的 Context Blocks =====
        matching_blocks = self.find_matching_blocks(
            customer,
            journey,
            event
        )
        
        # 根据优先级排序
        matching_blocks.sort(key=lambda b: b.priority, reverse=True)
        
        # 加载 Context Blocks
        for block in matching_blocks:
            context[f"block_{block.id}"] = block.content
        
        # ===== 第 4 步：Progressive Disclosure =====
        # 只保留最相关的，避免信息过载
        context = self.apply_progressive_disclosure(
            context,
            journey,
            event
        )
        
        # ===== 第 5 步：格式化为 LLM Prompt =====
        formatted_context = self.format_for_llm(context)
        
        return formatted_context
    
    def find_matching_blocks(self, customer, journey, event):
        """查找匹配的 Context Blocks"""
        
        all_blocks = self.context_block_registry.get_all()
        
        matching = []
        
        for block in all_blocks:
            if self.evaluate_conditions(
                block.conditions,
                customer,
                journey,
                event
            ):
                matching.append(block)
        
        return matching
    
    def evaluate_conditions(self, conditions, customer, journey, event):
        """
        评估条件是否满足
        
        支持复杂的逻辑：AND / OR / NOT
        """
        if not conditions:
            return True  # 没有条件，总是匹配
        
        for condition in conditions:
            # 基于 Journey 的条件
            if "journey_type" in condition:
                if journey.type != condition["journey_type"]:
                    return False
            
            if "stage_in" in condition:
                if journey.current_stage not in condition["stage_in"]:
                    return False
            
            # 基于客户属性的条件
            if "customer.value_score" in condition:
                operator = condition.get("operator", ">=")
                threshold = condition["customer.value_score"]
                
                if operator == ">=":
                    if customer.profile.value_score < threshold:
                        return False
                elif operator == "<=":
                    if customer.profile.value_score > threshold:
                        return False
            
            if "customer.tier" in condition:
                if customer.profile.tier != condition["customer.tier"]:
                    return False
            
            # 基于事件的条件
            if "event_type" in condition:
                if event.type != condition["event_type"]:
                    return False
            
            # 基于时间的条件
            if "time_range" in condition:
                current_hour = now().hour
                start, end = condition["time_range"]
                if not (start <= current_hour < end):
                    return False
        
        return True
    
    def apply_progressive_disclosure(self, context, journey, event):
        """
        渐进式披露：避免信息过载
        
        只保留当前最相关的上下文
        """
        # 根据 Journey 当前阶段，动态调整上下文
        
        if journey.current_stage == "price_negotiation":
            # 报价谈判阶段：重点关注价格、折扣、竞品
            context = self.emphasize(context, [
                "pricing_policy",
                "discount_rules",
                "competitor_info",
                "customer_budget",
                "historical_quotes"
            ])
            
            # 降低其他信息的权重（或移除）
            context = self.de_emphasize(context, [
                "product_details",  # 不需要详细的产品信息
                "service_policy"    # 不需要售后政策
            ])
        
        elif journey.current_stage == "requirement_clarification":
            # 需求澄清阶段：重点关注产品、需求、使用场景
            context = self.emphasize(context, [
                "product_catalog",
                "customer_requirements",
                "use_cases",
                "faq"
            ])
        
        elif journey.current_stage == "solution_matching":
            # 方案匹配阶段：重点关注产品对比、推荐逻辑
            context = self.emphasize(context, [
                "product_comparison",
                "recommendation_logic",
                "success_cases"
            ])
        
        # 限制上下文大小（避免超过 LLM 上下文窗口）
        estimated_tokens = self.estimate_tokens(context)
        
        if estimated_tokens > 50000:  # Claude 3.5 的上下文窗口是 200K
            # 但实际使用不要超过 50K（成本考虑）
            context = self.truncate_context(context, max_tokens=50000)
        
        return context
    
    def format_for_llm(self, context):
        """格式化为 LLM 可用的 Prompt"""
        
        formatted = """
# 客户信息
姓名：{customer_name}
分层：{customer_tier}
价值评分：{customer_value_score}/100

# 当前情况
Journey：{journey_type}
阶段：{current_stage}
事件：{event_type}

# 购车机会
意向车型：{target_vehicle}
预算范围：{budget_range}
历史报价：{quotes_history}

# 相关知识
{knowledge_blocks}

# 业务规则
{rule_blocks}

# 话术指导
{response_blocks}
""".format(**context)
        
        return formatted
```

#### Context Blocks 管理

```python
class ContextBlockRegistry:
    """Context Blocks 注册中心"""
    
    def __init__(self):
        self.db = MongoDB(collection="context_blocks")
        self.cache = {}  # 内存缓存（所有 Blocks）
    
    def load_all(self):
        """加载所有 Context Blocks 到内存"""
        blocks = self.db.find({})
        self.cache = {b["id"]: ContextBlock.from_dict(b) 
                      for b in blocks}
    
    def get_all(self):
        """获取所有 Blocks"""
        if not self.cache:
            self.load_all()
        return list(self.cache.values())
    
    def add(self, block):
        """添加新 Block"""
        self.db.insert_one(block.to_dict())
        self.cache[block.id] = block
    
    def update(self, block):
        """更新 Block"""
        self.db.update_one(
            {"id": block.id},
            {"$set": block.to_dict()}
        )
        self.cache[block.id] = block
```

---

### 3. Horizon（运行时编排）

#### Event Bus（事件总线）

```python
class EventBus:
    """
    事件总线 - 系统的神经中枢
    
    所有事件都经过这里分发
    """
    
    def __init__(self):
        self.customer_registry = CustomerRegistry()
        self.journey_registry = JourneyRegistry()
        
        # 使用 Kafka 作为底层消息队列
        self.kafka = KafkaProducer(bootstrap_servers="...")
    
    def publish(self, event):
        """
        发布事件
        
        事件是一切的起点
        """
        # 1. 记录事件（审计日志）
        self.log_event(event)
        
        # 2. 获取客户对象
        customer = self.customer_registry.get(event.customer_id)
        
        # 3. 更新客户对象
        customer.signals.append(event)
        customer._updated_at = now()
        self.customer_registry.save(customer)
        
        # 4. 查找匹配的 Journey 触发条件
        matching_journeys = self.journey_registry.find_matches(
            event,
            customer
        )
        
        # 5. 激活或唤醒 Journey
        for journey_def in matching_journeys:
            self.activate_or_wake_journey(journey_def, customer, event)
        
        # 6. 发布到 Kafka（供其他服务订阅）
        self.kafka.send("events", event.to_json())
    
    def activate_or_wake_journey(self, journey_def, customer, event):
        """激活新 Journey 或唤醒已有 Journey"""
        
        # 检查是否已有同类型 Journey 在运行
        existing = customer.active_contexts.find(journey_def.type)
        
        if existing:
            # 唤醒已有 Journey
            self.lifecycle_manager.wake_journey(existing, event)
        else:
            # 激活新 Journey
            self.lifecycle_manager.create_journey(
                journey_def,
                customer,
                event
            )
```

#### Journey Lifecycle Manager

```python
class JourneyLifecycleManager:
    """Journey 生命周期管理器"""
    
    def create_journey(self, journey_def, customer, event):
        """创建新的 Journey 实例"""
        
        # 1. 确定绑定对象
        bound_object = self.determine_bound_object(
            journey_def,
            customer,
            event
        )
        
        # 2. 创建 Journey 实例
        instance = JourneyInstance(
            id=generate_id(),
            type=journey_def.type,
            customer_id=customer.id,
            bound_object=bound_object,
            status="active",
            trigger_event=event,
            created_at=now()
        )
        
        # 3. 添加到客户对象的 active_contexts
        customer.active_contexts.append({
            "journey_instance_id": instance.id,
            "journey_type": instance.type,
            "bound_object_id": bound_object.id,
            "activated_at": now()
        })
        self.customer_registry.save(customer)
        
        # 4. 持久化 Journey 实例
        self.journey_db.insert_one(instance.to_dict())
        
        # 5. 执行第一轮
        self.execute_journey(instance, event)
        
        return instance
    
    def execute_journey(self, instance, event):
        """执行一轮 Journey"""
        
        # 1. 获取客户对象
        customer = self.customer_registry.get(instance.customer_id)
        
        # 2. Context Engine 投影上下文
        context = self.context_engine.project(
            customer=customer,
            journey=instance,
            event=event
        )
        
        # 3. Agent Harness 执行
        result = self.agent_harness.execute(
            journey=instance,
            context=context,
            event=event
        )
        
        # 4. 更新客户对象
        customer.update(result.customer_updates)
        self.customer_registry.save(customer)
        
        # 5. 更新 Journey 实例
        instance.status = result.journey_status
        instance.last_active_at = now()
        instance.activation_count += 1
        instance.execution_history.append(result)
        
        # 6. 根据结果决定下一步
        if result.journey_status == "suspended":
            # 停顿，等待事件
            instance.waiting_for = result.waiting_conditions
        
        elif result.journey_status == "completed":
            # 完成，归档
            customer.active_contexts.remove(instance.id)
            self.customer_registry.save(customer)
            self.archive_journey(instance)
        
        elif result.journey_status == "escalated":
            # 转人工
            self.escalate_to_human(instance, result.escalation_reason)
        
        # 7. 持久化 Journey 实例
        self.journey_db.update_one(
            {"id": instance.id},
            {"$set": instance.to_dict()}
        )
    
    def wake_journey(self, journey_instance_id, event):
        """唤醒休眠的 Journey"""
        
        # 1. 加载 Journey 实例
        instance = self.journey_db.find_one({"id": journey_instance_id})
        instance = JourneyInstance.from_dict(instance)
        
        # 2. 检查等待条件是否满足
        if not self.check_waiting_conditions(instance, event):
            return  # 条件不满足，不唤醒
        
        # 3. 更新状态为 active
        instance.status = "active"
        
        # 4. 执行
        self.execute_journey(instance, event)
```

#### Agent Harness

```python
class AgentHarness:
    """
    Agent 运行时脚手架
    
    LLM 被包裹在这里
    """
    
    def __init__(self):
        self.llm = Claude(model="claude-3-5-sonnet-20241022")
        self.action_guard = ActionGuard()
        self.tool_registry = ToolRegistry()
    
    def execute(self, journey, context, event):
        """执行一轮 Agent 推理和动作"""
        
        # 1. 构建 LLM Prompt
        prompt = self.build_prompt(journey, context, event)
        
        # 2. 准备可用工具
        tools = self.tool_registry.get_tools_for_journey(journey.type)
        
        # 3. 调用 LLM
        try:
            response = self.llm.generate(
                system_prompt=journey.system_prompt,
                prompt=prompt,
                tools=tools,
                temperature=0.3,  # 低温度，减少幻觉
                max_tokens=4000
            )
        except Exception as e:
            # 错误处理
            return self.handle_llm_error(e, journey)
        
        # 4. 解析 LLM 响应
        parsed = self.parse_response(response)
        
        # 5. Action Guard 校验
        validated_actions = []
        for action in parsed.actions:
            guard_result = self.action_guard.validate(
                action,
                context,
                journey
            )
            
            if guard_result.allowed:
                validated_actions.append(action)
            else:
                # 记录被阻止的动作
                self.log_blocked_action(
                    action,
                    guard_result.reason,
                    journey
                )
                
                # 如果是高风险动作，转人工
                if guard_result.requires_human:
                    return ExecutionResult(
                        journey_status="escalated",
                        escalation_reason=guard_result.reason
                    )
        
        # 6. 执行动作
        action_results = []
        for action in validated_actions:
            result = self.execute_action(action)
            action_results.append(result)
        
        # 7. 提取 Memory 更新
        memory_updates = self.extract_memory_updates(
            parsed,
            action_results
        )
        
        # 8. 判断 Journey 状态
        journey_status = self.determine_journey_status(
            journey,
            parsed,
            action_results
        )
        
        return ExecutionResult(
            journey_status=journey_status,
            actions=validated_actions,
            action_results=action_results,
            memory_updates=memory_updates,
            customer_updates=parsed.customer_updates,
            waiting_conditions=parsed.waiting_for
        )
    
    def build_prompt(self, journey, context, event):
        """构建 LLM Prompt"""
        
        prompt = f"""
你是一个销售助手 Agent，正在执行"{journey.type}"。

# 目标
{journey.goal}

# 当前情况
{context.format_current_situation()}

# 最新事件
{event.type}: {event.data}

# 客户上下文
{context.format_customer_context()}

# 相关知识
{context.format_knowledge()}

# 业务规则（必须遵守）
{context.format_rules()}

# 护栏（绝对不能违反）
{context.format_guardrails()}

# 可用工具
{self.format_tools(tools)}

# 你的任务
基于当前情况和上下文，决定下一步最优动作。

请按以下格式输出：

<thinking>
分析当前情况...
</thinking>

<actions>
[
  {{
    "action": "send_message",
    "params": {{
      "to": "customer_id",
      "message": "..."
    }}
  }}
]
</actions>

<memory_updates>
{{
  "customer_budget": "30-40 万",
  "customer_timeline": "3 个月内"
}}
</memory_updates>

<next_step>
"wait_for_customer_response" or "continue" or "escalate"
</next_step>
"""
        return prompt
```

---

### 4. 监控和持续优化

#### Ghostwriter 的持续优化循环

```python
class GhostwriterOptimizer:
    """Ghostwriter 持续优化器"""
    
    def run_optimization_cycle(self):
        """运行优化循环（每周执行）"""
        
        # 1. 收集执行数据
        data = self.collect_execution_data(last_7_days)
        
        # 2. 分析问题
        issues = self.analyze_issues(data)
        
        if not issues:
            return  # 没有问题，不需要优化
        
        # 3. 生成优化方案
        improvements = self.generate_improvements(issues)
        
        # 4. 在沙箱测试
        test_results = self.test_in_sandbox(improvements)
        
        # 5. 人工审查
        approved = self.request_human_review(
            improvements,
            test_results
        )
        
        if not approved:
            return
        
        # 6. 灰度发布
        self.deploy_canary(improvements, percentage=10)
        
        # 7. 监控效果
        self.monitor_for_24_hours()
        
        # 8. 全量发布或回滚
        if self.canary_successful():
            self.deploy_full(improvements)
        else:
            self.rollback()
    
    def analyze_issues(self, data):
        """分析执行数据，发现问题"""
        
        issues = []
        
        # 分析 1：Journey 成功率
        for journey_type in data.journey_types:
            success_rate = data.get_success_rate(journey_type)
            
            if success_rate < 0.5:  # 成功率低于 50%
                issues.append(Issue(
                    type="low_success_rate",
                    journey=journey_type,
                    metric=success_rate,
                    severity="high"
                ))
        
        # 分析 2：环节通过率
        for journey_type in data.journey_types:
            for stage in data.get_stages(journey_type):
                pass_rate = data.get_stage_pass_rate(journey_type, stage)
                
                if pass_rate < 0.6:  # 通过率低于 60%
                    issues.append(Issue(
                        type="stage_bottleneck",
                        journey=journey_type,
                        stage=stage,
                        metric=pass_rate,
                        severity="medium"
                    ))
        
        # 分析 3：转人工率
        for journey_type in data.journey_types:
            escalation_rate = data.get_escalation_rate(journey_type)
            
            if escalation_rate > 0.4:  # 转人工率高于 40%
                # 分析转人工的原因
                reasons = data.get_escalation_reasons(journey_type)
                issues.append(Issue(
                    type="high_escalation_rate",
                    journey=journey_type,
                    metric=escalation_rate,
                    reasons=reasons,
                    severity="medium"
                ))
        
        # 分析 4：知识缺失
        missing_knowledge = data.get_unhandled_queries()
        if missing_knowledge:
            issues.append(Issue(
                type="missing_knowledge",
                queries=missing_knowledge,
                severity="low"
            ))
        
        return issues
    
    def generate_improvements(self, issues):
        """生成优化方案"""
        
        improvements = []
        
        for issue in issues:
            if issue.type == "low_success_rate":
                # 使用 LLM 分析原因并生成优化方案
                improvement = self.llm_analyze_and_suggest(issue)
                improvements.append(improvement)
            
            elif issue.type == "stage_bottleneck":
                # 分析卡点，生成改进方案
                improvement = self.analyze_bottleneck(issue)
                improvements.append(improvement)
            
            elif issue.type == "missing_knowledge":
                # 生成新的 Knowledge Block
                for query in issue.queries:
                    block = self.generate_knowledge_block(query)
                    improvements.append(Improvement(
                        type="add_knowledge_block",
                        block=block
                    ))
        
        return improvements
```

---

## 关键设计原则

### 原则 1：业务建模优先于技术实现

**设计思路：**
- 先让业务人员定义业务对象和 Journey
- 再考虑技术如何实现
- 技术服务于业务，不是反过来

**好处：**
- 业务人员能理解和维护系统
- 业务变化时，调整配置而不是改代码
- 技术栈可以替换，业务模型不变

---

### 原则 2：客户对象中心

**设计决策：** 围绕客户对象构建整个系统

**理由：**
1. Sierra 的场景（客服、销售）天然以客户为中心
2. 对话式交互需要完整的客户上下文
3. 简化数据模型和查询逻辑

**实现：**
- 客户对象是唯一的"第一类公民"
- 所有业务数据"挂"在客户对象上
- 所有 Journey 绑定客户对象上的业务对象
- 所有上下文从客户对象投影

---

### 原则 3：Journey 是目标驱动，不是步骤驱动

**传统流程图（步骤驱动）：**
```
步骤 1 → 步骤 2 → 步骤 3 → ...
预先定义所有步骤和分支
新场景 → 修改流程图
```

**Sierra Journey（目标驱动）：**
```
目标：促成购车
边界：不能超 15% 折扣、不能乱承诺
主线：需求 → 方案 → 报价 → 签约

Agent 在边界内自主推理，达成目标
新场景 → 调整边界，不改"流程"
```

**好处：**
- 灵活适应长尾场景
- 减少硬编码的分支
- 易于维护和扩展

---

### 原则 4：组合式架构，不是层次式架构

**传统架构（层次式）：**
```
数据层 → 业务逻辑层 → 应用层
下层为上层服务，单向依赖
```

**Sierra 架构（组合式）：**
```
Context Blocks 是独立的模块
通过 Conditions 动态组合
同一个 Block 可以被多个 Journey 复用
```

**好处：**
- 避免代码重复
- 易于复用和维护
- 动态组合，灵活适应

---

### 原则 5：持续学习，系统自我优化

**设计决策：** Ghostwriter 持续监控和优化

**理由：**
1. 初始配置不可能完美
2. 业务在变化，系统需要适应
3. 人工优化成本高、周期长

**实现：**
- Ghostwriter 持续收集执行数据
- 自动发现问题（成功率低、转人工多）
- 自动生成优化方案
- 人工审查后部署

**这是 Sierra 的核心竞争力：系统会自己变好。**

---

## 与竞品对比

### Sierra vs Salesforce Agentforce

| 维度 | Sierra | Salesforce Agentforce |
|---|---|---|
| **核心价值** | 业务建模方法论 + 构建工具 | Salesforce 生态内的 Agent |
| **架构** | 客户对象中心 | 基于 Salesforce 数据模型 |
| **构建方式** | Ghostwriter（自然语言） | Agent Builder（GUI 配置） |
| **构建周期** | 几天 | 几周到几个月 |
| **自我优化** | Ghostwriter 自动优化 | 人工分析和配置 |
| **适用场景** | 客服、销售 | Salesforce 生态内所有场景 |
| **技术门槛** | 业务人员可用 | 需要 Salesforce 开发知识 |
| **优势** | 快速、灵活、易用 | 生态完整、企业级、深度集成 |
| **劣势** | 场景聚焦 | 复杂、上手难、依赖 Salesforce |

---

### Sierra vs Palantir AIP

| 维度 | Sierra | Palantir AIP |
|---|---|---|
| **核心** | 业务对象 + Journey + Ghostwriter | Ontology + Orchestrator + Pro-code Agent |
| **数据层** | 不搬数据，API 驱动 | Ontology（统一数据模型，虚拟层） |
| **构建工具** | ADP（Ghostwriter + GUI），业务人员可用 | AIP Chatbot Studio，需要开发能力 |
| **复杂度** | 轻量，专注客服/销售 | 重量，支持全场景 |
| **定位** | 客服/销售场景 | 企业全场景（国防、金融、制造） |
| **优势** | 快速落地、易用、自动优化 | 强大、灵活、全场景 |
| **劣势** | 场景有限 | 复杂、昂贵、周期长 |

---

### 三者的定位

```
简单 ←──────────────────────────────────→ 复杂
易用 ←──────────────────────────────────→ 强大
快速 ←──────────────────────────────────→ 全面

Sierra              Salesforce          Palantir
│                   Agentforce          AIP
│                   │                   │
│                   │                   │
专注客服/销售       Salesforce 生态     企业全场景
业务人员可用        需要开发知识        需要专业团队
几天上线            几周上线            几个月上线
```

---

## 架构优势与局限

### 优势

**1. 快速上线**
- Ghostwriter 从材料自动生成配置
- 从 SOP 到生产级 Agent：几天不是几个月
- 业务人员可以自己构建，不依赖开发

**2. 业务人员能用**
- 不需要写代码
- 用自然语言描述业务逻辑
- Ghostwriter 翻译成系统配置

**3. 持续优化**
- Ghostwriter 自动发现问题
- 自动生成改进方案
- 系统会自己变好

**4. 灵活适应**
- 组合式架构，不是僵化流程
- Context Blocks 可复用
- 目标驱动，不是步骤驱动

**5. 资源高效**
- 事件驱动，不需要常驻进程
- 10000 个并发客户 ≠ 10000 个进程
- 按需计算

---

### 局限

**1. 场景限制**
- 只适合"客户中心"的场景（客服、销售）
- 不适合供应链、生产制造等场景

**2. 依赖 LLM 质量**
- Agent 高度依赖 LLM 推理能力
- LLM 幻觉、偏差会影响系统表现
- 需要持续监控和人工介入

**3. 初期需要高质量材料**
- Ghostwriter 依赖 SOP、对话记录等材料
- 材料质量低，生成的 Agent 质量也低
- 需要业务人员投入时间整理材料

**4. 客户对象可能变大**
- 一个客户如果有 1000 个订单、10000 条交互
- 客户对象会变成巨大的 JSON
- 需要分页加载、冷热分离

**5. 跨客户的查询和分析**
- 客户对象模型不适合聚合查询
- "所有高价值客户的平均订单金额"需要扫描所有客户
- 需要维护单独的聚合表或数据仓库

---

## 落地建议

### 阶段 1：MVP（1-2 个月）

**目标：** 跑通一个最小闭环

**范围：**
- 1 个业务对象（如 Opportunity）
- 1 个 Journey（如购车 Journey）
- 10-20 个 Context Blocks
- 2-3 个系统集成（CRM + 消息平台）

**不做：**
- 不用 Ghostwriter（手工配置）
- 不做自动优化
- 覆盖率 20-30%，其他转人工

**成功标准：**
- Agent 能处理 20-30% 的标准场景
- 响应时间 < 3 秒
- 客户满意度 >= 人工基线

---

### 阶段 2：规模化（3-6 个月）

**目标：** 扩展到更多对象和 Journey

**范围：**
- 5-8 个业务对象
- 3-5 个 Journey
- 50-100 个 Context Blocks
- 8-12 个系统集成

**引入：**
- Ghostwriter（从材料自动生成）
- 自动优化循环

**成功标准：**
- 覆盖率 60-70%
- 转人工率 < 30%
- 业务人员可以自己调整配置

---

### 阶段 3：成熟（6 个月后）

**目标：** 完整的 AI Native 业务体系

**范围：**
- 10+ 个业务对象
- 8-10 个 Journey 覆盖全业务流程
- 100+ Context Blocks
- 完整的系统集成

**优化：**
- Ghostwriter 持续自动优化
- 跨 Journey 协同
- 预测性干预（主动发现风险）

**成功标准：**
- 覆盖率 80%+
- 转人工率 < 15%
- 客户满意度 > 人工基线 10%

---

## 总结

### Sierra 的核心价值不在于技术，而在于方法论

**45 亿美金的估值，核心是：**

1. **业务建模方法论**
   - 如何定义业务对象
   - 如何设计 Journey
   - 如何管理知识和规则

2. **ADP 构建工具**
   - Ghostwriter（用 AI 构建 AI）
   - 让业务人员能自己建模
   - 从几个月压缩到几天

3. **持续优化能力**
   - 系统会自己变好
   - 不需要人工不断调整
   - Ghostwriter 自动发现问题和生成优化

4. **AIP 智能平台**
   - 让业务设计能够执行
   - 客户对象运行时
   - Context Engine
   - Horizon

**一句话总结：**

> Sierra = 业务建模方法论 + ADP（让业务人员能建模）+ AIP（让设计能执行）+ Ghostwriter（持续优化）

**不是"Agent 平台"，而是"业务建模平台 + AI 执行引擎"。**

**这才是 AI Native 的正确姿势：不是"用 AI 替代人"，而是"用 AI 帮业务人员快速建模业务逻辑"。**

---

**报告完成日期：** 2026-09-18  
**报告版本：** v2.0（基于业务设计、数据对象为核心的正确理解）  
**基于：** Sierra 公开信息 + 深度技术推理