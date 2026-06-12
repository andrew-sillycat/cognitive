-- 督查编码系统种子数据
-- 基于 DATA-SEED.md 第8节

-- === 专项 (SpecialItem) ===
INSERT INTO entity (id, entity_type, tenant_id, identity_fields, props, quality_state, sync_state, schema_version)
VALUES
('ITEM001', 'SpecialItem', 'ducha', '{"GUID0":"ITEM001"}', '{"GUID0":"ITEM001","ITEM_NAME":"2026年区政府重点工作推进","ITEM_TYPE":"年度重点工作任务","TYPE0":"1","STATUS0":"2"}', 'verified', 'synced', '1.0'),
('ITEM002', 'SpecialItem', 'ducha', '{"GUID0":"ITEM002"}', '{"GUID0":"ITEM002","ITEM_NAME":"营商环境优化专项督办","ITEM_TYPE":"区委政务交办","TYPE0":"1","STATUS0":"2"}', 'verified', 'synced', '1.0'),
('ITEM003', 'SpecialItem', 'ducha', '{"GUID0":"ITEM003"}', '{"GUID0":"ITEM003","ITEM_NAME":"城市更新项目督办","ITEM_TYPE":"区政府政务交办","TYPE0":"2","STATUS0":"2"}', 'verified', 'synced', '1.0');

-- === 任务 (Task) ===
INSERT INTO entity (id, entity_type, tenant_id, identity_fields, props, quality_state, sync_state, schema_version)
VALUES
('TASK001', 'Task', 'ducha', '{"GUID0":"TASK001"}', '{"GUID0":"TASK001","ITEM_GUID":"ITEM001","TASK_NAME":"优化政务服务一网通办平台","TASK_SOURCE":"年度重点工作任务","STATUS0":"2","SHOW_STATUS":"2","SEND_DATE":"2026-01-15","LEADER_NAME":"张书记"}', 'verified', 'synced', '1.0'),
('TASK002', 'Task', 'ducha', '{"GUID0":"TASK002"}', '{"GUID0":"TASK002","ITEM_GUID":"ITEM001","TASK_NAME":"推进老旧小区改造三期工程","TASK_SOURCE":"年度重点工作任务","STATUS0":"2","SHOW_STATUS":"1","SEND_DATE":"2026-02-01","LEADER_NAME":"李区长"}', 'verified', 'synced', '1.0'),
('TASK003', 'Task', 'ducha', '{"GUID0":"TASK003"}', '{"GUID0":"TASK003","ITEM_GUID":"ITEM002","TASK_NAME":"企业开办全流程一日办结","TASK_SOURCE":"区委政务交办","STATUS0":"2","SHOW_STATUS":"6","SEND_DATE":"2026-01-20","LEADER_NAME":"李区长"}', 'verified', 'synced', '1.0'),
('TASK004', 'Task', 'ducha', '{"GUID0":"TASK004"}', '{"GUID0":"TASK004","ITEM_GUID":"ITEM002","TASK_NAME":"建设涉企服务一站式平台","TASK_SOURCE":"区委政务交办","STATUS0":"2","SHOW_STATUS":"2","SEND_DATE":"2026-03-01","LEADER_NAME":"王副区长"}', 'verified', 'synced', '1.0'),
('TASK005', 'Task', 'ducha', '{"GUID0":"TASK005"}', '{"GUID0":"TASK005","ITEM_GUID":"ITEM003","TASK_NAME":"南山片区旧改项目征收推进","TASK_SOURCE":"区政府政务交办","STATUS0":"2","SHOW_STATUS":"3","SEND_DATE":"2026-02-15","LEADER_NAME":"王副区长"}', 'verified', 'synced', '1.0');

