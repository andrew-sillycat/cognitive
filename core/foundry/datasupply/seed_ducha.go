package datasupply

import (
	"context"
	"database/sql"
	"time"

	"dintal.io/ontology/store/sqlutil"
)

// 督查场景种子数据（纯数据，无 receiver 依赖）。
// 抽成包级自由函数，供 PostgreSQL 与 SQLite 两套 store 共用同一份种子源，避免双写漂移。
// 仅搬运字面量，未改任何字段或映射。

// buildDuchaObjects 督查编码系统 20 表 · 180 字段 · 映射 120/180。
func buildDuchaObjects(m func(string) *string) []DataSourceObject {
	l := func(s string) *string { return &s }
	return []DataSourceObject{
		{Name: "SPECIAL_ITEM", Label: l("督查专项表"), Fields: []DataSourceObjField{
			{Name: "item_id", Type: "varchar(32)", MappedTo: m("SpecialItem.identity")},
			{Name: "item_name", Type: "varchar(256)", MappedTo: m("SpecialItem.name")},
			{Name: "item_code", Type: "varchar(64)", MappedTo: m("SpecialItem.code")},
			{Name: "category", Type: "varchar(32)", MappedTo: m("SpecialItem.category")},
			{Name: "priority", Type: "varchar(16)", MappedTo: m("SpecialItem.priority")},
			{Name: "status", Type: "varchar(16)", MappedTo: m("SpecialItem.status")},
			{Name: "source_doc", Type: "varchar(128)", MappedTo: m("SpecialItem.source_doc")},
			{Name: "created_by", Type: "varchar(64)", MappedTo: m("SpecialItem.created_by")},
			{Name: "created_at", Type: "datetime", MappedTo: m("SpecialItem.created_at")},
			{Name: "deadline", Type: "datetime", MappedTo: m("SpecialItem.deadline")},
		}},
		{Name: "TASK", Label: l("督查任务表"), Fields: []DataSourceObjField{
			{Name: "task_id", Type: "varchar(32)", MappedTo: m("Task.identity")},
			{Name: "item_id", Type: "varchar(32)", MappedTo: m("Task.item_ref")},
			{Name: "task_name", Type: "varchar(256)", MappedTo: m("Task.name")},
			{Name: "task_type", Type: "varchar(32)", MappedTo: m("Task.type")},
			{Name: "status", Type: "varchar(16)", MappedTo: m("Task.status")},
			{Name: "progress", Type: "int", MappedTo: m("Task.progress")},
			{Name: "assigned_unit", Type: "varchar(64)", MappedTo: nil},
			{Name: "assigned_person", Type: "varchar(64)", MappedTo: nil},
			{Name: "start_date", Type: "datetime", MappedTo: m("Task.start_date")},
			{Name: "due_date", Type: "datetime", MappedTo: m("Task.due_date")},
		}},
		{Name: "UNIT_HOLDER", Label: l("责任单位表"), Fields: []DataSourceObjField{
			{Name: "unit_id", Type: "varchar(32)", MappedTo: m("UnitHolder.identity")},
			{Name: "unit_name", Type: "varchar(128)", MappedTo: m("UnitHolder.name")},
			{Name: "unit_type", Type: "varchar(32)", MappedTo: m("UnitHolder.type")},
			{Name: "parent_id", Type: "varchar(32)", MappedTo: nil},
			{Name: "leader", Type: "varchar(64)", MappedTo: m("UnitHolder.leader")},
			{Name: "contact_phone", Type: "varchar(20)", MappedTo: nil},
			{Name: "level", Type: "int", MappedTo: m("UnitHolder.level")},
			{Name: "status", Type: "varchar(16)", MappedTo: m("UnitHolder.status")},
		}},
		{Name: "FEEDBACK_NODE", Label: l("反馈节点表"), Fields: []DataSourceObjField{
			{Name: "node_id", Type: "varchar(32)", MappedTo: m("FeedbackNode.identity")},
			{Name: "task_id", Type: "varchar(32)", MappedTo: m("FeedbackNode.task_ref")},
			{Name: "node_type", Type: "varchar(32)", MappedTo: m("FeedbackNode.type")},
			{Name: "unit_id", Type: "varchar(32)", MappedTo: m("FeedbackNode.unit_ref")},
			{Name: "due_date", Type: "datetime", MappedTo: m("FeedbackNode.due_date")},
			{Name: "status", Type: "varchar(16)", MappedTo: m("FeedbackNode.status")},
			{Name: "reminder_count", Type: "int", MappedTo: nil},
			{Name: "last_reminded", Type: "datetime", MappedTo: nil},
		}},
		{Name: "FEEDBACK", Label: l("反馈记录表"), Fields: []DataSourceObjField{
			{Name: "feedback_id", Type: "varchar(32)", MappedTo: m("Feedback.identity")},
			{Name: "node_id", Type: "varchar(32)", MappedTo: m("Feedback.node_ref")},
			{Name: "content", Type: "text", MappedTo: m("Feedback.content")},
			{Name: "submit_time", Type: "datetime", MappedTo: m("Feedback.submit_time")},
			{Name: "submitter", Type: "varchar(64)", MappedTo: m("Feedback.submitter")},
			{Name: "status", Type: "varchar(16)", MappedTo: m("Feedback.status")},
			{Name: "quality_score", Type: "decimal(5,2)", MappedTo: nil},
			{Name: "attachments", Type: "json", MappedTo: nil},
			{Name: "review_result", Type: "varchar(16)", MappedTo: m("Feedback.review_result")},
			{Name: "reviewer", Type: "varchar(64)", MappedTo: nil},
		}},
		{Name: "MEASURE", Label: l("措施表"), Fields: []DataSourceObjField{
			{Name: "measure_id", Type: "varchar(32)", MappedTo: m("Measure.identity")},
			{Name: "feedback_id", Type: "varchar(32)", MappedTo: m("Measure.feedback_ref")},
			{Name: "description", Type: "text", MappedTo: m("Measure.description")},
			{Name: "responsible", Type: "varchar(64)", MappedTo: m("Measure.responsible")},
			{Name: "target_date", Type: "datetime", MappedTo: m("Measure.target_date")},
			{Name: "status", Type: "varchar(16)", MappedTo: m("Measure.status")},
			{Name: "completion_pct", Type: "int", MappedTo: nil},
			{Name: "evidence", Type: "json", MappedTo: nil},
		}},
		{Name: "IMPLEMENTATION", Label: l("落实记录表"), Fields: []DataSourceObjField{
			{Name: "impl_id", Type: "varchar(32)", MappedTo: m("Implementation.identity")},
			{Name: "feedback_id", Type: "varchar(32)", MappedTo: m("Implementation.feedback_ref")},
			{Name: "type", Type: "varchar(32)", MappedTo: m("Implementation.type")},
			{Name: "description", Type: "text", MappedTo: m("Implementation.description")},
			{Name: "executor", Type: "varchar(64)", MappedTo: m("Implementation.executor")},
			{Name: "start_date", Type: "datetime", MappedTo: nil},
			{Name: "end_date", Type: "datetime", MappedTo: nil},
			{Name: "status", Type: "varchar(16)", MappedTo: m("Implementation.status")},
			{Name: "result", Type: "text", MappedTo: m("Implementation.result")},
		}},
		{Name: "CHECK_RECORD", Label: l("复核记录表"), Fields: []DataSourceObjField{
			{Name: "check_id", Type: "varchar(32)", MappedTo: m("CheckRecord.identity")},
			{Name: "task_id", Type: "varchar(32)", MappedTo: m("CheckRecord.task_ref")},
			{Name: "checker", Type: "varchar(64)", MappedTo: m("CheckRecord.checker")},
			{Name: "check_time", Type: "datetime", MappedTo: m("CheckRecord.check_time")},
			{Name: "check_type", Type: "varchar(32)", MappedTo: m("CheckRecord.type")},
			{Name: "score", Type: "decimal(5,2)", MappedTo: m("CheckRecord.score")},
			{Name: "conclusion", Type: "varchar(32)", MappedTo: m("CheckRecord.conclusion")},
			{Name: "issues", Type: "json", MappedTo: nil},
			{Name: "suggestions", Type: "text", MappedTo: nil},
		}},
		{Name: "REMINDER", Label: l("催办记录表"), Fields: []DataSourceObjField{
			{Name: "reminder_id", Type: "varchar(32)", MappedTo: m("Reminder.identity")},
			{Name: "node_id", Type: "varchar(32)", MappedTo: m("Reminder.node_ref")},
			{Name: "reminder_type", Type: "varchar(16)", MappedTo: m("Reminder.type")},
			{Name: "send_time", Type: "datetime", MappedTo: m("Reminder.send_time")},
			{Name: "recipient", Type: "varchar(64)", MappedTo: m("Reminder.recipient")},
			{Name: "channel", Type: "varchar(16)", MappedTo: nil},
			{Name: "content", Type: "text", MappedTo: nil},
			{Name: "ack_time", Type: "datetime", MappedTo: nil},
		}},
		{Name: "INSTRUCTION", Label: l("批示表"), Fields: []DataSourceObjField{
			{Name: "instruction_id", Type: "varchar(32)", MappedTo: m("Instruction.identity")},
			{Name: "item_id", Type: "varchar(32)", MappedTo: m("Instruction.item_ref")},
			{Name: "instructor", Type: "varchar(64)", MappedTo: m("Instruction.instructor")},
			{Name: "content", Type: "text", MappedTo: m("Instruction.content")},
			{Name: "instruct_time", Type: "datetime", MappedTo: m("Instruction.instruct_time")},
			{Name: "priority", Type: "varchar(16)", MappedTo: m("Instruction.priority")},
			{Name: "target_units", Type: "json", MappedTo: nil},
			{Name: "deadline", Type: "datetime", MappedTo: m("Instruction.deadline")},
			{Name: "status", Type: "varchar(16)", MappedTo: m("Instruction.status")},
		}},
		{Name: "OFFICIAL_DOC", Label: l("公文件表"), Fields: []DataSourceObjField{
			{Name: "doc_id", Type: "varchar(32)", MappedTo: m("OfficialDoc.identity")},
			{Name: "doc_no", Type: "varchar(64)", MappedTo: m("OfficialDoc.doc_no")},
			{Name: "title", Type: "varchar(256)", MappedTo: m("OfficialDoc.title")},
			{Name: "doc_type", Type: "varchar(32)", MappedTo: m("OfficialDoc.type")},
			{Name: "issuer", Type: "varchar(64)", MappedTo: m("OfficialDoc.issuer")},
			{Name: "issue_date", Type: "datetime", MappedTo: m("OfficialDoc.issue_date")},
			{Name: "urgency", Type: "varchar(16)", MappedTo: nil},
			{Name: "security_level", Type: "varchar(16)", MappedTo: nil},
			{Name: "status", Type: "varchar(16)", MappedTo: m("OfficialDoc.status")},
			{Name: "file_path", Type: "varchar(512)", MappedTo: nil},
		}},
		{Name: "DOC_COMMENT", Label: l("公文意见表"), Fields: []DataSourceObjField{
			{Name: "comment_id", Type: "varchar(32)", MappedTo: m("DocComment.identity")},
			{Name: "doc_id", Type: "varchar(32)", MappedTo: m("DocComment.doc_ref")},
			{Name: "commenter", Type: "varchar(64)", MappedTo: m("DocComment.commenter")},
			{Name: "content", Type: "text", MappedTo: m("DocComment.content")},
			{Name: "comment_time", Type: "datetime", MappedTo: m("DocComment.comment_time")},
			{Name: "comment_type", Type: "varchar(16)", MappedTo: nil},
		}},
		{Name: "TASK_ASSIGNMENT", Label: l("任务分配表"), Fields: []DataSourceObjField{
			{Name: "assign_id", Type: "varchar(32)", MappedTo: nil},
			{Name: "task_id", Type: "varchar(32)", MappedTo: m("Task.identity")},
			{Name: "unit_id", Type: "varchar(32)", MappedTo: m("UnitHolder.identity")},
			{Name: "assign_type", Type: "varchar(16)", MappedTo: nil},
			{Name: "assigned_at", Type: "datetime", MappedTo: nil},
			{Name: "assigned_by", Type: "varchar(64)", MappedTo: nil},
		}},
		{Name: "ITEM_CATEGORY", Label: l("专项分类表"), Fields: []DataSourceObjField{
			{Name: "category_id", Type: "varchar(32)", MappedTo: nil},
			{Name: "category_name", Type: "varchar(64)", MappedTo: m("SpecialItem.category")},
			{Name: "parent_id", Type: "varchar(32)", MappedTo: nil},
			{Name: "sort_order", Type: "int", MappedTo: nil},
			{Name: "icon", Type: "varchar(64)", MappedTo: nil},
			{Name: "description", Type: "text", MappedTo: nil},
		}},
		{Name: "TASK_PROGRESS_LOG", Label: l("进度日志表"), Fields: []DataSourceObjField{
			{Name: "log_id", Type: "varchar(32)", MappedTo: nil},
			{Name: "task_id", Type: "varchar(32)", MappedTo: m("Task.identity")},
			{Name: "old_progress", Type: "int", MappedTo: nil},
			{Name: "new_progress", Type: "int", MappedTo: m("Task.progress")},
			{Name: "operator", Type: "varchar(64)", MappedTo: nil},
			{Name: "operate_time", Type: "datetime", MappedTo: nil},
			{Name: "remark", Type: "text", MappedTo: nil},
		}},
		{Name: "UNIT_CONTACT", Label: l("单位联系人表"), Fields: []DataSourceObjField{
			{Name: "contact_id", Type: "varchar(32)", MappedTo: nil},
			{Name: "unit_id", Type: "varchar(32)", MappedTo: m("UnitHolder.identity")},
			{Name: "contact_name", Type: "varchar(64)", MappedTo: nil},
			{Name: "phone", Type: "varchar(20)", MappedTo: nil},
			{Name: "email", Type: "varchar(128)", MappedTo: nil},
			{Name: "is_primary", Type: "tinyint", MappedTo: nil},
		}},
		{Name: "FEEDBACK_ATTACHMENT", Label: l("反馈附件表"), Fields: []DataSourceObjField{
			{Name: "attach_id", Type: "varchar(32)", MappedTo: nil},
			{Name: "feedback_id", Type: "varchar(32)", MappedTo: m("Feedback.identity")},
			{Name: "file_name", Type: "varchar(256)", MappedTo: nil},
			{Name: "file_path", Type: "varchar(512)", MappedTo: nil},
			{Name: "file_size", Type: "bigint", MappedTo: nil},
			{Name: "upload_time", Type: "datetime", MappedTo: nil},
		}},
		{Name: "SCORE_RULE", Label: l("评分规则表"), Fields: []DataSourceObjField{
			{Name: "rule_id", Type: "varchar(32)", MappedTo: nil},
			{Name: "rule_name", Type: "varchar(128)", MappedTo: nil},
			{Name: "category", Type: "varchar(32)", MappedTo: nil},
			{Name: "weight", Type: "decimal(5,2)", MappedTo: nil},
			{Name: "max_score", Type: "decimal(5,2)", MappedTo: nil},
			{Name: "description", Type: "text", MappedTo: nil},
			{Name: "enabled", Type: "tinyint", MappedTo: nil},
		}},
		{Name: "SYSTEM_CONFIG", Label: l("系统配置表"), Fields: []DataSourceObjField{
			{Name: "config_key", Type: "varchar(64)", MappedTo: nil},
			{Name: "config_value", Type: "text", MappedTo: nil},
			{Name: "description", Type: "varchar(256)", MappedTo: nil},
			{Name: "updated_at", Type: "datetime", MappedTo: nil},
			{Name: "updated_by", Type: "varchar(64)", MappedTo: nil},
		}},
		{Name: "AUDIT_LOG", Label: l("审计日志表"), Fields: []DataSourceObjField{
			{Name: "log_id", Type: "varchar(32)", MappedTo: nil},
			{Name: "operator", Type: "varchar(64)", MappedTo: nil},
			{Name: "action", Type: "varchar(32)", MappedTo: nil},
			{Name: "target_type", Type: "varchar(32)", MappedTo: nil},
			{Name: "target_id", Type: "varchar(32)", MappedTo: nil},
			{Name: "detail", Type: "json", MappedTo: nil},
			{Name: "operate_time", Type: "datetime", MappedTo: nil},
			{Name: "ip_address", Type: "varchar(45)", MappedTo: nil},
		}},
	}
}

