# T-011 — 智能底座接口契约

> **Task ID:** T-011  
> **Created:** 2026-06-12  
> **Status:** proposed  
> **Consumer:** apps/web-pc — AiFoundationView  
> **Web Owner:** Web Agent  
> **Backend Owner:** Backend Agent  

---

## 概述

智能底座页面：只读展示从 Claw 平台同步的 AI 模型注册表、推理追踪、能力×模型绑定。

---

## F-01: GET /api/cognitive/ai-foundation/summary

总览条统计数据。

### Response 200:

```json
{
  "model_total": 5,
  "model_online": 4,
  "model_offline": 1,
  "binding_count": 8,
  "today_calls": 12438,
  "success_rate": 99.2
}
```

---

## F-02: GET /api/cognitive/ai-foundation/models

模型注册表列表。

### Response 200:

```json
{
  "models": [
    {
      "id": "claude-sonnet-4-6",
      "name": "Claude Sonnet 4.6",
      "provider": "Anthropic",
      "model_type": "LLM",
      "status": "online",
      "capabilities": ["对话", "实体识别", "文档解析", "Schema映射"],
      "stats": {
        "today_calls": 5820,
        "avg_latency_ms": 1400,
        "success_rate": 99.5
      },
      "last_synced": "10 分钟前"
    },
    {
      "id": "qwen-2.5-72b",
      "name": "Qwen 2.5 72B",
      "provider": "Alibaba",
      "model_type": "LLM",
      "status": "offline",
      "offline_reason": "实例缩容 · 等待 Claw 重新调度",
      "capabilities": ["异常检测", "数值推理"],
      "stats": {
        "today_calls": 0,
        "avg_latency_ms": null,
        "success_rate": null
      },
      "last_synced": "2 天前"
    }
  ],
  "total": 5
}
```

---

## F-03: GET /api/cognitive/ai-foundation/models/{id}

单模型详情。

### Response 200:

```json
{
  "id": "claude-sonnet-4-6",
  "name": "Claude Sonnet 4.6",
  "provider": "Anthropic",
  "model_type": "LLM",
  "model_version": "claude-sonnet-4-6-20250611",
  "status": "online",
  "offline_reason": null,
  "param_scale": "Mid-size",
  "context_window": "200K tokens",
  "capabilities": ["对话", "实体识别", "文档解析", "Schema映射"],
  "stats": {
    "today_calls": 5820,
    "avg_latency_ms": 1400,
    "success_rate": 99.5,
    "token_consumed": "1.4M"
  },
  "last_synced": "10 分钟前",
  "bound_capabilities": [
    { "capability": "实体识别", "role": "primary", "scenario": "知识抽取" },
    { "capability": "业务对话", "role": "primary", "scenario": "FDE 交互" }
  ]
}
```

---

## F-04: GET /api/cognitive/ai-foundation/bindings

能力×模型绑定列表。

### Response 200:

```json
{
  "bindings": [
    {
      "capability": "实体识别",
      "primary_model": "claude-sonnet-4-6",
      "primary_model_name": "Claude Sonnet 4.6",
      "fallback_model": "gpt-4o",
      "fallback_model_name": "GPT-4o",
      "scenario": "知识抽取",
      "status": "running"
    },
    {
      "capability": "异常检测",
      "primary_model": "qwen-2.5-72b",
      "primary_model_name": "Qwen 2.5 72B",
      "fallback_model": null,
      "fallback_model_name": null,
      "scenario": "指标告警",
      "status": "fallback"
    }
  ],
  "total": 8
}
```

status 枚举: `running` | `fallback` | `pending` | `unavailable`

---

## F-05: GET /api/cognitive/ai-foundation/traces/today

今日推理追踪汇总。

### Response 200:

```json
{
  "total_calls": 12438,
  "total_calls_delta_pct": 8.2,
  "avg_latency_ms": 1800,
  "avg_latency_p99_ms": 4200,
  "success_rate": 99.2,
  "failure_count": 102,
  "token_consumed": "3.2M",
  "budget_usage_pct": 60
}
```

---

## Backend TODO

| # | 接口 | 优先级 | 描述 |
|---|------|--------|------|
| F-01 | `GET /api/cognitive/ai-foundation/summary` | high | 总览条 |
| F-02 | `GET /api/cognitive/ai-foundation/models` | high | 模型列表 |
| F-03 | `GET /api/cognitive/ai-foundation/models/{id}` | high | 模型详情 |
| F-04 | `GET /api/cognitive/ai-foundation/bindings` | high | 能力绑定表 |
| F-05 | `GET /api/cognitive/ai-foundation/traces/today` | high | 推理追踪 |
