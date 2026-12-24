package glossary

import (
	"context"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// TestMoziCE9B_StandardCodeStrictFormatAndTermBindings 验杀【墨子】CE-9B：standard_code 强格式校验与贯标落标清单追溯。
func TestMoziCE9B_StandardCodeStrictFormatAndTermBindings(t *testing.T) {
	ctx := context.Background()
	db, err := testsupabase.Open(t, "")

	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	store, err := NewSupabaseSourceTermStore(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	model := &schema.OntologyModel{
		Version: "1.0.0",
		Domain:  "credit",
		StructTypes: map[string]schema.StructTypeDef{
			"GuaranteeClause": {
				Alias: "担保条款",
				Fields: map[string]schema.StructFieldDef{
					"ratio_bps": {Type: "rate_bps", TermRef: "担保覆盖率"},
				},
			},
		},
		EntityTypes: map[string]schema.EntityTypeDef{
			"Company": {
				Alias: "授信企业",
				Properties: map[string]schema.PropertyDef{
					"uscc": {Type: "credit_code", TermRef: "统一社会信用代码", Semantic: &schema.SemanticDef{Alias: "社会信用码", Description: "18位代码"}},
				},
			},
		},
	}
	svc := NewSourceGlossaryService(snapshot.Static{Model: model}, store, nil, nil)

	// 1. 非法 standard_code（空格代替冒号、小写域前缀、自由散文备注）必须全部拒绝
	for _, badCode := range []string{"GB 32100-2015", "gb:32100-2015", "参考人行金融统计制度备注", ":32100", "GB:"} {
		if _, err := svc.CreateTerm(ctx, &SourceTerm{Term: "测试词条", StandardCode: badCode}); err == nil {
			t.Fatalf("CE-9B failed: expected standard_code %q to be rejected", badCode)
		}
	}

	// 2. 空串与合规 {大写标准域}:{编号} 必须放行并持久化
	emptyStd, err := svc.CreateTerm(ctx, &SourceTerm{Term: "担保覆盖率", Definition: "担保物净值覆盖敞口比例", StandardCode: ""})
	if err != nil || emptyStd.StandardCode != "" {
		t.Fatalf("CE-9B failed: empty standard_code should pass: %v", err)
	}
	usccTerm, err := svc.CreateTerm(ctx, &SourceTerm{
		Term:         "统一社会信用代码",
		Definition:   "法人和其他组织统一社会信用代码",
		StandardCode: "GB:32100-2015",
	})
	if err != nil || usccTerm.StandardCode != "GB:32100-2015" {
		t.Fatalf("CE-9B failed: valid GB:32100-2015 rejected: %v", err)
	}

	// 3. PATCH 更新为非法 standard_code 同样必须拦截
	if _, err := svc.UpdateTerm(ctx, usccTerm.ID, map[string]any{"standard_code": "free text"}); err == nil {
		t.Fatal("CE-9B failed: PATCH allowed free-text standard_code")
	}

	// 4. ListTermBindings 能完整追溯 Entity 属性与 Struct 子字段上的 term_ref 与对应 standard_code
	bindings, err := svc.ListTermBindings(ctx)
	if err != nil {
		t.Fatalf("ListTermBindings failed: %v", err)
	}
	if len(bindings.Items) != 2 {
		t.Fatalf("expected 2 term_ref bindings (entity + struct field), got %+v", bindings.Items)
	}
	foundEntityUSCC := false
	for _, item := range bindings.Items {
		if item.OwnerKind == "entity" && item.OwnerKey == "Company" && item.FieldKey == "uscc" && item.StandardCode == "GB:32100-2015" {
			foundEntityUSCC = true
		}
	}
	if !foundEntityUSCC {
		t.Fatalf("expected Company.uscc -> GB:32100-2015 binding in traceability list, got %+v", bindings.Items)
	}
}