// buildGongwenObjects 公文流转系统 4 表 · 38 字段 · 映射 12/38。
func buildGongwenObjects(m func(string) *string) []DataSourceObject {
	l := func(s string) *string { return &s }
	return []DataSourceObject{
		{Name: "GW_DOCUMENT", Label: l("公文主表"), Fields: []DataSourceObjField{
			{Name: "doc_id", Type: "varchar(32)", MappedTo: m("OfficialDoc.identity")},
			{Name: "doc_no", Type: "varchar(64)", MappedTo: m("OfficialDoc.doc_no")},
			{Name: "title", Type: "varchar(256)", MappedTo: m("OfficialDoc.title")},
			{Name: "doc_type", Type: "varchar(32)", MappedTo: m("OfficialDoc.type")},
			{Name: "draft_unit", Type: "varchar(128)", MappedTo: nil},
			{Name: "drafter", Type: "varchar(64)", MappedTo: m("OfficialDoc.issuer")},
			{Name: "issue_date", Type: "datetime", MappedTo: m("OfficialDoc.issue_date")},
			{Name: "urgency", Type: "varchar(16)", MappedTo: nil},
			{Name: "security_level", Type: "varchar(16)", MappedTo: nil},
			{Name: "status", Type: "varchar(16)", MappedTo: m("OfficialDoc.status")},
			{Name: "file_path", Type: "varchar(512)", MappedTo: nil},
			{Name: "keywords", Type: "varchar(256)", MappedTo: nil},
		}},
		{Name: "GW_FLOW_RECORD", Label: l("流转记录表"), Fields: []DataSourceObjField{
			{Name: "record_id", Type: "varchar(32)", MappedTo: nil},
			{Name: "doc_id", Type: "varchar(32)", MappedTo: m("OfficialDoc.identity")},
			{Name: "from_unit", Type: "varchar(128)", MappedTo: nil},
			{Name: "to_unit", Type: "varchar(128)", MappedTo: nil},
			{Name: "flow_type", Type: "varchar(16)", MappedTo: nil},
			{Name: "send_time", Type: "datetime", MappedTo: nil},
			{Name: "receive_time", Type: "datetime", MappedTo: nil},
			{Name: "handler", Type: "varchar(64)", MappedTo: nil},
			{Name: "opinion", Type: "text", MappedTo: nil},
		}},
		{Name: "GW_COMMENT", Label: l("公文意见表"), Fields: []DataSourceObjField{
			{Name: "comment_id", Type: "varchar(32)", MappedTo: m("DocComment.identity")},
			{Name: "doc_id", Type: "varchar(32)", MappedTo: m("DocComment.doc_ref")},
			{Name: "commenter", Type: "varchar(64)", MappedTo: m("DocComment.commenter")},
			{Name: "content", Type: "text", MappedTo: m("DocComment.content")},
			{Name: "comment_time", Type: "datetime", MappedTo: m("DocComment.comment_time")},
			{Name: "comment_type", Type: "varchar(16)", MappedTo: nil},
			{Name: "parent_id", Type: "varchar(32)", MappedTo: nil},
			{Name: "status", Type: "varchar(16)", MappedTo: nil},
		}},
		{Name: "GW_ATTACHMENT", Label: l("公文附件表"), Fields: []DataSourceObjField{
			{Name: "attach_id", Type: "varchar(32)", MappedTo: nil},
			{Name: "doc_id", Type: "varchar(32)", MappedTo: nil},
			{Name: "file_name", Type: "varchar(256)", MappedTo: nil},
			{Name: "file_path", Type: "varchar(512)", MappedTo: nil},
			{Name: "file_size", Type: "bigint", MappedTo: nil},
			{Name: "file_type", Type: "varchar(32)", MappedTo: nil},
			{Name: "upload_time", Type: "datetime", MappedTo: nil},
			{Name: "uploader", Type: "varchar(64)", MappedTo: nil},
			{Name: "version", Type: "int", MappedTo: nil},
		}},
	}
}

