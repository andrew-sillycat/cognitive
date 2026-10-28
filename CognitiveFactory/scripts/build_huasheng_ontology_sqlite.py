#!/usr/bin/env python3
"""Build a small, source-grounded SQLite model from the Huasheng H1 review deck.

The deck is mostly slide images.  The builder therefore stores every slide as
source evidence and adds a curated semantic layer for the objects, metrics,
relationships, journeys, and facts that were identified during review.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import re
import sqlite3
from datetime import datetime, timezone
from pathlib import Path

from pptx import Presentation


DEFAULT_PPT = Path("/Users/andredw/workspace/工程项目/华胜天成/2026年H1经分会PPT-2026.7.14-v2.0.pptx")
DEFAULT_DB = Path(__file__).resolve().parents[1] / "data" / "huasheng_tiancheng_h1_ontology.sqlite"
DEFAULT_OCR_JSON = Path(__file__).resolve().parents[1] / "data" / "huasheng_tiancheng_h1_vision_ocr.json"


OBJECT_TYPES = [
    ("Enterprise", "企业", "组织", "企业主体。"),
    ("BusinessGroup", "业务群/BG", "组织", "经营管理单元。"),
    ("BusinessUnit", "业务单元/BU", "组织", "BG 下的业务单元。"),
    ("Department", "部门", "组织", "执行组织。"),
    ("Region", "区域", "组织", "区域平台或经营区域。"),
    ("Person", "人员", "组织", "销售、交付、财务或管理责任人。"),
    ("BusinessTrack", "战略赛道", "商业", "出海、算力、AI、国产化替代等业务分类。"),
    ("Customer", "客户", "商业", "客户或重点客户。"),
    ("Supplier", "供应商", "商业", "供应商和合作伙伴。"),
    ("Brand", "品牌", "商业", "采购或销售品牌。"),
    ("Channel", "渠道", "商业", "销售或采购渠道。"),
    ("Opportunity", "商机", "商业", "潜在业务机会。"),
    ("Project", "项目", "商业", "已立项或执行中的业务项目。"),
    ("Contract", "合同", "商业", "客户与企业之间的合同。"),
    ("Milestone", "里程碑", "交付", "项目阶段节点。"),
    ("Delivery", "交付", "交付", "产品、设备或服务交付。"),
    ("Acceptance", "验收", "交付", "客户验收结果。"),
    ("RevenueRecognition", "收入确认", "交付", "项目收入确认。"),
    ("Warranty", "质保", "交付", "质保期和质保责任。"),
    ("ProjectIssue", "项目问题", "交付", "延期、交付障碍或客户问题。"),
    ("Revenue", "收入", "财务", "已确认收入。"),
    ("Cost", "成本", "财务", "项目或业务成本。"),
    ("Profit", "利润", "财务", "毛利或净利润。"),
    ("Expense", "费用", "财务", "经营管理费用。"),
    ("Invoice", "发票", "财务", "开票记录。"),
    ("Receivable", "应收账款", "财务", "尚未回收金额。"),
    ("Payment", "回款", "财务", "实际收款记录。"),
    ("CollectionPlan", "回款计划", "财务", "预计回款时间和金额。"),
    ("AgingBucket", "账龄区间", "财务", "应收账款账龄区间。"),
    ("AdvancePayment", "预付款", "财务", "项目前期资金投入。"),
    ("RetentionPayment", "质保款", "财务", "验收后保留款。"),
    ("FundOccupation", "资金占用", "财务", "项目垫资或占用金额。"),
    ("CashFlow", "现金流", "财务", "经营现金流和资金变化。"),
    ("MetricDefinition", "指标定义", "分析", "指标口径、公式和边界。"),
    ("MetricObservation", "指标事实", "分析", "某对象、某期间的指标值。"),
    ("Period", "期间", "分析", "月度、季度、半年度或年度时间范围。"),
    ("Budget", "预算", "分析", "年度或期间预算。"),
    ("Target", "目标", "分析", "经营目标。"),
    ("Forecast", "预测", "分析", "当前预测值。"),
    ("Benchmark", "对标基准", "分析", "行业或同业基准。"),
    ("Function", "函数", "原语", "确定性计算或数据变换。"),
    ("Logic", "逻辑", "原语", "基于事实的判断逻辑。"),
    ("Policy", "策略", "原语", "优先级、适用范围和治理约束。"),
    ("RiskIssue", "风险问题", "治理", "已识别的经营风险。"),
    ("RootCause", "根因", "治理", "风险或偏差的原因。"),
    ("ExternalEvent", "外部事件", "治理", "政策、竞品或市场变化。"),
    ("Decision", "决策", "治理", "管理层确认的结论。"),
    ("ActionItem", "行动项", "治理", "后续整改或推进动作。"),
    ("Evidence", "证据", "治理", "数据、合同、验收单或外部资料。"),
    ("BusinessReview", "经营复盘", "复盘", "一次经营分析事项。"),
    ("BriefingPlan", "汇报计划", "复盘", "汇报周期、对象和目标。"),
    ("DecisionQuestion", "决策问题", "复盘", "本次经营分析必须回答的问题。"),
    ("Topic", "分析主题", "复盘", "本次汇报的分析主题。"),
    ("DataSnapshot", "数据快照", "复盘", "某一时间点的数据版本。"),
    ("ReportArtifact", "报告产物", "复盘", "HTML、PPT 或看板。"),
    ("JourneyInstance", "Journey实例", "运行时", "某个具体业务对象上的 Journey 运行实例。"),
]


RELATIONS = [
    ("contains", "包含", "Enterprise/BusinessGroup/BusinessUnit", "BusinessGroup/BusinessUnit/Department", "组织层级关系。"),
    ("operates_in", "经营于", "Enterprise/BusinessUnit", "Region", "组织与经营区域关系。"),
    ("classifies", "分类为", "BusinessTrack", "Opportunity/Project", "战略赛道对商机或项目的分类。"),
    ("owns", "拥有", "Customer", "Opportunity", "客户拥有商机。"),
    ("signs", "签署", "Customer", "Contract", "客户签署合同。"),
    ("receives_service", "接受服务", "Customer", "Project", "客户接受项目服务。"),
    ("converts_to", "转化为", "Opportunity", "Contract", "商机转化为合同。"),
    ("becomes", "形成", "Opportunity", "Project", "商机形成项目。"),
    ("covers", "覆盖", "Contract", "Project", "合同覆盖项目。"),
    ("has_milestone", "具有里程碑", "Project", "Milestone", "项目阶段节点。"),
    ("has_delivery", "具有交付", "Project", "Delivery", "项目交付记录。"),
    ("requires", "需要验收", "Project", "Acceptance", "项目需要客户验收。"),
    ("enables", "促成", "Acceptance", "RevenueRecognition", "验收促成收入确认。"),
    ("has_warranty", "具有质保", "Contract/Project", "Warranty", "合同或项目质保。"),
    ("has_issue", "存在问题", "Project", "ProjectIssue", "项目风险或问题。"),
    ("generates", "产生", "Contract", "Invoice/Receivable", "合同产生发票或应收。"),
    ("settled_by", "由回款结算", "Receivable", "Payment", "应收由回款结算。"),
    ("has_aging", "具有账龄", "Receivable", "AgingBucket", "应收账龄。"),
    ("has_plan", "具有计划", "Receivable", "CollectionPlan", "应收回款计划。"),
    ("has_advance", "具有预付款", "Contract", "AdvancePayment", "合同预付款。"),
    ("has_retention", "具有质保款", "Contract", "RetentionPayment", "合同质保款。"),
    ("causes", "导致", "Project", "FundOccupation", "项目导致资金占用。"),
    ("observes", "观察", "MetricObservation", "Enterprise/BusinessGroup/BusinessUnit/BusinessTrack/Project/Contract", "指标事实的观察对象。"),
    ("for_period", "属于期间", "MetricObservation", "Period", "指标事实所属期间。"),
    ("compared_to", "对比", "MetricObservation", "Budget/Target/Forecast/Benchmark", "指标事实的对比基准。"),
    ("calculated_by", "由函数计算", "MetricObservation", "Function", "指标计算来源。"),
    ("assessed_by", "由逻辑判断", "MetricObservation/RiskIssue", "Logic", "指标或风险判断来源。"),
    ("constrained_by", "受策略约束", "Logic/ActionItem/Decision", "Policy", "策略和治理约束。"),
    ("supported_by", "由证据支撑", "MetricObservation/RiskIssue/Decision", "Evidence", "结论或指标的依据。"),
    ("affects", "影响", "RiskIssue", "Project/Contract/Customer/MetricObservation", "风险影响对象。"),
    ("caused_by", "由根因导致", "RiskIssue", "RootCause", "风险根因。"),
    ("influenced_by", "受事件影响", "RiskIssue/MetricObservation", "ExternalEvent", "外部影响。"),
    ("mitigated_by", "由行动缓解", "RiskIssue", "ActionItem", "风险处置行动。"),
    ("based_on", "基于", "Decision", "MetricObservation/RiskIssue", "决策依据。"),
    ("requires_action", "需要行动", "Decision", "ActionItem", "决策产生行动。"),
    ("tracks", "追踪", "JourneyInstance", "BusinessReview/Opportunity/Project/Receivable", "Journey 追踪对象。"),
    ("references", "引用", "BusinessReview", "JourneyInstance/DataSnapshot", "经营复盘引用运行结果和快照。"),
    ("contains_topic", "包含主题", "BusinessReview/BriefingPlan", "Topic", "汇报计划中的主题。"),
    ("produces", "产出", "BusinessReview", "Decision/ReportArtifact", "经营复盘产出决策或报告。"),
]


METRICS = [
    ("contract_amount", "Contract Amount", "合同金额", "合同总额。", "sum(contract.amount)", "CNY", "Enterprise,BusinessGroup,BusinessUnit,BusinessTrack,Customer,Project,Period"),
    ("revenue_amount", "Revenue Amount", "收入金额", "已确认收入。", "sum(revenue.amount)", "CNY", "Enterprise,BusinessGroup,BusinessUnit,BusinessTrack,Project,Period"),
    ("net_profit", "Net Profit", "净利润", "收入减成本和费用后的利润。", "revenue-cost-expense", "CNY", "Enterprise,BusinessGroup,BusinessUnit,Period"),
    ("gross_margin", "Gross Margin", "毛利率", "毛利占收入的比例。", "gross_profit/revenue", "%", "BusinessGroup,BusinessUnit,BusinessTrack,Project,Period"),
    ("contract_achievement_rate", "Contract Achievement Rate", "合同达成率", "实际合同金额相对预算的达成情况。", "actual_contract/budget_contract", "%", "Enterprise,BusinessGroup,BusinessUnit,Period"),
    ("revenue_achievement_rate", "Revenue Achievement Rate", "收入达成率", "实际收入相对预算的达成情况。", "actual_revenue/budget_revenue", "%", "Enterprise,BusinessGroup,BusinessUnit,Period"),
    ("profit_achievement_rate", "Profit Achievement Rate", "利润达成率", "实际利润相对预算的达成情况。", "actual_profit/budget_profit", "%", "Enterprise,BusinessGroup,BusinessUnit,Period"),
    ("revenue_conversion_rate", "Revenue Conversion Rate", "收入转化率", "已确认收入相对合同金额的比例。", "recognized_revenue/contract_amount", "%", "BusinessTrack,Project,Contract,Period"),
    ("new_signing_amount", "New Signing Amount", "新签金额", "期间内新签合同金额。", "sum(new_contract.amount)", "CNY", "BusinessTrack,BusinessGroup,BusinessUnit,Period"),
    ("track_opportunity_amount", "Track Opportunity Amount", "赛道商机金额", "某战略赛道的商机金额。", "sum(opportunity.amount)", "CNY", "BusinessTrack,Period"),
    ("track_opportunity_share", "Track Opportunity Share", "赛道商机占比", "赛道商机金额占全部商机金额的比例。", "track_opportunity/total_opportunity", "%", "BusinessTrack,Period"),
    ("track_margin", "Track Margin", "赛道毛利率", "赛道商机或项目的毛利率。", "gross_profit/revenue", "%", "BusinessTrack,Period"),
    ("track_pressure_level", "Track Pressure Level", "赛道压力等级", "依据经营指标和外部威胁判定的压力等级。", "logic(metric_facts,external_events)", "level", "BusinessTrack,Period"),
    ("project_progress", "Project Progress", "项目进度", "项目当前完成进度。", "completed_milestones/total_milestones", "%", "Project,Period"),
    ("acceptance_delay_days", "Acceptance Delay Days", "验收延期天数", "计划验收日到实际验收日的延迟。", "actual_acceptance-planned_acceptance", "day", "Project,Customer,Period"),
    ("recognized_revenue", "Recognized Revenue", "已确认收入", "项目已经确认的收入。", "sum(revenue_recognition.amount)", "CNY", "Project,Contract,Period"),
    ("collected_amount", "Collected Amount", "已回款金额", "实际已经回收的金额。", "sum(payment.amount)", "CNY", "Customer,Contract,Project,Period"),
    ("uncollected_amount", "Uncollected Amount", "未回款金额", "合同或应收中尚未回收的金额。", "receivable_amount-collected_amount", "CNY", "Customer,Contract,Project,Period"),
    ("collection_rate", "Collection Rate", "回款率", "已回款相对应收或合同金额的比例。", "collected_amount/receivable_amount", "%", "Customer,Contract,Project,Period"),
    ("overdue_amount", "Overdue Amount", "逾期金额", "已经超过付款期限的应收金额。", "sum(overdue_receivable.amount)", "CNY", "Customer,Contract,Project,Period"),
    ("overdue_ratio", "Overdue Ratio", "逾期比例", "逾期金额占应收金额的比例。", "overdue_amount/receivable_amount", "%", "Customer,Contract,Project,Period"),
    ("aging_days", "Aging Days", "账龄天数", "应收从到期或开票起计算的天数。", "as_of_date-due_date", "day", "Receivable,Customer,Period"),
    ("expected_collection_amount", "Expected Collection Amount", "预计回款金额", "在指定期间预计回收的金额。", "sum(collection_plan.amount)", "CNY", "Customer,Contract,Project,Period"),
    ("fund_occupation_amount", "Fund Occupation Amount", "资金占用金额", "项目或客户占用的企业资金。", "sum(advance+unpaid_cost)", "CNY", "Customer,Project,Contract,Period"),
    ("expense_amount", "Expense Amount", "费用金额", "期间内发生的费用。", "sum(expense.amount)", "CNY", "Enterprise,BusinessGroup,BusinessUnit,Department,Period"),
    ("expense_budget_execution_rate", "Expense Budget Execution Rate", "费用预算执行率", "实际费用相对年度预算的执行比例。", "actual_expense/budget_expense", "%", "Enterprise,BusinessGroup,BusinessUnit,Period"),
    ("expense_budget_variance", "Expense Budget Variance", "费用预算偏差", "实际费用与预算费用的差异。", "actual_expense-budget_expense", "CNY", "Enterprise,BusinessGroup,BusinessUnit,Period"),
    ("salary_expense", "Salary Expense", "薪酬费用", "期间内薪酬费用。", "sum(salary_expense.amount)", "CNY", "Enterprise,BusinessGroup,BusinessUnit,Period"),
    ("salary_expense_ratio", "Salary Expense Ratio", "薪酬费用占比", "薪酬费用占总费用的比例。", "salary_expense/expense_amount", "%", "Enterprise,BusinessGroup,BusinessUnit,Period"),
    ("legal_litigation_expense", "Legal Litigation Expense", "法律诉讼费", "法律诉讼相关费用。", "sum(legal_expense.amount)", "CNY", "Enterprise,Period"),
    ("legal_litigation_expense_ratio", "Legal Litigation Expense Ratio", "法律诉讼费占比", "法律诉讼费占总费用的比例。", "legal_expense/expense_amount", "%", "Enterprise,Period"),
    ("functional_headcount_ratio", "Functional Headcount Ratio", "职能占总人数比", "职能人员占总人数的比例。", "functional_headcount/total_headcount", "%", "Enterprise,Period"),
    ("functional_monthly_salary", "Functional Monthly Salary", "人均月薪酬（职能）", "职能人员平均月薪酬。", "functional_salary/functional_headcount/months", "CNY/person/month", "Enterprise,Period"),
    ("outsourcing_monthly_salary", "Outsourcing Monthly Salary", "人均月薪酬（外包业务）", "外包业务人员平均月薪酬。", "outsourcing_salary/outsourcing_headcount/months", "CNY/person/month", "Enterprise,Period"),
    ("reimbursement_salary_ratio", "Reimbursement Salary Ratio", "日常报销/薪酬", "日常报销占薪酬的比例。", "reimbursement/salary_expense", "%", "Enterprise,Period"),
    ("benchmark_gap", "Benchmark Gap", "对标差距", "企业指标与行业或同业基准的差异。", "actual_metric-benchmark_metric", "mixed", "MetricDefinition,BusinessUnit,Period"),
    ("operating_cash_flow", "Operating Cash Flow", "经营现金流", "经营活动产生的现金流。", "cash_inflow-cash_outflow", "CNY", "Enterprise,BusinessGroup,BusinessUnit,Period"),
    ("cash_flow_net", "Net Cash Flow", "现金流净额", "现金流入减现金流出。", "cash_inflow-cash_outflow", "CNY", "Enterprise,BusinessGroup,BusinessUnit,Period"),
    ("cash_conversion_rate", "Cash Conversion Rate", "现金转化率", "经营收入转化为现金的比例。", "collected_amount/revenue_amount", "%", "Enterprise,BusinessGroup,BusinessUnit,Period"),
]


JOURNEYS = [
    # These are source-bounded candidates, not activated runtime state machines.
    # The deck supports the business themes, but does not define complete entry,
    # exit, ownership, or transition contracts for them.
    ("project_delivery", "Project Delivery Journey", "项目交付 Journey", "Customer", "Project", "围绕材料中项目进展、验收和收入确认线索的候选生命周期。", 17),
    ("collection_risk", "Collection Risk Journey", "回款风险 Journey", "Customer", "Receivable", "围绕材料中未收、逾期、资金占用和回款跟进线索的候选生命周期。", 21),
    ("operating_review", "Operating Review Journey", "经营复盘 Journey", "Enterprise", "BusinessReview", "围绕本次经营分析材料组织分析主题、证据和后续决策的候选生命周期。", 4),
]

JOURNEY_STAGES = {
    "project_delivery": [
        (1, "project_started", "项目启动"), (2, "ready_for_delivery", "采购与准备"),
        (3, "delivery_in_progress", "交付实施"), (4, "acceptance_pending", "阶段验收"),
        (5, "revenue_recognition", "收入确认"), (6, "warranty", "质保"), (7, "closed", "项目关闭"),
    ],
    "collection_risk": [
        (1, "awaiting_payment", "待回款"), (2, "payment_due_soon", "临近到期"),
        (3, "payment_due", "已到期"), (4, "collecting", "催收中"),
        (5, "overdue", "逾期"), (6, "promise_to_pay", "客户承诺"),
        (7, "partially_paid", "部分回款"), (8, "settled", "已结清"),
    ],
    "operating_review": [
        (1, "review_requested", "发起经营复盘"), (2, "topics_confirmed", "确定汇报主题"),
        (3, "snapshot_ready", "准备数据快照"), (4, "analysis_running", "执行经营分析"),
        (5, "management_review", "管理层复核"), (6, "decision_confirmed", "决策确认"),
        (7, "report_published", "发布报告"), (8, "actions_followed_up", "跟踪行动"),
    ],
}

EVENTS = [
    ("opportunity_created", "Opportunity Created", "商机创建", "CRM 中创建商机。"),
    ("contract_signed", "Contract Signed", "合同签署", "合同完成签署。"),
    ("project_started", "Project Started", "项目启动", "项目进入执行。"),
    ("milestone_completed", "Milestone Completed", "里程碑完成", "项目里程碑完成。"),
    ("delivery_delayed", "Delivery Delayed", "交付延期", "交付超过计划时间。"),
    ("acceptance_completed", "Acceptance Completed", "验收完成", "客户完成验收。"),
    ("revenue_recognized", "Revenue Recognized", "收入确认", "财务确认收入。"),
    ("invoice_issued", "Invoice Issued", "发票开具", "合同对应发票开具。"),
    ("payment_due", "Payment Due", "付款到期", "达到约定付款日期。"),
    ("payment_overdue", "Payment Overdue", "回款逾期", "超过付款期限仍未回款。"),
    ("payment_received", "Payment Received", "收到回款", "收到客户回款。"),
    ("forecast_updated", "Forecast Updated", "预测更新", "经营预测被更新。"),
    ("budget_variance_detected", "Budget Variance Detected", "发现预算偏差", "实际与预算产生显著偏差。"),
    ("review_requested", "Review Requested", "发起经营复盘", "发起指定期间的经营复盘。"),
    ("decision_confirmed", "Decision Confirmed", "决策确认", "管理层确认决策。"),
    ("report_published", "Report Published", "报告发布", "HTML/PPT/看板产物发布。"),
    ("action_closed", "Action Closed", "行动关闭", "整改行动完成并经验证。"),
]


TRACKS = [
    ("track_overseas", "出海业务", "Overseas Business", 13, "观察到", "PPT Q3 战略赛道分析"),
    ("track_compute", "算力业务", "Computing Power Business", 13, "观察到", "PPT Q3 战略赛道分析"),
    ("track_domestic", "国产化替代", "Domestic Substitution", 13, "观察到", "PPT Q3 战略赛道分析"),
    ("track_ai", "AI业务", "AI Business", 13, "观察到", "PPT Q3 战略赛道分析"),
]

INSTANCE_SEEDS = [
    ("enterprise_huasheng", "Enterprise", "华胜天成", "企业主体", "PPT全文", "观察到"),
    ("track_overseas", "BusinessTrack", "出海业务", "Q3战略赛道", "PPT 13-15", "观察到"),
    ("track_compute", "BusinessTrack", "算力业务", "Q3战略赛道", "PPT 13-15", "观察到"),
    ("track_domestic", "BusinessTrack", "国产化替代", "Q3战略赛道", "PPT 13-15", "观察到"),
    ("track_ai", "BusinessTrack", "AI业务", "Q3战略赛道", "PPT 13-15", "观察到"),
    ("customer_beijing_bank", "Customer", "北京银行", "重点客户/遗留项目客户", "PPT 17", "观察到"),
    ("customer_yangzhou", "Customer", "扬州客户", "回款风险客户", "PPT 21", "观察到"),
    ("customer_ningbo", "Customer", "宁波客户", "资金占用和验收风险客户", "PPT 21", "观察到"),
    ("project_park", "Project", "园区项目专项", "多个项目并行推进", "PPT 18", "观察到"),
    ("project_national_tax", "Project", "国税国产化替代项目", "保留项目和新机会联动", "PPT 22", "观察到"),
    ("project_regional_platform", "Project", "区域平台大额垫资项目", "大额合同、逾期和资金占用", "PPT 19", "观察到"),
    ("review_h1_2026", "BusinessReview", "2026 H1 经分会", "本次经营分析事项", "PPT 1-54", "观察到"),
]

FACTS = [
    ("metric_achievement", "Enterprise", "华胜天成", "contract_amount", 1360000000, None, "CNY", "2026 H1", 25, "H1合同额 13.6亿", "manual_from_review", 0.86),
    ("metric_achievement", "Enterprise", "华胜天成", "revenue_amount", 1170000000, None, "CNY", "2026 H1", 25, "H1收入 11.7亿", "manual_from_review", 0.86),
    ("metric_achievement", "Enterprise", "华胜天成", "net_profit", -10510000, None, "CNY", "2026 H1", 25, "H1净亏损 1,051万", "manual_from_review", 0.86),
    ("metric_forecast", "Enterprise", "华胜天成", "contract_amount", 4840000000, None, "CNY", "2026 1-9 forecast", 25, "1-9合同预测 48.4亿", "manual_from_review", 0.82),
    ("metric_forecast", "Enterprise", "华胜天成", "revenue_amount", 2110000000, None, "CNY", "2026 1-9 forecast", 25, "1-9收入预测 21.1亿", "manual_from_review", 0.82),
    ("metric_forecast", "Enterprise", "华胜天成", "contract_achievement_rate", 73, None, "%", "2026 annual forecast", 25, "合同预算达成约73%", "manual_from_review", 0.78),
    ("metric_forecast", "Enterprise", "华胜天成", "revenue_achievement_rate", 44.7, None, "%", "2026 annual forecast", 25, "收入预算达成约44.7%", "manual_from_review", 0.78),
    ("metric_forecast", "Enterprise", "华胜天成", "profit_achievement_rate", 6.6, None, "%", "2026 annual forecast", 25, "利润预算达成约6.6%", "manual_from_review", 0.78),
    ("metric_track", "BusinessTrack", "出海业务", "track_opportunity_amount", 1303000000, None, "CNY", "2026 Q3", 13, "Q3出海商机约13.03亿", "manual_from_review", 0.82),
    ("metric_track", "BusinessTrack", "出海业务", "track_opportunity_share", 42.8, None, "%", "2026 Q3", 13, "Q3出海商机占比约42.8%", "manual_from_review", 0.82),
    ("metric_track", "BusinessTrack", "算力业务", "track_opportunity_amount", 1273000000, None, "CNY", "2026 Q3", 13, "Q3算力商机约12.73亿", "manual_from_review", 0.82),
    ("metric_track", "算力业务", "算力业务", "track_opportunity_share", 41.9, None, "%", "2026 Q3", 13, "Q3算力商机占比约41.9%", "manual_from_review", 0.82),
    ("metric_track", "BusinessTrack", "国产化替代", "track_opportunity_amount", 346000000, None, "CNY", "2026 Q3", 13, "Q3国产化替代商机约3.46亿", "manual_from_review", 0.8),
    ("metric_track", "BusinessTrack", "AI业务", "track_opportunity_amount", 120000000, None, "CNY", "2026 Q3", 13, "Q3 AI商机约1.20亿", "manual_from_review", 0.8),
    ("metric_collection", "Enterprise", "华胜天成", "collection_rate", 76, None, "%", "2026 H1/重点回款", 21, "整体回款进度约76%", "manual_from_review", 0.86),
    ("metric_collection", "Customer", "扬州客户", "overdue_amount", 12300000, None, "CNY", "2026 H1", 21, "扬州逾期约1230万", "manual_from_review", 0.84),
    ("metric_collection", "Customer", "宁波客户", "fund_occupation_amount", 9230000, None, "CNY", "2026 H1", 21, "宁波资金占用约923万", "manual_from_review", 0.84),
    ("metric_collection", "BusinessReview", "扬州+宁波合计（重点回款范围）", "overdue_amount", 22230000, None, "CNY", "2026 H1", 21, "扬州、宁波合计逾期约2223万；不能归属于香江单一客户", "manual_from_review", 0.75),
    ("metric_cashflow", "Enterprise", "华胜天成", "operating_cash_flow", -374000000, None, "CNY", "2026 H1", 47, "经营性净额 -3.74亿", "vision_ocr_verified", 0.9),
    ("metric_cashflow", "Enterprise", "华胜天成", "cash_flow_net", -288000000, None, "CNY", "2026 H1", 47, "现金流净额 -2.88亿", "vision_ocr_verified", 0.9),
    ("metric_cashflow", "Enterprise", "华胜天成", "cash_flow_net", 122000000, None, "CNY", "2026-06", 47, "6月单月现金净流入约1.22亿", "vision_ocr_verified", 0.88),
    ("metric_cashflow", "BusinessGroup", "10个BG合计", "collected_amount", 1341000000, None, "CNY", "2026 H1", 48, "10个BG合计收款13.41亿", "vision_ocr_verified", 0.9),
    ("metric_cashflow", "BusinessGroup", "10个BG合计", "operating_cash_flow", -351000000, None, "CNY", "2026 H1", 48, "10个BG经营净现金流 -3.51亿", "vision_ocr_verified", 0.9),
    ("metric_expense", "Enterprise", "华胜天成", "expense_amount", 171870000, None, "CNY", "2026 H1", 49, "1-6月累计总费用 17,187.0万", "vision_ocr_verified", 0.94),
    ("metric_expense", "Enterprise", "华胜天成", "expense_budget_execution_rate", 40.7, None, "%", "2026 H1", 49, "年度预算执行率 40.7%", "vision_ocr_verified", 0.94),
    ("metric_expense", "Enterprise", "华胜天成", "salary_expense", 154893000, None, "CNY", "2026 H1", 50, "全口径薪酬 15,489.3万", "vision_ocr_verified", 0.92),
    ("metric_expense", "Enterprise", "华胜天成", "salary_expense_ratio", 90.1, None, "%", "2026 H1", 52, "薪酬占总费用 90.1%", "vision_ocr_verified", 0.94),
    ("metric_expense", "Enterprise", "华胜天成", "legal_litigation_expense", 3674000, None, "CNY", "2026 H1", 50, "法律诉讼费 367.4万", "vision_ocr_verified", 0.94),
    ("metric_expense", "Enterprise", "华胜天成", "legal_litigation_expense_ratio", 2.14, None, "%", "2026 H1", 52, "法律诉讼费占总费用 2.14%", "vision_ocr_verified", 0.94),
    ("metric_expense", "Enterprise", "华胜天成", "functional_headcount_ratio", 8.7, None, "%", "2026 H1", 52, "职能占总人数比 8.7%", "vision_ocr_verified", 0.94),
    ("metric_expense", "Enterprise", "华胜天成", "functional_monthly_salary", 30500, None, "CNY/person/month", "2026 H1", 52, "人均月薪酬（职能）3.05万", "vision_ocr_verified", 0.92),
    ("metric_expense", "Enterprise", "华胜天成", "outsourcing_monthly_salary", 19400, None, "CNY/person/month", "2026 H1", 52, "人均月薪酬（外包业务）1.94万", "vision_ocr_verified", 0.92),
    ("metric_expense", "Enterprise", "华胜天成", "reimbursement_salary_ratio", 3.6, None, "%", "2026 H1", 52, "日常报销/薪酬 3.6%", "vision_ocr_verified", 0.92),
    ("metric_bu", "BusinessGroup", "某BG", "contract_amount", 130000000, None, "CNY", "2026 H1", 37, "BG上半年合同额约1.3亿", "direct_text", 0.92),
    ("metric_bu", "BusinessGroup", "某BG", "revenue_amount", 83000000, None, "CNY", "2026 H1", 37, "BG上半年收入约0.83亿", "direct_text", 0.92),
    ("metric_bu", "BusinessGroup", "某BG", "net_profit", 1510000, None, "CNY", "2026 H1", 37, "BG上半年净利润约151万", "direct_text", 0.92),
    ("metric_bu", "BusinessGroup", "某BG", "profit_achievement_rate", 41.1, None, "%", "2026 1-9", 37, "BG 1-9月利润达成约41.1%", "direct_text", 0.92),
    ("metric_bu", "BusinessGroup", "某BG", "new_signing_amount", 71880000, None, "CNY", "2026 Q3", 37, "Q3新增新签约7188万", "direct_text", 0.92),
]


def sha256(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as handle:
        for block in iter(lambda: handle.read(1024 * 1024), b""):
            digest.update(block)
    return digest.hexdigest()


def clean_text(value: str) -> str:
    return " ".join(value.replace("\n", " ").split())


def extract_pages(prs: Presentation):
    pages = []
    for page_no, slide in enumerate(prs.slides, 1):
        texts = []
        table_cells = []
        image_count = 0
        for shape in slide.shapes:
            if getattr(shape, "has_text_frame", False):
                value = clean_text(shape.text)
                if value:
                    texts.append(value)
            if getattr(shape, "has_table", False):
                for row in shape.table.rows:
                    row_values = [clean_text(cell.text) for cell in row.cells]
                    table_cells.append(row_values)
            if shape.shape_type == 13:  # picture
                image_count += 1
        pages.append({
            "page_no": page_no,
            "text": "\n".join(texts),
            "table_cells": table_cells,
            "image_count": image_count,
            "extraction_status": "text_and_table" if texts or table_cells else "image_only",
        })
    return pages


def create_schema(conn: sqlite3.Connection):
    conn.executescript(
        """
        PRAGMA foreign_keys = ON;
        CREATE TABLE source_document (
          id INTEGER PRIMARY KEY,
          path TEXT NOT NULL,
          title TEXT NOT NULL,
          sha256 TEXT NOT NULL,
          extracted_at TEXT NOT NULL,
          page_count INTEGER NOT NULL
        );
        CREATE TABLE source_page (
          id INTEGER PRIMARY KEY,
          document_id INTEGER NOT NULL REFERENCES source_document(id),
          page_no INTEGER NOT NULL,
          raw_text TEXT NOT NULL DEFAULT '',
          table_json TEXT NOT NULL DEFAULT '[]',
          image_count INTEGER NOT NULL DEFAULT 0,
          extraction_status TEXT NOT NULL,
          UNIQUE(document_id, page_no)
        );
        CREATE TABLE object_type (
          id TEXT PRIMARY KEY,
          name_en TEXT NOT NULL,
          name_zh TEXT NOT NULL,
          category TEXT NOT NULL,
          description TEXT NOT NULL,
          evidence_class TEXT NOT NULL DEFAULT 'proposed'
        );
        CREATE TABLE object_instance (
          id TEXT PRIMARY KEY,
          object_type_id TEXT NOT NULL REFERENCES object_type(id),
          label TEXT NOT NULL,
          description TEXT NOT NULL,
          source_ref TEXT NOT NULL,
          evidence_class TEXT NOT NULL,
          source_page_id INTEGER REFERENCES source_page(id),
          properties_json TEXT NOT NULL DEFAULT '{}'
        );
        CREATE TABLE relation_definition (
          id INTEGER PRIMARY KEY,
          name_en TEXT NOT NULL,
          name_zh TEXT NOT NULL,
          domain_types TEXT NOT NULL,
          range_types TEXT NOT NULL,
          description TEXT NOT NULL,
          evidence_class TEXT NOT NULL DEFAULT 'proposed'
        );
        CREATE TABLE object_link (
          id INTEGER PRIMARY KEY,
          relation_id INTEGER NOT NULL REFERENCES relation_definition(id),
          source_instance_id TEXT NOT NULL REFERENCES object_instance(id),
          target_instance_id TEXT NOT NULL REFERENCES object_instance(id),
          source_page_id INTEGER REFERENCES source_page(id),
          evidence_class TEXT NOT NULL DEFAULT 'inferred'
        );
        CREATE TABLE metric_definition (
          id TEXT PRIMARY KEY,
          name_en TEXT NOT NULL,
          name_zh TEXT NOT NULL,
          description TEXT NOT NULL,
          formula TEXT NOT NULL,
          unit TEXT NOT NULL,
          dimensions_json TEXT NOT NULL,
          evidence_class TEXT NOT NULL DEFAULT 'proposed'
        );
        CREATE TABLE metric_observation (
          id INTEGER PRIMARY KEY,
          metric_id TEXT NOT NULL REFERENCES metric_definition(id),
          subject_type TEXT NOT NULL,
          subject_label TEXT NOT NULL,
          value_num REAL,
          value_text TEXT,
          unit TEXT NOT NULL,
          period TEXT NOT NULL,
          source_page_id INTEGER REFERENCES source_page(id),
          excerpt TEXT NOT NULL,
          extraction_method TEXT NOT NULL,
          confidence REAL NOT NULL
        );
        CREATE TABLE journey_definition (
          id TEXT PRIMARY KEY,
          name_en TEXT NOT NULL,
          name_zh TEXT NOT NULL,
          subject_type TEXT NOT NULL,
          tracked_object_type TEXT NOT NULL,
          description TEXT NOT NULL,
          source_page_id INTEGER REFERENCES source_page(id),
          evidence_class TEXT NOT NULL DEFAULT 'proposed'
        );
        CREATE TABLE journey_stage (
          id INTEGER PRIMARY KEY,
          journey_id TEXT NOT NULL REFERENCES journey_definition(id),
          stage_order INTEGER NOT NULL,
          stage_key TEXT NOT NULL,
          name_zh TEXT NOT NULL,
          entry_event TEXT,
          exit_event TEXT,
          UNIQUE(journey_id, stage_order)
        );
        CREATE TABLE event_definition (
          id TEXT PRIMARY KEY,
          name_en TEXT NOT NULL,
          name_zh TEXT NOT NULL,
          description TEXT NOT NULL,
          evidence_class TEXT NOT NULL DEFAULT 'proposed'
        );
        CREATE TABLE evidence_record (
          id INTEGER PRIMARY KEY,
          kind TEXT NOT NULL,
          source_page_id INTEGER REFERENCES source_page(id),
          excerpt TEXT NOT NULL,
          evidence_class TEXT NOT NULL,
          confidence REAL NOT NULL
        );
        CREATE INDEX idx_observation_metric ON metric_observation(metric_id);
        CREATE INDEX idx_observation_subject ON metric_observation(subject_type, subject_label);
        CREATE INDEX idx_page_document ON source_page(document_id, page_no);
        CREATE INDEX idx_link_source ON object_link(source_instance_id);
        CREATE INDEX idx_link_target ON object_link(target_instance_id);
        """
    )


def page_id_by_no(conn: sqlite3.Connection, page_no: int):
    row = conn.execute("SELECT id FROM source_page WHERE page_no = ?", (page_no,)).fetchone()
    return row[0] if row else None


def build(ppt_path: Path, db_path: Path, ocr_json: Path | None = None):
    ppt_path = ppt_path.expanduser().resolve()
    db_path = db_path.expanduser().resolve()
    if not ppt_path.exists():
        raise FileNotFoundError(ppt_path)
    db_path.parent.mkdir(parents=True, exist_ok=True)
    if db_path.exists():
        db_path.unlink()

    prs = Presentation(str(ppt_path))
    pages = extract_pages(prs)
    ocr_by_page = {}
    if ocr_json and ocr_json.exists():
        raw_ocr = json.loads(ocr_json.read_text(encoding="utf-8"))
        for path, text in raw_ocr.items():
            match = re.search(r"slide-(\d+)\.jpg$", path)
            if match and text.strip():
                ocr_by_page[int(match.group(1))] = clean_text(text)
    conn = sqlite3.connect(db_path)
    conn.row_factory = sqlite3.Row
    try:
        create_schema(conn)
        now = datetime.now(timezone.utc).isoformat()
        doc_id = conn.execute(
            "INSERT INTO source_document(path,title,sha256,extracted_at,page_count) VALUES (?,?,?,?,?)",
            (str(ppt_path), ppt_path.name, sha256(ppt_path), now, len(pages)),
        ).lastrowid
        for page in pages:
            ocr_text = ocr_by_page.get(page["page_no"], "")
            combined_text = page["text"]
            if ocr_text:
                combined_text = f"{combined_text}\n--- Vision OCR ---\n{ocr_text}" if combined_text else ocr_text
            status = page["extraction_status"]
            if ocr_text:
                status = "text_and_vision_ocr" if page["text"] else "vision_ocr"
            conn.execute(
                "INSERT INTO source_page(document_id,page_no,raw_text,table_json,image_count,extraction_status) VALUES (?,?,?,?,?,?)",
                (doc_id, page["page_no"], combined_text, json.dumps(page["table_cells"], ensure_ascii=False), page["image_count"], status),
            )

        for object_id, name_zh, category, description in OBJECT_TYPES:
            conn.execute("INSERT INTO object_type VALUES (?,?,?,?,?,?)", (object_id, object_id, name_zh, category, description, "proposed"))
        for name_en, name_zh, domain, range_, description in RELATIONS:
            conn.execute("INSERT INTO relation_definition(name_en,name_zh,domain_types,range_types,description) VALUES (?,?,?,?,?)", (name_en, name_zh, domain, range_, description))
        relation_ids = {row["name_en"]: row["id"] for row in conn.execute("SELECT id,name_en FROM relation_definition")}
        for key, name_en, name_zh, description, formula, unit, dimensions in METRICS:
            conn.execute("INSERT INTO metric_definition VALUES (?,?,?,?,?,?,?,?)", (key, name_en, name_zh, description, formula, unit, json.dumps(dimensions.split(","), ensure_ascii=False), "proposed"))
        for key, name_en, name_zh, subject_type, tracked_type, description, source_page in JOURNEYS:
            conn.execute("INSERT INTO journey_definition VALUES (?,?,?,?,?,?,?,?)", (key, name_en, name_zh, subject_type, tracked_type, description, page_id_by_no(conn, source_page), "proposed"))
            for order, stage_key, stage_name in JOURNEY_STAGES[key]:
                conn.execute("INSERT INTO journey_stage(journey_id,stage_order,stage_key,name_zh) VALUES (?,?,?,?)", (key, order, stage_key, stage_name))
        for key, name_en, name_zh, description in EVENTS:
            conn.execute("INSERT INTO event_definition VALUES (?,?,?,?,?)", (key, name_en, name_zh, description, "proposed"))
        for instance_id, object_type, label, description, source_ref, evidence_class in INSTANCE_SEEDS:
            page_match = re.search(r"(\d+)", source_ref)
            source_page = page_id_by_no(conn, int(page_match.group(1))) if page_match else None
            conn.execute("INSERT INTO object_instance VALUES (?,?,?,?,?,?,?,?)", (instance_id, object_type, label, description, source_ref, evidence_class, source_page, "{}"))

        # A small, explicit instance graph.  Unresolved objects stay in the
        # source evidence instead of being invented from a slide image.
        links = [
            # The only material-supported instance link kept here is the
            # inferred enterprise -> anonymous BG roll-up.  The deck does
            # not establish the other cross-object identities.
            ("contains", "enterprise_huasheng", "business_group_h1"),
        ]
        # BusinessGroup is present as a deliberately inferred instance because
        # the deck reports BG-level figures without a stable BG name.
        conn.execute("INSERT INTO object_instance VALUES (?,?,?,?,?,?,?,?)", ("business_group_h1", "BusinessGroup", "PPT中的BG经营单元", "PPT中出现BG级经营数据，但未提供稳定名称。", "PPT 37", "推断出", page_id_by_no(conn, 37), "{}"))
        for relation_name, source_id, target_id in links:
            conn.execute("INSERT INTO object_link(relation_id,source_instance_id,target_instance_id,source_page_id,evidence_class) VALUES (?,?,?,?,?)", (relation_ids[relation_name], source_id, target_id, page_id_by_no(conn, 37), "推断出"))

        for _kind, subject_type, subject_label, metric_key, value_num, value_text, unit, period, page_no, excerpt, method, confidence in FACTS:
            conn.execute("INSERT INTO metric_observation(metric_id,subject_type,subject_label,value_num,value_text,unit,period,source_page_id,excerpt,extraction_method,confidence) VALUES (?,?,?,?,?,?,?,?,?,?,?)", (metric_key, subject_type, subject_label, value_num, value_text, unit, period, page_id_by_no(conn, page_no), excerpt, method, confidence))
            conn.execute("INSERT INTO evidence_record(kind,source_page_id,excerpt,evidence_class,confidence) VALUES (?,?,?,?,?)", (method, page_id_by_no(conn, page_no), excerpt, "直接观察" if method == "direct_text" else "人工整理", confidence))

        # Every slide is an evidence-bearing page, including image-only pages.
        for page in pages:
            if page["page_no"] in ocr_by_page:
                conn.execute("INSERT INTO evidence_record(kind,source_page_id,excerpt,evidence_class,confidence) VALUES (?,?,?,?,?)", ("vision_ocr", page_id_by_no(conn, page["page_no"]), ocr_by_page[page["page_no"]][:4000], "OCR原文", 0.72))
            elif page["extraction_status"] == "image_only":
                conn.execute("INSERT INTO evidence_record(kind,source_page_id,excerpt,evidence_class,confidence) VALUES (?,?,?,?,?)", ("slide_image", page_id_by_no(conn, page["page_no"]), f"第{page['page_no']}页为图片型页面，保留原始页面索引。", "原始证据", 1.0))
        conn.commit()
        counts = {table: conn.execute(f"SELECT COUNT(*) FROM {table}").fetchone()[0] for table in ["source_page", "object_type", "relation_definition", "metric_definition", "metric_observation", "journey_definition", "journey_stage", "event_definition", "evidence_record"]}
        assert counts["source_page"] == len(pages)
        assert counts["object_type"] == len(OBJECT_TYPES)
        assert counts["journey_definition"] == len(JOURNEYS)
        assert counts["metric_observation"] == len(FACTS)
        return counts
    finally:
        conn.close()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--ppt", type=Path, default=DEFAULT_PPT)
    parser.add_argument("--db", type=Path, default=DEFAULT_DB)
    parser.add_argument("--ocr-json", type=Path, default=DEFAULT_OCR_JSON)
    args = parser.parse_args()
    counts = build(args.ppt, args.db, args.ocr_json)
    print(json.dumps({"db": str(args.db.resolve()), "counts": counts}, ensure_ascii=False, indent=2))


if __name__ == "__main__":
    main()
