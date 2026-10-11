# L2C 增收型智能体架构设计
## 基于本体（Ontology）+ 业务剧本（Journey）的 AI Native 系统

**版本：** v1.0  
**日期：** 2026-09-19  
**核心理念：** 本体用于链接，Journey 用于智能体消费

---

## 目录

1. [核心理念](#核心理念)
2. [第一性原理：为什么是本体 + Journey](#第一性原理为什么是本体--journey)
3. [本体层（Ontology）：用于链接](#本体层ontology用于链接)
4. [Journey 层：智能体消费](#journey-层智能体消费)
5. [完整架构](#完整架构)
6. [技术实现](#技术实现)
7. [与 Palantir 和 Sierra 的对比](#与-palantir-和-sierra-的对比)
8. [落地路径](#落地路径)

---

## 核心理念

### 一句话架构

**本体（Ontology）用于链接，Journey 用于智能体消费**

```
┌─────────────────────────────────────────┐
│            本体层                        │
│      (Ontology - 用于链接)               │
│                                         │
│  统一业务对象模型 + 系统映射 + 统一接口  │
│  ↓                                      │
│  连接所有现有系统，不搬数据              │
└──────────────┬──────────────────────────┘
               │
               │ 通过本体暴露统一的业务视图
               │
┌──────────────┴──────────────────────────┐
│          Journey 层                      │
│    (业务剧本 - 智能体消费)               │
│                                         │
│  智能体读取本体提供的业务对象            │
│  ↓                                      │
│  执行业务剧本，推动目标达成              │
└─────────────────────────────────────────┘
```

### 三个核心设计决策

**1. 不搬数据，只链接**
- 数据留在原系统（Salesforce、DMS、企微...）
- 本体层只负责映射和路由
- 实时 API 调用，不是数据同步

**2. 不绑生态，独立平台**
- 不强制客户用某个 CRM
- 对接任何现有系统
- 客户用什么，我们就对接什么

**3. 不只建议，直接执行**
- AI 不只是分析和推荐
- 在护栏内直接执行动作
- 人做关键决策，AI 做执行

---

## 第一性原理：为什么是本体 + Journey

### 问题 1：为什么需要本体层？

**痛点：企业有 15 个系统，数据散落各处**

```
销售小李的早上：
  - DMS 里有 3 个新线索
  - 企微里有 5 条客户消息
  - Salesforce 里要更新 2 个商机
  - 试驾系统里有 2 个预约
  - 报价系统里 1 个报价过期

他在 5 个系统之间来回切换
手动复制粘贴
手动更新状态
真正和客户聊天的时间 < 1 小时
```

**传统方案的问题：**

| 方案 | 问题 |
|---|---|
| **建数据中台** | 搬数据（成本高、周期长、风险大）<br>要替换现有系统（客户不愿意） |
| **手工集成** | 每个系统单独对接（N² 复杂度）<br>维护成本高（系统升级要改代码） |
| **忽视问题** | AI 只能看到一个系统的数据<br>决策不准确，价值大打折扣 |

**本体层的解决方案：**

```
定义统一的业务对象模型（Customer、Opportunity、Order...）
  ↓
建立系统之间的映射规则
  Salesforce.Account → Customer
  企微.ExternalContact → Customer
  DMS.CustomerInfo → Customer
  ↓
提供统一的查询和动作接口
  ontology.get("Customer", id)
  ontology.update("Opportunity", id, {...})
  ↓
Journey 层不需要关心数据从哪来
只需要调用统一接口
```

**关键：本体是"翻译器"，不是"搬运工"**

---

### 问题 2：为什么需要 Journey 层？

**痛点：传统 CRM 是"流程驱动"，不是"目标驱动"**

```
传统工作流（硬编码）：
  Step 1: 线索分配
  Step 2: 电话联系
  Step 3: 需求沟通
  Step 4: 方案报价
  Step 5: 签约
  
问题：
  - 客户说"预算不够" → 卡在 Step 4
  - 客户说"想试驾" → 不知道插到哪
  - 客户说"有旧车" → 流程里没这条
  
必须提前设计所有分支
新场景 → 改工作流 → 测试 → 上线（几周）
```

**Journey 的解决方案：**

```yaml
Journey: 购车剧本

目标: 促成客户购车
绑定对象: Opportunity（购车机会）

触发条件:
  - 客户说"想买车"
  - 客户到店咨询
  - 客户在线提交意向

成功标准:
  - 合同签署

护栏规则:
  - 不能超过 15% 折扣（需审批）
  - 不能承诺交车时间（只能说"预计"）
  - 必须确认决策人

退出条件:
  - 成交（成功）
  - 客户明确拒绝（失败）
  - 90 天无进展（超时）

# AI 自己规划路径：
# 客户说预算不够 → AI 提供金融方案 + 置换方案
# 客户说想试驾 → AI 安排试驾
# 客户说有旧车 → AI 触发置换评估
```

**关键：给目标不给步骤，AI 在护栏内自主规划路径**

---

### 问题 3：为什么是"本体 + Journey"，不是其他组合？

**对比四种架构：**

| 架构 | 代表 | 问题 |
|---|---|---|
| **CRM + AI 功能** | Salesforce Agentforce | 数据必须在 Salesforce 里<br>绑定生态，不灵活 |
| **数据中台 + RPA** | 传统集成方案 | 搬数据（成本高、周期长）<br>RPA 脆弱（界面变了就挂） |
| **只有 Journey** | 纯 Agent 方案 | 没有统一数据视图<br>决策不准确 |
| **本体 + Journey** | 我们的方案 | ✅ 不搬数据<br>✅ 不绑生态<br>✅ 目标驱动 |

**本体 + Journey = Palantir 的数据层 + Sierra 的执行层**

---

## 本体层（Ontology）：用于链接

### 本体层的三个核心职责

#### 1. 定义统一的业务对象模型

**什么是业务对象？**

业务对象 = 业务中长期存在的、有生命周期的实体

**L2C 场景的核心业务对象：**

```yaml
Customer（客户）
  定义: 和公司有业务关系的个人或企业
  生命周期: 首次接触 → 长期存在（几年到几十年）
  关键属性:
    - id: 唯一标识
    - name: 客户名称
    - tier: 客户分层（platinum/gold/silver）
    - value_score: 价值评分（0-100）
  关系:
    - has_many: Opportunity（购车机会）
    - has_many: Order（订单）
    - has_many: Contract（合同）

Opportunity（购车机会）⭐ Journey 绑定这里
  定义: 客户在特定时间点产生的购车意向和决策过程
  生命周期: 意向产生 → 推进 → 成交/流失（1-3 个月）
  关键属性:
    - customer_id: 关联客户
    - target_vehicle: 意向车型
    - budget_range: 预算范围
    - status: 当前状态（initial/clarified/negotiation/won/lost）
  关系:
    - belongs_to: Customer
    - has_one: Order（成交后）

Order（订单）⭐ 另一个 Journey 绑定这里
  定义: 客户签约后的交易记录和履约过程
  生命周期: 下单 → 履约 → 交付（2-8 周）
  关键属性:
    - opportunity_id: 关联机会
    - vehicle: 车辆信息
    - amount: 订单金额
    - delivery_date: 交付日期
  关系:
    - belongs_to: Opportunity
    - has_one: Vehicle（交付后）

Contract（合同）⭐ 又一个 Journey 绑定这里
  定义: 客户签署的服务协议（保险、维保）
  生命周期: 签署 → 服务期 → 到期续约/终止（1-3 年）
  关键属性:
    - type: 合同类型（insurance/warranty）
    - start_date: 生效日期
    - end_date: 到期日期
    - renewal_status: 续约状态
  关系:
    - belongs_to: Customer
    - belongs_to: Vehicle（如果是车辆保险）

Vehicle（车辆资产）
  定义: 客户购买的车辆（售后服务的对象）
  生命周期: 交付 → 使用 → 置换/报废（3-10 年）
  关键属性:
    - vin: 车辆识别码
    - model: 车型
    - mileage: 里程数
    - last_service: 上次保养日期
  关系:
    - belongs_to: Customer
    - belongs_to: Order
```

**对象之间的关系图：**

```
Customer（客户）
  ├─ has_many → Opportunity（购车机会）⭐ 购车 Journey
  │                ↓
  │              Order（订单）⭐ 履约 Journey
  │                ↓
  │              Vehicle（车辆）
  │
  ├─ has_many → Contract（合同）⭐ 续约 Journey
  │
  └─ has_many → Vehicle（车辆资产）⭐ 车主服务 Journey
```

**关键：每个长周期对象对应一个 Journey**

---

#### 2. 建立系统之间的映射关系

**映射规则：定义如何从现有系统读写数据**

```yaml
# 示例：Customer 对象的映射规则

Customer:
  属性映射:
    id:
      - 主键来源: Salesforce.Account.Id
      - 映射规则: 
          if source == "salesforce":
            return Salesforce.Account.Id
          elif source == "wechat":
            return hash(WeChatWork.ExternalContactId)
    
    name:
      - 优先级 1: Salesforce.Account.Name
      - 优先级 2: WeChatWork.ExternalContact.Name
      - 优先级 3: DMS.CustomerInfo.CustomerName
      - 规则: 取第一个非空值
    
    tier:
      - 来源: Salesforce.Account.Custom_Tier__c
      - 映射规则:
          Salesforce 值 → 本体值
          "白金客户" → "platinum"
          "金牌客户" → "gold"
          "银牌客户" → "silver"
    
    value_score:
      - 来源: Salesforce.Account.Custom_Value_Score__c
      - 类型转换: String → Integer
      - 范围限制: 0-100
    
    wechat_nickname:
      - 来源: WeChatWork.ExternalContact.Nickname
      - 可选字段: 如果企微未接入，返回 null
    
    last_purchase_date:
      - 来源: DMS.CustomerInfo.LastPurchaseDate
      - 类型转换: String → Date
      - 格式: "YYYY-MM-DD"
  
  关系映射:
    opportunities:
      - 来源系统: Salesforce + DMS
      - 查询逻辑:
          # 从 Salesforce 查询
          sf_opps = Salesforce.query(
            "SELECT Id, StageName, Amount 
             FROM Opportunity 
             WHERE AccountId = :customer_id"
          )
          
          # 从 DMS 查询
          dms_opps = DMS.query(
            "SELECT OpportunityNo, Stage, VehicleModel
             FROM SalesOpportunity
             WHERE CustomerId = :customer_id"
          )
          
          # 合并结果（根据 opportunity_id 去重）
          return merge(sf_opps, dms_opps)
    
    orders:
      - 来源系统: DMS + ERP
      - 查询逻辑: 类似上面

# 示例：Opportunity 对象的映射规则

Opportunity:
  属性映射:
    id:
      - 主键来源: Salesforce.Opportunity.Id
      - 备用来源: DMS.SalesOpportunity.OpportunityNo
    
    status:
      - 来源: Salesforce.Opportunity.StageName
      - 映射规则:
          Salesforce 值 → 本体值
          "初步兴趣" → "initial_interest"
          "需求明确" → "requirement_clarified"
          "方案匹配" → "solution_matched"
          "报价谈判" → "price_negotiation"
          "成交" → "won"
          "流失" → "lost"
    
    budget_range:
      - 来源: Salesforce.Opportunity.Amount
      - 计算逻辑:
          min = Amount * 0.85  # 预算下限
          max = Amount * 1.15  # 预算上限
          return {min: min, max: max}
    
    target_vehicle:
      - 优先级 1: Salesforce.Opportunity.Vehicle_Model__c
      - 优先级 2: DMS.SalesOpportunity.VehicleModel
    
    quotes:
      - 来源: DMS.Quote
      - 查询逻辑:
          "SELECT QuoteNo, Amount, Discount, CreatedDate
           FROM Quote
           WHERE OpportunityId = :opportunity_id
           ORDER BY CreatedDate DESC"
  
  写回规则:
    update_status:
      - 目标系统: Salesforce + DMS
      - 写回逻辑:
          # 同时写回两个系统
          Salesforce.update(
            "Opportunity",
            opportunity_id,
            {"StageName": reverse_map(status)}
          )
          
          DMS.update(
            "SalesOpportunity",
            opportunity_id,
            {"Stage": reverse_map_dms(status)}
          )
      
      - 幂等性保证: 使用版本号，防止并发冲突
      - 错误处理: 一个失败不影响另一个，记录日志
```

**关键：本体知道如何读、如何写、如何合并、如何处理冲突**

---

#### 3. 提供统一的查询和动作接口

**本体暴露的统一 API：**

```python
class Ontology:
    """
    本体层的统一接口
    
    职责：
    1. 屏蔽底层系统差异
    2. 提供统一的业务对象视图
    3. 管理数据一致性
    """
    
    # ========== 查询接口 ==========
    
    def get(self, object_type: str, object_id: str) -> BusinessObject:
        """
        获取单个业务对象
        
        Args:
            object_type: 对象类型（"Customer", "Opportunity"...）
            object_id: 对象 ID
        
        Returns:
            业务对象实例
        
        示例:
            customer = ontology.get("Customer", "customer_123")
            # 返回:
            # Customer(
            #   id="customer_123",
            #   name="张伟",
            #   tier="gold",
            #   value_score=85,
            #   wechat_nickname="老张"
            # )
        """
        pass
    
    def query(self, object_type: str, filters: dict) -> List[BusinessObject]:
        """
        查询多个业务对象
        
        Args:
            object_type: 对象类型
            filters: 查询条件
        
        示例:
            opportunities = ontology.query("Opportunity", {
                "customer_id": "customer_123",
                "status": ["price_negotiation", "solution_matched"]
            })
        """
        pass
    
    def get_related(self, 
                    object_type: str, 
                    object_id: str, 
                    relation: str) -> List[BusinessObject]:
        """
        获取关联对象
        
        示例:
            # 获取客户的所有购车机会
            opportunities = ontology.get_related(
                "Customer",
                "customer_123",
                "opportunities"
            )
        """
        pass
    
    # ========== 写入接口 ==========
    
    def create(self, object_type: str, data: dict) -> BusinessObject:
        """
        创建业务对象
        
        示例:
            opportunity = ontology.create("Opportunity", {
                "customer_id": "customer_123",
                "status": "initial_interest",
                "budget_range": {"min": 250000, "max": 350000}
            })
            # 本体自动写入 Salesforce 和 DMS
        """
        pass
    
    def update(self, object_type: str, object_id: str, updates: dict) -> None:
        """
        更新业务对象
        
        示例:
            ontology.update("Opportunity", "opp_001", {
                "status": "price_negotiation"
            })
            # 本体自动同步到 Salesforce 和 DMS
        """
        pass
    
    def delete(self, object_type: str, object_id: str) -> None:
        """删除业务对象（谨慎使用）"""
        pass
    
    # ========== 动作接口 ==========
    
    def execute_action(self, action_name: str, params: dict) -> ActionResult:
        """
        执行业务动作
        
        本体知道如何调用底层系统的 API
        
        支持的动作:
        - send_message: 发送消息（企微/钉钉/短信）
        - create_quote: 创建报价单（DMS）
        - schedule_test_drive: 安排试驾（试驾系统）
        - submit_approval: 提交审批（审批系统）
        - update_crm_record: 更新 CRM 记录（Salesforce）
        - log_interaction: 记录交互（多个系统）
        
        示例:
            result = ontology.execute_action("send_message", {
                "to": "customer_123",
                "channel": "wechat_work",
                "message": "张总您好，根据您的需求..."
            })
            # 本体知道调用企微 API
        """
        pass
    
    # ========== 知识接口 ==========
    
    def get_knowledge(self, knowledge_types: List[str]) -> dict:
        """
        获取业务知识
        
        示例:
            knowledge = ontology.get_knowledge([
                "product_catalog",
                "pricing_policy",
                "discount_rules"
            ])
        """
        pass
```

**关键：Journey 层只调用这些统一接口，不直接调用底层系统 API**

---

### 本体层的技术实现

#### 架构图

```
┌──────────────────────────────────────────────────────────┐
│                  本体层（Ontology）                       │
├──────────────────────────────────────────────────────────┤
│                                                          │
│  ┌─────────────────────────────────────────────────┐   │
│  │  业务对象注册中心（Object Registry）             │   │
│  │  • Customer, Opportunity, Order 等定义          │   │
│  │  • 属性、关系、生命周期                          │   │
│  └─────────────────────────────────────────────────┘   │
│                       ↓                                  │
│  ┌─────────────────────────────────────────────────┐   │
│  │  映射规则引擎（Mapping Engine）                  │   │
│  │  • 属性映射规则                                  │   │
│  │  • 关系映射规则                                  │   │
│  │  • 写回规则                                      │   │
│  └─────────────────────────────────────────────────┘   │
│                       ↓                                  │
│  ┌─────────────────────────────────────────────────┐   │
│  │  系统适配器层（Adapters）                        │   │
│  │  • SalesforceAdapter                            │   │
│  │  • DMSAdapter                                   │   │
│  │  • WeChatWorkAdapter                            │   │
│  │  • ERPAdapter                                   │   │
│  └─────────────────────────────────────────────────┘   │
│                       ↓                                  │
│  ┌─────────────────────────────────────────────────┐   │
│  │  缓存层（Cache）                                 │   │
│  │  • Redis：热数据缓存（最近访问的对象）           │   │
│  │  • TTL：1-5 分钟                                │   │
│  └─────────────────────────────────────────────────┘   │
└──────────────────────────────────────────────────────────┘
                        ↓
┌──────────────────────┴──────────────────────────────────┐
│              现有业务系统（保持不变）                     │
│  • Salesforce CRM                                       │
│  • DMS 经销商系统                                       │
│  • 企微 / 钉钉                                          │
│  • ERP 系统                                             │
└─────────────────────────────────────────────────────────┘
```

#### 核心代码实现

```python
class Ontology:
    """本体层实现"""
    
    def __init__(self):
        # 业务对象注册中心
        self.object_registry = ObjectRegistry()
        
        # 系统适配器
        self.adapters = {
            "salesforce": SalesforceAdapter(
                instance_url="https://xxx.salesforce.com",
                access_token="..."
            ),
            "dms": DMSAdapter(
                base_url="https://dms.example.com",
                api_key="..."
            ),
            "wechat_work": WeChatWorkAdapter(
                corp_id="...",
                secret="..."
            ),
            "erp": ERPAdapter(...)
        }
        
        # 映射规则引擎
        self.mapping_engine = MappingEngine()
        
        # 缓存
        self.cache = Redis(host="localhost", port=6379)
    
    def get(self, object_type, object_id):
        """获取业务对象"""
        
        # 1. 检查缓存
        cache_key = f"{object_type}:{object_id}"
        cached = self.cache.get(cache_key)
        if cached:
            return BusinessObject.from_json(cached)
        
        # 2. 获取对象定义
        object_def = self.object_registry.get(object_type)
        
        # 3. 从各系统读取数据
        data = {}
        for source in object_def.sources:
            adapter = self.adapters[source.system]
            
            try:
                # 调用适配器读取数据
                source_data = adapter.read(
                    resource=source.resource,
                    object_id=object_id,
                    fields=source.fields
                )
                
                # 应用映射规则
                mapped_data = self.mapping_engine.apply_mapping(
                    source_data,
                    source.mapping_rules
                )
                
                # 合并数据（处理字段优先级）
                data = self.mapping_engine.merge(
                    data,
                    mapped_data,
                    source.priority
                )
            
            except Exception as e:
                # 记录错误，但不中断
                logger.error(f"Failed to read from {source.system}: {e}")
                continue
        
        # 4. 构建业务对象
        obj = object_def.create_instance(data)
        
        # 5. 写入缓存
        self.cache.set(
            cache_key,
            obj.to_json(),
            ex=300  # 5 分钟过期
        )
        
        return obj
    
    def update(self, object_type, object_id, updates):
        """更新业务对象"""
        
        # 1. 获取对象定义
        object_def = self.object_registry.get(object_type)
        
        # 2. 确定哪些系统需要写回
        target_systems = object_def.get_writable_systems(updates.keys())
        
        # 3. 对每个系统执行写回
        results = []
        for system_name in target_systems:
            adapter = self.adapters[system_name]
            
            # 反向映射（本体 → 系统）
            system_updates = self.mapping_engine.reverse_map(
                updates,
                object_def.get_mapping_rules(system_name)
            )
            
            try:
                # 执行写回
                result = adapter.write(
                    resource=object_def.get_resource(system_name),
                    object_id=object_id,
                    data=system_updates
                )
                results.append(result)
            
            except Exception as e:
                # 记录错误
                logger.error(f"Failed to write to {system_name}: {e}")
                results.append({"system": system_name, "error": str(e)})
        
        # 4. 清除缓存
        cache_key = f"{object_type}:{object_id}"
        self.cache.delete(cache_key)
        
        # 5. 返回结果
        return WriteResult(
            success=all(r.get("success") for r in results),
            results=results
        )
    
    def execute_action(self, action_name, params):
        """执行业务动作"""
        
        # 1. 获取动作定义
        action_def = self.action_registry.get(action_name)
        
        # 2. 确定目标系统
        target_system = action_def.target_system
        adapter = self.adapters[target_system]
        
        # 3. 调用适配器执行动作
        try:
            result = adapter.execute_action(
                action=action_def.system_action,
                params=params
            )
            
            return ActionResult(
                success=True,
                data=result
            )
        
        except Exception as e:
            logger.error(f"Action {action_name} failed: {e}")
            return ActionResult(
                success=False,
                error=str(e)
            )
```

---

##