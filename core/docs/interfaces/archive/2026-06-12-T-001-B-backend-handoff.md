# Backend → Web Handoff: T-001-B 实体创建与预览

> timestamp: 2026-06-12
> from: backend-agent
> status: implemented + build passing + tests green

---

## 已实现接口清单

### 创建实体流程

| # | Method | Path | Status |
|---|--------|------|--------|
| B-01 | GET | `/api/cognitive/data-sources` | ✅ implemented |
| B-02 | GET | `/api/cognitive/data-sources/{key}/schema` | ✅ implemented (带内存缓存，schema 从 BindingStore field_map 反推) |
| B-03 | POST | `/api/cognitive/entity-types` | ✅ implemented (一次性提交完整定义 → 审批队列) |
| B-04 | POST | `/api/cognitive/entity-types/{type}/validate` | ✅ implemented (只校验不提交) |

### 工作台预览（扩展版）

| # | Method | Path | Status |
|---|--------|------|--------|
| B-05 | GET | `/api/cognitive/entity-types/{type}/cognitions?group_by=source` | ✅ implemented (加参数返回分组版) |
| B-06 | GET | `/api/cognitive/entity-types/{type}/relations` | ✅ extended (补 description/join_key/ai_usage/relation_properties) |
| B-07 | GET | `/api/cognitive/entity-types/{type}/lineage-graph` | ✅ implemented (独立端点) |

---

## 与契约的差异说明

1. **B-02 schema**：当前 schema 是从 BindingStore 的 `field_map` 反推的基本列表（name/type），缺 full_type/constraints（需管理员注册时录入更丰富的 schema cache）。接口格式已对齐契约。

2. **B-05 cognitions**：没有新建独立端点，而是在现有 `GET /cognitions` 上加了 `?group_by=source` 查询参数。不传参数时返回原有扁平列表，传参数返回 `groups[]` 结构。

3. **B-06 relations**：直接扩展了现有响应体，新增字段为 `omitempty`，不带值时不输出，向后兼容。新增了 `relation_properties` 数组（N:M 关系自有属性）。

4. **B-07 lineage-graph**：独立新端点 `/lineage-graph`，不影响现有 `/sources` 端点。

---

## Web 对接须知

- `POST /entity-types` 请求体按契约 §1.3 的 JSON 格式发送即可
- `validate` 端点接受同样的 body，返回 `{valid, warnings, errors}`
- `data-sources/{key}/schema` 首次请求如果没有缓存会返回从 field_map 推导的基本信息，后续如果管理员上传了完整 schema 则会返回更丰富的数据
- 所有新接口的错误格式与现有一致：400 返回 `{field, message}`，404 返回文本，500 返回文本