// buildDuchaSeeds 构造 5 条督查数据源种子记录（含 objects/directory）。
func buildDuchaSeeds(now time.Time, m func(string) *string) []*DataSourceRecord {
	return []*DataSourceRecord{
		{
			ID: "ds-ducha-01", Name: "督查编码系统", Category: "db", Type: "Oracle",
			Level: "readwrite", Status: "ok",
			Connection: map[string]any{"host": "10.8.1.50", "port": 1521, "database": "DUCHA_PROD", "service_name": "ducha"},
			CreatedAt:  now.Add(-30 * time.Minute),
			UpdatedAt:  now.Add(-30 * time.Minute),
			Objects:    buildDuchaObjects(m),
		},
		{
			ID: "ds-ducha-02", Name: "组织人事系统", Category: "api", Type: "REST",
			Level: "read", Status: "ok",
			Connection: map[string]any{"base_url": "https://hr.gov.internal/api/v2"},
			CreatedAt:  now.Add(-6 * time.Hour),
			UpdatedAt:  now.Add(-6 * time.Hour),
			Objects: []DataSourceObject{
				{Name: "GET /orgs", ExtractPath: "$.data[*]", Fields: []DataSourceObjField{
					{Name: "org_id", Type: "varchar(32)", MappedTo: m("UnitHolder.identity")},
					{Name: "org_name", Type: "varchar(128)", MappedTo: m("UnitHolder.name")},
					{Name: "parent_id", Type: "varchar(32)", MappedTo: nil},
					{Name: "org_level", Type: "int", MappedTo: m("UnitHolder.level")},
					{Name: "leader", Type: "varchar(64)", MappedTo: m("UnitHolder.leader")},
				}},
				{Name: "GET /staffs", ExtractPath: "$.data[*]", Fields: []DataSourceObjField{
					{Name: "staff_id", Type: "varchar(32)", MappedTo: m("UnitHolder.identity")},
					{Name: "name", Type: "varchar(64)", MappedTo: m("UnitHolder.name")},
					{Name: "dept_id", Type: "varchar(32)", MappedTo: nil},
					{Name: "position", Type: "varchar(64)", MappedTo: m("UnitHolder.position")},
					{Name: "phone", Type: "varchar(20)", MappedTo: nil},
				}},
				{Name: "GET /roles", ExtractPath: "$.data[*]", Fields: []DataSourceObjField{
					{Name: "role_id", Type: "varchar(32)", MappedTo: nil},
					{Name: "role_name", Type: "varchar(64)", MappedTo: nil},
					{Name: "staff_ids", Type: "json", MappedTo: nil},
					{Name: "permissions", Type: "json", MappedTo: m("UnitHolder.permissions")},
					{Name: "scope", Type: "varchar(32)", MappedTo: nil},
				}},
			},
		},
		{
			ID: "ds-ducha-03", Name: "公文流转系统", Category: "db", Type: "Oracle",
			Level: "read", Status: "ok",
			Connection: map[string]any{"host": "10.8.1.51", "port": 1521, "database": "GW_PROD", "service_name": "gongwen"},
			CreatedAt:  now.Add(-3 * time.Hour),
			UpdatedAt:  now.Add(-3 * time.Hour),
			Objects:    buildGongwenObjects(m),
		},
		{
			ID: "ds-ducha-04", Name: "AI 审核服务", Category: "api", Type: "REST",
			Level: "read", Status: "ok",
			Connection: map[string]any{"base_url": "https://ai-review.gov.internal/v1"},
			CreatedAt:  now,
			UpdatedAt:  now,
			Objects: []DataSourceObject{
				{Name: "POST /review/check", ExtractPath: "$.result", Fields: []DataSourceObjField{
					{Name: "task_id", Type: "varchar(64)", MappedTo: m("CheckRecord.task_ref")},
					{Name: "score", Type: "decimal(5,2)", MappedTo: m("CheckRecord.score")},
					{Name: "conclusion", Type: "varchar(32)", MappedTo: m("CheckRecord.conclusion")},
					{Name: "detail", Type: "json", MappedTo: nil},
				}},
				{Name: "POST /review/feedback-quality", ExtractPath: "$.result", Fields: []DataSourceObjField{
					{Name: "feedback_id", Type: "varchar(64)", MappedTo: m("Feedback.identity")},
					{Name: "quality_score", Type: "decimal(5,2)", MappedTo: m("Feedback.quality_score")},
					{Name: "issues", Type: "json", MappedTo: m("Feedback.issues")},
				}},
				{Name: "GET /review/stats", ExtractPath: "$.data", Fields: []DataSourceObjField{
					{Name: "total_reviewed", Type: "int", MappedTo: nil},
					{Name: "pass_rate", Type: "decimal(5,2)", MappedTo: nil},
					{Name: "avg_score", Type: "decimal(5,2)", MappedTo: nil},
				}},
			},
		},
		{
			ID: "ds-ducha-05", Name: "附件存储 NAS", Category: "file", Type: "NAS",
			Level: "read", Status: "pending",
			Connection: map[string]any{"path": "//nas.gov.internal/ducha-attachments/"},
			CreatedAt:  now,
			UpdatedAt:  now,
			Directory: &FileDirectoryInfo{
				Format: "Mixed", Encoding: "UTF-8", Delimiter: "",
				Strategy: "待配置",
				Tree:     "ducha-attachments/\n  └─ (待接入)",
			},
			Objects: []DataSourceObject{},
		},
	}
}

