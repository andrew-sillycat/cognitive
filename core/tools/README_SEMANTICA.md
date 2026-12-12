# Cognitive Ontology to Semantica Converter

将 cognitive 项目的 YAML 本体转换为 Semantica 兼容的 RDF/OWL/SHACL/PROV-O 格式。

## 快速开始

### 1. 安装依赖

```bash
pip install -r tools/requirements-semantica.txt
```

### 2. 运行转换

```bash
python3 tools/ontology_to_semantica.py
```

### 3. 输出

生成于 `output/semantica/`:
- `ontology.ttl` - OWL 本体（类和属性）
- `shacl_constraints.ttl` - SHACL 约束（逻辑规则）
- `provenance.ttl` - W3C PROV-O 溯源

### 4. 验证加载（在 semantica 项目中）

```bash
cd /Users/andredw/workspace/semantica

python3 -c "
from semantica.ontology import ingest_ontology
data = ingest_ontology('/Users/andredw/workspace/cognitive/cognitive-backend/output/semantica/ontology.ttl')
print(f'✅ Loaded {len(data.data[\"classes\"])} classes and {len(data.data[\"properties\"])} properties')
"
```

## 转换映射

| Cognitive YAML | Semantica RDF | 说明 |
|----------------|---------------|------|
| `entities/*.yaml` | OWL Classes + DatatypeProperties | 实体定义 → 类和数据属性 |
| `relations.yaml` | OWL ObjectProperties | 关系 → 对象属性 |
| `logic.yaml` | SHACL Shapes | 逻辑规则 → 约束形状 |
| `provenance.yaml` | PROV-O Entities | 溯源 → 来源实体 |
| `actions.yaml` | (未实现) | 将来可转为 Capability 本体 |

## 扩展用法

### SPARQL 查询

```sparql
PREFIX cognitive: <https://cognitive.ai/ontology/>

SELECT ?entity ?label
WHERE {
  ?entity a owl:Class ;
          rdfs:label ?label .
  FILTER(LANG(?label) = "zh")
}
```

### 在 Semantica Knowledge Explorer 中浏览

```bash
cd /Users/andredw/workspace/semantica
python -m semantica.explorer \
    --ontology /path/to/ontology.ttl
```

### 编程式访问

```python
from rdflib import Graph

g = Graph()
g.parse('/path/to/ontology.ttl', format='turtle')

# 查询所有类
for cls in g.subjects(predicate=RDF.type, object=OWL.Class):
    print(cls)
```

## 目录结构

```
cognitive-backend/
├── tools/
│   ├── ontology_to_semantica.py       # 转换器主脚本
│   └── requirements-semantica.txt     # 依赖
├── model_packs/
│   └── futian-oa-drafting-v0.2/
│       └── ontology/                  # 源 YAML 本体
└── output/
    └── semantica/                     # 生成的 RDF 输出
        ├── ontology.ttl
        ├── shacl_constraints.ttl
        ├── provenance.ttl
        └── INTEGRATION_REPORT.md      # 完整报告
```

## 高级特性

### 自定义 namespace

编辑脚本顶部：

```python
COGNITIVE = Namespace("https://your-domain.com/ontology/")
```

### 批量转换多个 model_pack

```python
for pack_dir in Path('model_packs').glob('*/'):
    ctx = ConversionContext(model_pack=pack_dir.name)
    loader = OntologyLoader(pack_dir)
    # ... 转换逻辑
```

### 与 Semantica Context Graph 集成

```python
from semantica import ContextGraph

cg = ContextGraph(ontology_path='output/semantica/ontology.ttl')

# 添加实例数据
event = cg.add_entity(
    entity_type="cognitive:WorkEvent",
    properties={"event_id": "001", "title": "来文标题"}
)
```

## 故障排除

### 问题: ModuleNotFoundError: No module named 'rdflib'

**解决**: 安装依赖 `pip install -r tools/requirements-semantica.txt`

### 问题: 输出文件为空或三元组数为 0

**解决**: 检查 `model_packs/*/ontology/*.yaml` 文件是否存在且格式正确

### 问题: Semantica 加载失败

**解决**: 验证生成的 TTL 文件语法
```bash
pip install rdflib
python3 -c "from rdflib import Graph; g = Graph(); g.parse('output/semantica/ontology.ttl')"
```

## 贡献

欢迎提交 PR 改进转换器：
- 支持 `actions.yaml` → Capability 本体
- 增强 SHACL 约束的条件转换
- 支持增量更新而非全量重新生成

## 许可证

与 cognitive 项目相同
