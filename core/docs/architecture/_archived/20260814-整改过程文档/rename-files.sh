#!/bin/bash
# 01-09目录文件批量重命名脚本
# 目标格式：NN-中文名称.md

set -e
cd "$(dirname "$0")"

# 创建归档目录
ARCHIVE_DIR="_archived/$(date +%Y%m%d-%H%M%S)"
mkdir -p "$ARCHIVE_DIR"
echo "=== 归档目录：$ARCHIVE_DIR ==="
echo ""
echo "=== 开始重命名 01-09 目录下的文件 ==="

# 01-数据接入（4个文件，全英文 → 中文）
cd 01-数据接入
mv datasource-dataset-model-spec.md 01-数据源与数据集模型.md
mv file-directory-collector-backend-spec.md 02-文件目录采集器-后端规格.md
mv file-directory-collector-spec.md 03-文件目录采集器-规格.md
mv metadata-base-spec.md 04-元数据基础规格.md
cd ..

# 02-数据管道（保留9个，归档24个platform-治理文件）
cd 02-数据管道
# 归档 platform-治理 系列文件
mkdir -p "../$ARCHIVE_DIR/02-数据管道"
mv 事实入库-platform-治理-*.md "../$ARCHIVE_DIR/02-数据管道/" 2>/dev/null || true
mv 文档知识流水线-platform-治理-*.md "../$ARCHIVE_DIR/02-数据管道/" 2>/dev/null || true
mv 采集适配-platform-治理-*.md "../$ARCHIVE_DIR/02-数据管道/" 2>/dev/null || true
# 归档其他不符合的文件
mv 结构化流水线-算子详细设计.md "../$ARCHIVE_DIR/02-数据管道/" 2>/dev/null || true
mv 结构化流水线-治理与演进.md "../$ARCHIVE_DIR/02-数据管道/" 2>/dev/null || true
# 重命名保留文件
mv 事实消费-读模型与存储边界.md 01-事实消费-读模型与存储边界.md
mv 事实入库-评估能力.md 02-事实入库-评估能力.md
mv 事实入库-配置模型与验收.md 03-事实入库-配置模型与验收.md
mv 事实入库-写入规则.md 04-事实入库-写入规则.md
mv 事实入库-存储路由与受控写入.md 05-事实入库-存储路由与受控写入.md
mv 事实入库-指标事实本体与低频数据存储设计.md 06-事实入库-指标事实本体.md
mv 事实消费-查询入口.md 07-事实消费-查询入口.md
mv 事实消费-技术架构与阶段.md 08-事实消费-技术架构.md
mv 结构化流水线-运行时与技术实现.md 09-结构化流水线-运行时.md
cd ..

# 03-知识工程（归档AI工作台6个，保留9个）
cd 03-知识工程
mkdir -p "../$ARCHIVE_DIR/03-知识工程"
mv AI工作台-*.md "../$ARCHIVE_DIR/03-知识工程/" 2>/dev/null || true
mv 事实图谱-ABox.md 01-事实图谱-ABox.md
mv 知识图谱-instance-workbench-spec.md 02-实例工作台规格.md
mv 知识图谱-knowledge-governance-spec.md 03-知识治理规格.md
mv 知识图谱-knowledge-graph-detail-struct-spec.md 04-知识图谱详细结构.md
mv 知识图谱-knowledge-into-graph-spec.md 05-知识入图规格.md
mv 知识图谱-knowledge-lineage-spec.md 06-知识血缘规格.md
mv 知识图谱-knowledge-pipeline-spec.md 07-知识管道规格.md
mv 卡片协议-README.md 08-卡片协议.md
mv 认知引擎.md 09-认知引擎.md
cd ..

# 04-词汇（3个文件）
cd 04-词汇
mv 术语指标谱系-README.md 01-术语指标谱系.md
mv 术语与同义词.md 02-术语与同义词.md
mv 术语库整改.md 03-术语库整改.md
cd ..

