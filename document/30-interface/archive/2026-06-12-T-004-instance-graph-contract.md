# T-004 — 实例图谱 Backend Contract

> **Task ID:** T-004-instance-graph  
> **Created:** 2026-06-12  
> **Status:** proposed  
> **Consumer:** apps/web-pc — 实例图谱页面 (InstanceGraphView)  
> **Web Owner:** Web Agent  
> **Backend Owner:** Backend Agent  

---

## 概述

实例图谱页面展示 **本体 → 实例 → 属性值 → 文件集** 的多层力导向知识图谱。
用户可以：搜索、按域/层级/关系筛选、拖拽节点、缩放、点击查看 360° 详情。

需要一个接口返回图谱的完整节点和连线数据。

---

## 一、GET /api/cognitive/instance-graph

返回实例级知识图谱数据（本体+实例+属性值+文件集+连线）。

### Query Parameters

| Param | Type | Default | Description |
|-------|------|---------|-------------|
| `domain` | string | `all` | 按认知域筛选（如 `客户域`），`all` 返回全部 |
| `entity_type` | string | - | 限定某个实体类型的实例子图 |
| `depth` | int | `2` | 从实例展开的深度（1=仅实例，2=含属性值，3=含文件集子文件） |
| `limit` | int | `50` | 最大返回节点数（防止大图卡顿） |

### Response 200

```json
{
  "nodes": [
    {
      "id": "T:Company",
      "label": "企业",
      "type": "onto",
      "domain": "客户域",
      "color": "#2d5ba0",
      "r": 24,
      "description": "企业实体类型",
      "instance_count": 156,
      "cognition_count": 12,
      "api_name": "Company"
    },
    {
      "id": "I:catl",
      "label": "宁德时代",
      "type": "inst",
      "domain": "客户域",
      "color": "#0d4c40",
      "r": 15,
      "full_name": "宁德时代新能源科技股份有限公司",
      "entity_type": "企业",
      "quality": "verified",
      "health": 87,
      "properties": [
        { "key": "注册资本", "value": "¥24.4亿", "source": "工商数据", "confidence": 0.99, "is_warning": false },
        { "key": "信用等级", "value": "AAA", "source": "专家评定", "confidence": 0.72, "is_warning": true }
      ],
      "relations": [
        { "direction": "outgoing", "target": "动力电池", "name": "供应" },
        { "direction": "incoming", "target": "赣锋锂业", "name": "供给" }
      ]
    },
    {
      "id": "P:capital",
      "label": "24.4亿",
      "type": "prop",
      "domain": "客户域",
      "color": "#9b6b3d",
      "r": 7,
      "property_key": "注册资本",
      "value": "¥24.4亿",
      "owner_label": "宁德时代",
      "source": "工商数据",
      "confidence": 0.99,
      "quality": "verified"
    },
    {
      "id": "A:documents",
      "label": "客户文档",
      "type": "asset",
      "domain": "客户域",
      "color": "#7c3aed",
      "r": 10,
      "property_key": "documents",
      "owner_label": "宁德时代",
      "media_type": "document",
      "coverage": "3/4",
      "required_tags": ["合同", "营业执照", "协议", "资质证书"],
      "files": [
        {
          "tag": "合同",
          "name": "2025年度供货合同.pdf",
          "status": "extracted",
          "can_download": true
        },
        {
          "tag": "营业执照",
          "name": "营业执照扫描件.jpg",
          "status": "verified",
          "can_download": true
        }
      ]
    }
  ],
  "links": [
    { "source": "T:Company", "target": "I:catl", "label": null, "kind": "type_instance" },
    { "source": "I:catl", "target": "I:battery", "label": "供应", "kind": "relation" },
    { "source": "I:catl", "target": "P:capital", "label": null, "kind": "has_property" },
    { "source": "I:catl", "target": "A:documents", "label": "文件集", "kind": "has_asset" }
  ],
  "domains": [
    { "name": "客户域", "color": "#0d4c40", "instance_count": 3 },
    { "name": "产品域", "color": "#2d5ba0", "instance_count": 1 },
    { "name": "供应链域", "color": "#9b6b3d", "instance_count": 2 }
  ],
  "total_nodes": 19,
  "total_links": 24
}
```

### Node Types

| type | 说明 | 颜色 | r 范围 |
|------|------|------|--------|
| `onto` | 本体/实体类型 | `#2d5ba0` | 20-24 |
| `inst` | 实体实例 | `#0d4c40` | 12-16 |
| `prop` | 属性值 | `#9b6b3d` (verified) / `#d89a25` (pending) | 6-8 |
| `asset` | 文件集属性 (asset_set) | `#7c3aed` | 9-10 |

### Link Kinds

