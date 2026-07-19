-- 查看两轮抽取器版本和变更原因
SELECT run_id, extractor_version, previous_run_id, change_reason
FROM extraction_run
ORDER BY finished_at;

-- 查看每个来源的页数、表数和指标检测数
SELECT
  source_id,
  file_name,
  expected_indicator_count,
  observed_indicator_count,
  json_extract(profile_json, '$.page_count') AS pdf_pages,
  json_extract(profile_json, '$.table_count') AS docx_tables
FROM source
WHERE run_id = (SELECT run_id FROM latest_run)
ORDER BY source_id;

-- 查看最新 Run 的 39 项指标 Schema
SELECT sequence, industry_name, indicator_name_raw, evidence_ref
FROM latest_indicator_candidate
ORDER BY sequence;

-- 查看某个指标的全部原始数值单元格
SELECT c.sequence, c.indicator_name_raw, v.cell_index, v.raw_value
FROM latest_indicator_candidate c
JOIN latest_indicator_value_cell v USING (run_id, candidate_id)
WHERE c.indicator_name_raw LIKE '%证券交易额%'
ORDER BY v.cell_index;

-- 找出还需要 OCR/Layout 的 PDF 页面
SELECT source_id, COUNT(*) AS pending_pages
FROM pdf_page
WHERE run_id = (SELECT run_id FROM latest_run)
  AND text_status = 'outlined_or_image'
GROUP BY source_id
ORDER BY pending_pages DESC;

-- 比较两轮指标候选内容是否发生变化
SELECT
  a.candidate_id,
  a.indicator_name_raw AS v010_name,
  b.indicator_name_raw AS v011_name
FROM indicator_candidate a
JOIN indicator_candidate b ON b.candidate_id = a.candidate_id
WHERE a.run_id LIKE '%v0.1.0'
  AND b.run_id LIKE '%v0.1.1'
  AND (a.indicator_name_raw <> b.indicator_name_raw OR a.industry_raw <> b.industry_raw);

