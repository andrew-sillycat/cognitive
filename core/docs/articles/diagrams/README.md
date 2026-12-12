# 架构图资源

本目录包含《Agent与本体的契约：企业AI的可控架构》文章的配套架构图。

## 文件清单

### 主架构图：Agent 与本体的契约

**文件名前缀**：`agent-ontology-contract`

| 文件 | 格式 | 用途 | 尺寸 |
|------|------|------|------|
| `agent-ontology-contract.gif` | 动态 GIF | 文章嵌入、演示展示 | 1210×1138px, 41帧, 20fps, 2.05秒 |
| `agent-ontology-contract.png` | 静态 PNG | 打印、PDF导出 | 1210×1138px |
| `agent-ontology-contract.excalidraw` | Excalidraw JSON | 可编辑源文件 | - |
| `agent-ontology-contract-spec.json` | 渲染规格 | 重新渲染配置 | - |

---

## 架构图内容

### 核心流程（上方）

**输入（左侧）**：
- 用户意图
- TBox 元模型
- ABox 快照
- 证据文档

**推理运行时（中央三卡片）**：
1. **OAG 查询**：TBox→Schema、时空快照、权限投影
2. **推理决策**：规则匹配、证据绑定、置信度评分
3. **Action 提交**：意图与执行分离、幂等性保护、What-if 沙盒

**决策点**：可执行？（置信度>阈值、前置条件满足）

**输出**：结果 + Trace

**循环路径**：
- ✅ 成功路径：输出结果 + Trace
- ❌ 失败路径：前置条件不满足 / 权限不足
- 🔄 改进循环：低置信度 → 人工复核 → 改进提示词/TBox → 回放测试

---

### 三层架构（下方面板）

#### 左侧面板：语义控制面（TBox + Logic）
- **实体定义**：Project / Organization，属性 / 约束
- **关系定义**：managed_by / invested_by
- **业务规则**：逾期30天→高风险、未响应3次→高风险

#### 中央面板：知识图谱底座（ABox 事实快照 + 证据绑定）
- **实体实例**：Project:P-2026-001，逾期32天
- **关系实例**：managed_by 住建局
- **证据文档**：policy.pdf#page=3，RAG 检索
- **快照索引**：snap-20260815，时空隔离

#### 右侧面板：推理溯源（PROV-O 建模 → 可审计/可回放）
- **Trace 图谱**：Entity/Activity/Agent，证据链路
- **回放测试**：新模型/TBox，一致性验证
- **持续改进**：低置信度分析，瓶颈识别

---

## 使用说明

### 在文章中引用

Markdown：
```markdown
![Agent 与本体的契约架构图](diagrams/agent-ontology-contract.gif)
```

HTML：
```html
<img src="diagrams/agent-ontology-contract.gif" alt="Agent 与本体的契约架构图" width="1210">
```

### 编辑架构图

1. 打开 [Excalidraw](https://excalidraw.com/)
2. 点击"打开" → 选择 `agent-ontology-contract.excalidraw`
3. 编辑后导出为 JSON
4. 重新渲染：

```bash
python3 /Users/andredw/.claude/skills/architecture-diagram/scripts/render_animated_diagram.py \
  --spec agent-ontology-contract-spec.json \
  --outdir . \
  --basename agent-ontology-contract \
  --verify \
  --check
```

### 验证 GIF 质量

```bash
ffprobe -v error -select_streams v:0 -count_frames \
  -show_entries stream=width,height,r_frame_rate,nb_read_frames \
  -show_entries format=duration \
  -of default=noprint_wrappers=1 agent-ontology-contract.gif
```

预期输出：
```
width=1210
height=1138
r_frame_rate=20/1
avg_frame_rate=20/1
nb_read_frames=41
duration=2.050000
```

---

## 设计风格

### 笨猫动态架构图风格

- **画布**：深色背景（#1a1a1a），圆角边框
- **标题**：绿色高亮胶囊（#7ee3d6）强调核心概念
- **签名**：右上角 "@笨猫" 品牌标识
- **配色**：
  - 主箭头：白色
  - 输入模块：青色 #7ee3d6、粉色 #ff7ab6、黄色 #f4b64e
  - 动画：光点沿路径移动，模块脉冲高亮
- **图标**：内置简洁图标（folder / file / scan / shield / db / hash / package）

### 动画效果

- **时长**：2.05秒（41帧 @ 20fps）
- **运动**：光点沿主流程路径移动
- **高亮**：核心模块周期性脉冲
- **验证**：帧间差异 160k-215k 像素，确保非静态

---

## 技术栈

- **渲染器**：Python 3 + Pillow + imageio
- **规格格式**：JSON
- **输出格式**：GIF (动画) + PNG (静态) + Excalidraw (可编辑)
- **验证工具**：ffprobe (FFmpeg)

---

## 版本历史

| 版本 | 日期 | 变更说明 |
|------|------|----------|
| v1.0 | 2026-08-15 | 初始版本：三层架构（OAG + Action Gateway + Governance） |

---

**作者**：认知架构研究团队  
**风格**：@岚叔 动态架构图  
**许可**：与文章相同
