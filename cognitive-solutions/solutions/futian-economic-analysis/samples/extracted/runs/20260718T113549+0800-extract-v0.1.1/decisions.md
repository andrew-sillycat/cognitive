# 处理决策

- 原始材料和完整输出保持 restricted_local
- PDF 先记录页面文本可提取性；轮廓字页面进入后续 OCR/Layout Profile
- DOCX 保留完整段落和表格，并只生成 candidate，不直接形成 verified fact
- 表格角色按语义和行结构识别，不依赖固定 table index

# 已知限制

- 本轮未对轮廓字 PDF 执行 OCR
- DOCX 多级合并表头保留为原始单元格网格，尚未完全语义展开
- 贡献公式仍为 draft，候选数据未进入权威事实库