# 05-本体（保留9个）
cd 05-本体
mkdir -p "../$ARCHIVE_DIR/05-本体"
mv 本体契约-brief.md 01-本体契约-简述.md
mv 本体契约-README.md 02-本体契约-总览.md
mv 本体契约-元模型清单.md 03-元模型清单.md
mv 本体契约-实体元模型.md 04-实体元模型.md
mv 本体契约-属性元模型.md 05-属性元模型.md
mv 本体契约-关系元模型.md 06-关系元模型.md
mv 本体契约-事理元模型.md 07-事理元模型.md
mv 本体契约-供给者元模型.md 08-供给者元模型.md
mv 映射与绑定-README.md 09-映射与绑定.md
# 归档不贴合的文件
mv 本体契约-变更与版本溯源.md "../$ARCHIVE_DIR/05-本体/" 2>/dev/null || true
mv 本体契约-领域边界与语义交换.md "../$ARCHIVE_DIR/05-本体/" 2>/dev/null || true
mv 本体契约-引擎投影与三轨状态.md "../$ARCHIVE_DIR/05-本体/" 2>/dev/null || true
mv 本体契约-元模型施工蓝图.md "../$ARCHIVE_DIR/05-本体/" 2>/dev/null || true
mv 本体契约-统一分类骨架.md "../$ARCHIVE_DIR/05-本体/" 2>/dev/null || true
mv 本体契约-文件资产集合.md "../$ARCHIVE_DIR/05-本体/" 2>/dev/null || true
mv 本体契约-语义检索与混合召回.md "../$ARCHIVE_DIR/05-本体/" 2>/dev/null || true
mv 专家知识.md "../$ARCHIVE_DIR/05-本体/" 2>/dev/null || true
mv 对象工作台规格.md "../$ARCHIVE_DIR/05-本体/" 2>/dev/null || true
mv 业务版图规格.md "../$ARCHIVE_DIR/05-本体/" 2>/dev/null || true
mv 01-本体总览.md "../$ARCHIVE_DIR/05-本体/" 2>/dev/null || true
cd ..

# 06-业务逻辑（已符合规范，不动）
echo "06-业务逻辑 already compliant, skipping..."

# 07-数据服务（保留6个）
cd 07-数据服务
mkdir -p "../$ARCHIVE_DIR/07-数据服务"
mv 本体引擎-README.md 01-本体引擎-总览.md
mv 本体引擎-治理引擎与引擎能力.md 02-治理引擎与能力.md
mv 本体引擎-契约版本与变更闭环.md 03-契约版本与变更闭环.md
mv 数据权限-README.md 04-数据权限.md
mv 数据形态与存储-README.md 05-数据形态与存储.md
mv workspace存储层架构.md 06-工作空间存储层架构.md
# 归档platform-治理系列
mv 本体引擎-platform-治理-*.md "../$ARCHIVE_DIR/07-数据服务/" 2>/dev/null || true
mv 本体运行时定位.md "../$ARCHIVE_DIR/07-数据服务/" 2>/dev/null || true
cd ..

# 08-推理治理（重命名现有9个）
cd 08-推理治理
mkdir -p "../$ARCHIVE_DIR/08-推理治理"
mv 推理追溯标准.md 01-推理追溯标准.md
mv 推理中心规格.md 02-推理中心规格.md
mv 业务推理-README.md 03-业务推理-四种推理类型总览.md
mv 溯源治理-采集与绑定.md 08-溯源治理-采集与绑定.md
mv 溯源治理-查询边界与策略.md 09-溯源治理-查询边界.md
mv 溯源治理-血缘审计与回钻.md 10-溯源治理-血缘审计.md
# 归档不贴合的
mv 业务推理-brief.md "../$ARCHIVE_DIR/08-推理治理/" 2>/dev/null || true
mv 溯源治理-README.md "../$ARCHIVE_DIR/08-推理治理/" 2>/dev/null || true
mv 溯源治理-工作台契约.md "../$ARCHIVE_DIR/08-推理治理/" 2>/dev/null || true
cd ..

# 09-方案运行时（保留6个）
cd 09-方案运行时
mkdir -p "../$ARCHIVE_DIR/09-方案运行时"
mv 业务能力运行时-README.md 01-业务能力运行时.md
mv 业务能力运行时-SOP发现能力.md 02-SOP发现能力.md
mv 工作空间与任务编排-README.md 03-工作空间与任务编排.md
mv 本体封装-README.md 04-本体封装.md
mv model-pack-loading-spec.md 05-模型包加载规格.md
mv model-pack-market-spec.md 06-模型包市场规格.md
# 归档不贴合的
mv 解决方案目录-README.md "../$ARCHIVE_DIR/09-方案运行时/" 2>/dev/null || true
mv 方案市场-README.md "../$ARCHIVE_DIR/09-方案运行时/" 2>/dev/null || true
cd ..

echo ""
echo "=== 重命名完成 ==="
echo ""
echo "统计："
echo "- 保留并重命名：约 50 个文件"
echo "- 归档到 $ARCHIVE_DIR：约 40 个文件"
echo "- 统一格式：NN-中文名称.md"
echo ""
echo "归档的文件可以在 $ARCHIVE_DIR 中找到"
