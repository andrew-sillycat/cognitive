package cognitive

import foundryoag "dintal.io/harvest/foundry/oag"

// OAGClient 抽象 [事实消费] business_graph_query 的最小依赖。
// 与 reasoning 包的同名接口形态对齐，但分别声明 — 不让 cognitive 反向依赖 reasoning。
// 确认仓内外无消费者后随 cognitive 兼容层整体删除。
type OAGClient = foundryoag.Client