| kind | 说明 | 样式 |
|------|------|------|
| `type_instance` | 本体包含实例 | 细线 #9b6b3d 20% |
| `relation` | 实例间业务关系（带 label） | 粗线 #0d4c40 50% |
| `has_property` | 实例拥有属性值 | 细线 #9b6b3d 20% |
| `has_asset` | 实例拥有文件集 | 细线带 label "文件集" |

---

## 二、GET /api/cognitive/instance-graph/{instanceId}/detail

点击实例节点时获取 360° 详情（更完整的属性 + 关系 + 文件集）。

> 注：如果 §1 的 `nodes[]` 已包含足够详情（properties + relations + files），前端可直接使用，不需要额外请求。Backend 可选择是否实现此端点。

### Response 200 (inst 类型)

```json
{
  "id": "I:catl",
  "label": "宁德时代",
  "full_name": "宁德时代新能源科技股份有限公司",
  "entity_type": "Company",
  "domain": "客户域",
  "quality": "verified",
  "health": 87,
  "properties": [
    { "key": "注册资本", "value": "¥24.4亿", "source": "工商数据", "confidence": 0.99, "is_warning": false },
    { "key": "法定代表人", "value": "曾毓群", "source": "工商数据", "confidence": 0.99, "is_warning": false },
    { "key": "信用等级", "value": "AAA △", "source": "专家评定", "confidence": 0.72, "is_warning": true },
    { "key": "年营收", "value": "¥3526亿", "source": "年报", "confidence": 0.85, "is_warning": true },
    { "key": "成立日期", "value": "2011-12-16", "source": "工商", "confidence": 0.99, "is_warning": false },
    { "key": "主营", "value": "动力电池", "source": "CRM", "confidence": 0.99, "is_warning": false }
  ],
  "relations": [
    { "direction": "outgoing", "target": "动力电池", "name": "供应" },
    { "direction": "incoming", "target": "赣锋锂业", "name": "供给" },
    { "direction": "incoming", "target": "天齐锂业", "name": "供给" }
  ],
  "assets": [
    {
      "id": "A:documents",
      "property_key": "documents",
      "label": "客户文档",
      "media_type": "document",
      "coverage": "3/4",
      "required_tags": ["合同", "营业执照", "协议", "资质证书"],
      "files": [
        { "tag": "合同", "name": "2025年度供货合同.pdf", "status": "extracted", "can_download": true },
        { "tag": "营业执照", "name": "营业执照扫描件.jpg", "status": "verified", "can_download": true },
        { "tag": "协议", "name": "售后服务协议.pdf", "status": "pending", "can_download": false }
      ]
    }
  ]
}
```

---

## 三、POST /api/cognitive/instance-graph/files/{fileId}/download-url

获取文件下载签名 URL（仅有权限的文件可下载）。

### Response 200

```json
{
  "url": "https://storage.example.com/signed/...",
  "expires_in": 300
}
```

### Response 403

```json
{ "message": "no permission to download this file" }
```

---

## 四、Backend TODO

| # | 接口 | 优先级 | 描述 |
|---|------|--------|------|
| D-01 | `GET /api/cognitive/instance-graph` | high | 实例级知识图谱（本体+实例+属性+文件集+连线+域） |
| D-02 | `GET /api/cognitive/instance-graph/{instanceId}/detail` | low | 实例 360° 详情（可选，如果 D-01 nodes 已含足够数据则不需要） |
| D-03 | `POST /api/cognitive/instance-graph/files/{fileId}/download-url` | low | 文件下载签名 URL |

**数据来源建议：**
- `onto` 节点 → 从 model pack entity-type 列表
- `inst` 节点 → 从 instance store（已有实例数据）
- `prop` 节点 → 从 instance 的 property values
- `asset` 节点 → 从 asset binding + file store
- `relation` links → 从 relation store（已有实例间关系）
- `type_instance` links → entity-type → instances 映射
- `has_property` / `has_asset` links → instance → property/asset 关联

---

## 五、前端消费方式

```
┌──────────────────────────────────────────────────────────────┐
│ Header: 实例图谱 | 搜索 | 域筛选 | 层级筛选 | 关系筛选     │
├────────────────────┬─────────────────────────────────────────┤
│ Detail Panel       │ SVG Force Graph                          │
│ (340px)            │                                          │
│                    │  ● onto (big blue)                       │
│ 点击后显示:        │    ├── ● inst (mid green)                │
│ - 本体: 统计       │    │    ├── · prop (small brown)         │
│ - 实例: 属性+关系  │    │    └── ◉ asset (mid purple)         │
│ - 属性值: 详情     │    └── ● inst ── · prop                  │
│ - 文件集: 预览     │                                          │
│                    │  [Legend]  [Domain Focus Panel]           │
└────────────────────┴─────────────────────────────────────────┘
```