// seedDuchaPermissions 写入 3 条数据源的权限种子（忽略单行插入错误）。
func seedDuchaPermissions(ctx context.Context, db *sql.DB) error {
	perms := []struct {
		sourceID string
		perms    []*DataSourcePermission
	}{
		{"ds-ducha-01", []*DataSourcePermission{
			{Role: "督查管理员", Level: "读写", GrantedBy: "系统默认", Expires: "永久"},
			{Role: "督查员", Level: "读取", GrantedBy: "系统默认", Expires: "永久"},
		}},
		{"ds-ducha-02", []*DataSourcePermission{
			{Role: "督查管理员", Level: "读取", GrantedBy: "人事系统对接", Expires: "永久"},
		}},
		{"ds-ducha-03", []*DataSourcePermission{
			{Role: "督查管理员", Level: "读取", GrantedBy: "公文系统对接", Expires: "永久"},
		}},
	}

	d := sqlutil.DetectDialect(db)
	q := sqlutil.Rebind(d, `INSERT INTO data_source_permission (source_id, role, level, granted_by, expires) VALUES (?, ?, ?, ?, ?)`)
	for _, p := range perms {
		for _, perm := range p.perms {
			_, _ = db.ExecContext(ctx, q, p.sourceID, perm.Role, perm.Level, perm.GrantedBy, perm.Expires)
		}
	}
	return nil
}