-- === 责任单位 (UnitHolder) ===
INSERT INTO entity (id, entity_type, tenant_id, identity_fields, props, quality_state, sync_state, schema_version)
VALUES
('UH001', 'UnitHolder', 'ducha', '{"GUID0":"UH001"}', '{"GUID0":"UH001","TASK_GUID":"TASK001","UNIT_NAME":"区行政审批局","HOLDER_TYPE":"1","JINDU_STATUS_AI":"2"}', 'verified', 'synced', '1.0'),
('UH002', 'UnitHolder', 'ducha', '{"GUID0":"UH002"}', '{"GUID0":"UH002","TASK_GUID":"TASK001","UNIT_NAME":"区数据局","HOLDER_TYPE":"2","JINDU_STATUS_AI":"2"}', 'verified', 'synced', '1.0'),
('UH003', 'UnitHolder', 'ducha', '{"GUID0":"UH003"}', '{"GUID0":"UH003","TASK_GUID":"TASK002","UNIT_NAME":"区住建局","HOLDER_TYPE":"1","JINDU_STATUS_AI":"1"}', 'verified', 'synced', '1.0'),
('UH004', 'UnitHolder', 'ducha', '{"GUID0":"UH004"}', '{"GUID0":"UH004","TASK_GUID":"TASK003","UNIT_NAME":"区市场监管局","HOLDER_TYPE":"1","JINDU_STATUS_AI":"4"}', 'verified', 'synced', '1.0'),
('UH005', 'UnitHolder', 'ducha', '{"GUID0":"UH005"}', '{"GUID0":"UH005","TASK_GUID":"TASK003","UNIT_NAME":"区行政审批局","HOLDER_TYPE":"2","JINDU_STATUS_AI":"3"}', 'verified', 'synced', '1.0'),
('UH006', 'UnitHolder', 'ducha', '{"GUID0":"UH006"}', '{"GUID0":"UH006","TASK_GUID":"TASK004","UNIT_NAME":"区发改委","HOLDER_TYPE":"1","JINDU_STATUS_AI":"2"}', 'verified', 'synced', '1.0'),
('UH007', 'UnitHolder', 'ducha', '{"GUID0":"UH007"}', '{"GUID0":"UH007","TASK_GUID":"TASK005","UNIT_NAME":"区城市更新局","HOLDER_TYPE":"1","JINDU_STATUS_AI":"3"}', 'verified', 'synced', '1.0');

-- === 反馈 (Feedback) ===
INSERT INTO entity (id, entity_type, tenant_id, identity_fields, props, quality_state, sync_state, schema_version)
VALUES
('FB001', 'Feedback', 'ducha', '{"GUID0":"FB001"}', '{"GUID0":"FB001","TASK_GUID":"TASK001","UNIT_NAME":"区行政审批局","JINDU_STATUS":"2","CHECK_STATUS":"1","AI_CHECK":"1"}', 'verified', 'synced', '1.0'),
('FB002', 'Feedback', 'ducha', '{"GUID0":"FB002"}', '{"GUID0":"FB002","TASK_GUID":"TASK002","UNIT_NAME":"区住建局","JINDU_STATUS":"1","CHECK_STATUS":"1","AI_CHECK":"1"}', 'verified', 'synced', '1.0'),
('FB003', 'Feedback', 'ducha', '{"GUID0":"FB003"}', '{"GUID0":"FB003","TASK_GUID":"TASK003","UNIT_NAME":"区市场监管局","JINDU_STATUS":"3","CHECK_STATUS":"2","AI_CHECK":"1"}', 'verified', 'synced', '1.0'),
('FB004', 'Feedback', 'ducha', '{"GUID0":"FB004"}', '{"GUID0":"FB004","TASK_GUID":"TASK003","UNIT_NAME":"区市场监管局","JINDU_STATUS":"2","CHECK_STATUS":"0","AI_CHECK":"0"}', 'verified', 'synced', '1.0'),
('FB005', 'Feedback', 'ducha', '{"GUID0":"FB005"}', '{"GUID0":"FB005","TASK_GUID":"TASK004","UNIT_NAME":"区发改委","JINDU_STATUS":"2","CHECK_STATUS":"1","AI_CHECK":"1"}', 'verified', 'synced', '1.0');

-- === 批示 (Instruction) ===
INSERT INTO entity (id, entity_type, tenant_id, identity_fields, props, quality_state, sync_state, schema_version)
VALUES
('INS001', 'Instruction', 'ducha', '{"GUID0":"INS001"}', '{"GUID0":"INS001","TASK_GUID":"TASK001","LEADER_NAME":"张书记","INSTRUCTION_CONTENT":"加快推进，确保年底前上线","TRANSFERED":"2"}', 'verified', 'synced', '1.0'),
('INS002', 'Instruction', 'ducha', '{"GUID0":"INS002"}', '{"GUID0":"INS002","TASK_GUID":"TASK003","LEADER_NAME":"李区长","INSTRUCTION_CONTENT":"该事项已逾期，请督查室跟进","TRANSFERED":"1"}', 'verified', 'synced', '1.0'),
('INS003', 'Instruction', 'ducha', '{"GUID0":"INS003"}', '{"GUID0":"INS003","TASK_GUID":"TASK005","LEADER_NAME":"王副区长","INSTRUCTION_CONTENT":"征收工作要依法合规，注意维稳","TRANSFERED":"2"}', 'verified', 'synced', '1.0');
