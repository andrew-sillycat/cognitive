-- 督查编码系统种子数据 — 关系
-- 基于 DATA-SEED.md 第2节

-- === SpecialItem → contains → Task ===
INSERT INTO entity_relation (relation_id, tenant_id, from_entity_id, relation_type, to_entity_id, properties, discovery_mode, quality_state, confidence, schema_version, provenance_refs)
VALUES
('rel_contains_item001_task001', 'ducha', 'ITEM001', 'contains', 'TASK001', '{}', 'explicit', 'verified', 1.0, '1.0', '[]'),
('rel_contains_item001_task002', 'ducha', 'ITEM001', 'contains', 'TASK002', '{}', 'explicit', 'verified', 1.0, '1.0', '[]'),
('rel_contains_item002_task003', 'ducha', 'ITEM002', 'contains', 'TASK003', '{}', 'explicit', 'verified', 1.0, '1.0', '[]'),
('rel_contains_item002_task004', 'ducha', 'ITEM002', 'contains', 'TASK004', '{}', 'explicit', 'verified', 1.0, '1.0', '[]'),
('rel_contains_item003_task005', 'ducha', 'ITEM003', 'contains', 'TASK005', '{}', 'explicit', 'verified', 1.0, '1.0', '[]');

-- === Task → assigned_to → UnitHolder ===
INSERT INTO entity_relation (relation_id, tenant_id, from_entity_id, relation_type, to_entity_id, properties, discovery_mode, quality_state, confidence, schema_version, provenance_refs)
VALUES
('rel_assigned_task001_uh001', 'ducha', 'TASK001', 'assigned_to', 'UH001', '{}', 'explicit', 'verified', 1.0, '1.0', '[]'),
('rel_assigned_task001_uh002', 'ducha', 'TASK001', 'assigned_to', 'UH002', '{}', 'explicit', 'verified', 1.0, '1.0', '[]'),
('rel_assigned_task002_uh003', 'ducha', 'TASK002', 'assigned_to', 'UH003', '{}', 'explicit', 'verified', 1.0, '1.0', '[]'),
('rel_assigned_task003_uh004', 'ducha', 'TASK003', 'assigned_to', 'UH004', '{}', 'explicit', 'verified', 1.0, '1.0', '[]'),
('rel_assigned_task003_uh005', 'ducha', 'TASK003', 'assigned_to', 'UH005', '{}', 'explicit', 'verified', 1.0, '1.0', '[]'),
('rel_assigned_task004_uh006', 'ducha', 'TASK004', 'assigned_to', 'UH006', '{}', 'explicit', 'verified', 1.0, '1.0', '[]'),
('rel_assigned_task005_uh007', 'ducha', 'TASK005', 'assigned_to', 'UH007', '{}', 'explicit', 'verified', 1.0, '1.0', '[]');

-- === Task → receives → Feedback ===
INSERT INTO entity_relation (relation_id, tenant_id, from_entity_id, relation_type, to_entity_id, properties, discovery_mode, quality_state, confidence, schema_version, provenance_refs)
VALUES
('rel_receives_task001_fb001', 'ducha', 'TASK001', 'receives', 'FB001', '{}', 'explicit', 'verified', 1.0, '1.0', '[]'),
('rel_receives_task002_fb002', 'ducha', 'TASK002', 'receives', 'FB002', '{}', 'explicit', 'verified', 1.0, '1.0', '[]'),
('rel_receives_task003_fb003', 'ducha', 'TASK003', 'receives', 'FB003', '{}', 'explicit', 'verified', 1.0, '1.0', '[]'),
('rel_receives_task003_fb004', 'ducha', 'TASK003', 'receives', 'FB004', '{}', 'explicit', 'verified', 1.0, '1.0', '[]'),
('rel_receives_task004_fb005', 'ducha', 'TASK004', 'receives', 'FB005', '{}', 'explicit', 'verified', 1.0, '1.0', '[]');

-- === Task → instructed_by → Instruction ===
INSERT INTO entity_relation (relation_id, tenant_id, from_entity_id, relation_type, to_entity_id, properties, discovery_mode, quality_state, confidence, schema_version, provenance_refs)
VALUES
('rel_instruct_task001_ins001', 'ducha', 'TASK001', 'instructed_by', 'INS001', '{}', 'explicit', 'verified', 1.0, '1.0', '[]'),
('rel_instruct_task003_ins002', 'ducha', 'TASK003', 'instructed_by', 'INS002', '{}', 'explicit', 'verified', 1.0, '1.0', '[]'),
('rel_instruct_task005_ins003', 'ducha', 'TASK005', 'instructed_by', 'INS003', '{}', 'explicit', 'verified', 1.0, '1.0', '[]');
