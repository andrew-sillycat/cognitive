package modelcheck_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/modelcheck"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"gopkg.in/yaml.v3"
)

func hasIssueCode(report *modelcheck.ModelValidationReport, code string) bool {
	for _, issue := range report.Issues {
		if issue.Code == code {
			return true
		}
	}
	return false
}

// TestMoziBlindCounterExamples_APlusTypeSystem 逐条验杀【墨子】基于 A+ 契约盲推的 CE-1 ~ CE-10 必挂边界反例。
func TestMoziBlindCounterExamples_APlusTypeSystem(t *testing.T) {
	// CE-1: 已退役的 value_type_ref / value_type_version 无论在顶层属性、接口共享属性还是深层嵌套的 StructField 中（哪怕是空串 "" 或 null），必须显式报错拒绝，严禁静默吞掉。
	t.Run("CE-1_RetiredValueTypeFieldsRejectedEvenEmptyOrNested", func(t *testing.T) {
		rawYAML := []byte(`
version: "1.0.0"
domain: "mozi_ce1"
description: "retired value_type trap"
struct_types:
  NestedContact:
    alias: "联系人"
    fields:
      memo:
        type: string
        value_type_version: ""
interfaces:
  - name: SubjectIface
    alias: "主体接口"
    shared_properties:
      - name: code
        type: string
        value_type_ref: null
entity_types:
  Company:
    alias: "企业"
    identity_fields: ["id"]
    properties:
      id: { type: string, required: true, supply: { kind: declared } }
      legacy_prop:
        type: string
        value_type_ref: ""
        supply: { kind: declared }
    storage: { primary: relational }
    conflict_strategy: human_review
`)
		if _, err := loader.Parse(rawYAML); err == nil {
			t.Fatal("expected loader.Parse to reject invalid ontology YAML")
		}
		var m schema.OntologyModel
		if err := yaml.Unmarshal(rawYAML, &m); err != nil {
			t.Fatalf("yaml.Unmarshal failed: %v", err)
		}
		report := modelcheck.ValidateModel(&m)
		if !hasIssueCode(report, "property.value_type_retired") {
			t.Fatalf("CE-1 failed: expected property.value_type_retired, got %+v", report.Issues)
		}
		if !hasIssueCode(report, "struct.field_value_type_retired") {
			t.Fatalf("CE-1 failed: expected struct.field_value_type_retired on nested StructField, got %+v", report.Issues)
		}
		if !hasIssueCode(report, "interface.prop.value_type_retired") {
			t.Fatalf("CE-1 failed: expected interface.prop.value_type_retired on SharedProperty, got %+v", report.Issues)
		}
	})

	// CE-2: money_fen > 2^53 (9007199254740993) 大整数必须精确通过；浮点溢出/小数/字符串/布尔必拒。
	t.Run("CE-2_MoneyFenLargeInt64PrecisionAndNonIntegerRejection", func(t *testing.T) {
		if err := schema.ValidateScalarValue(schema.ValueTypeMoneyFen, json.Number("9007199254740993"), nil); err != nil {
			t.Fatalf("CE-2 failed: expected 9007199254740993 (2^53+1) to pass money_fen, got %v", err)
		}
		for _, badVal := range []any{
			json.Number("100.0"),
			json.Number("9223372036854775808"), // MaxInt64 + 1
			float64(100.25),
			"100",
			true,
		} {
			if err := schema.ValidateScalarValue(schema.ValueTypeMoneyFen, badVal, nil); err == nil {
				t.Fatalf("CE-2 failed: expected money_fen to reject %#v", badVal)
			}
		}
	})

	// CE-3: 内联 ValidationDef 只能收窄约束，绝不能放宽内置标量底线（如对 money_fen 写 pattern: "^.*$" 后喂字符串 "100"，或喂负值违反 min: 0）。
	t.Run("CE-3_InlineValidationIntersectionCannotRelaxBuiltinScalar", func(t *testing.T) {
		minZero := float64(0)
		relaxAttempt := &schema.ValidationDef{Pattern: "^.*$", Min: &minZero}
		if err := schema.ValidateScalarValue(schema.ValueTypeMoneyFen, "100", relaxAttempt); err == nil {
			t.Fatal("CE-3 failed: inline pattern relaxed money_fen to accept string")
		}
		if err := schema.ValidateScalarValue(schema.ValueTypeMoneyFen, int64(-5), &schema.ValidationDef{Min: &minZero}); err == nil {
			t.Fatal("CE-3 failed: negative money_fen bypassed inline min=0")
		}
		if err := schema.ValidateScalarValue(schema.ValueTypeMoneyFen, int64(500), &schema.ValidationDef{Min: &minZero}); err != nil {
			t.Fatalf("CE-3 failed: valid money_fen=500 rejected: %v", err)
		}
	})

	// CE-4: credit_code GB 32100-2015 18位统一社会信用代码（字符集禁 I/O/Z/S/V ∧ MOD 31 校验位）。
	t.Run("CE-4_CreditCodeCharsetAndMod31Checksum", func(t *testing.T) {
		// 标准真实合法样本：91350100M000100Y43
		if err := schema.ValidateScalarValue(schema.ValueTypeCreditCode, "91350100M000100Y43", nil); err != nil {
			t.Fatalf("CE-4 failed: valid GB 32100 credit_code rejected: %v", err)
		}
		// 含禁用字符 S（哪怕长度 18）必拒
		if err := schema.ValidateScalarValue(schema.ValueTypeCreditCode, "91S50100M000100Y43", nil); err == nil {
			t.Fatal("CE-4 failed: credit_code with forbidden char 'S' was accepted")
		}
		// 字符集全合法但最后一位校验位篡改（3 -> 4）必拒
		if err := schema.ValidateScalarValue(schema.ValueTypeCreditCode, "91350100M000100Y44", nil); err == nil {
			t.Fatal("CE-4 failed: credit_code with wrong MOD-31 check digit was accepted")
		}
	})

	// CE-5: id_card 校验位仅允许大写 X，小写 x 必拒。
	t.Run("CE-5_IDCardUppercaseXOnly", func(t *testing.T) {
		if err := schema.ValidateScalarValue(schema.ValueTypeIDCard, "11010519491231002X", nil); err != nil {
			t.Fatalf("CE-5 failed: valid uppercase-X id_card rejected: %v", err)
		}
		if err := schema.ValidateScalarValue(schema.ValueTypeIDCard, "11010519491231002x", nil); err == nil {
			t.Fatal("CE-5 failed: lowercase 'x' id_card was accepted")
		}
	})

	// CE-6: id_card 即使 MOD 11-2 校验位自洽，但生日为不存在的公历日期（如 1949-02-30）也必拒。
	t.Run("CE-6_IDCardValidChecksumWithImpossibleBirthdayRejected", func(t *testing.T) {
		// 构造前17位含 19490230 并精确计算使 MOD 11-2 校验位自洽的第 18 位
		prefix := "11010519490230001"
		weights := [17]int{7, 9, 10, 5, 8, 4, 2, 1, 6, 3, 7, 9, 10, 5, 8, 4, 2}
		checkChars := [11]byte{'1', '0', 'X', '9', '8', '7', '6', '5', '4', '3', '2'}
		sum := 0
		for i := 0; i < 17; i++ {
			sum += int(prefix[i]-'0') * weights[i]
		}
		forged := prefix + string(checkChars[sum%11])
		if err := schema.ValidateScalarValue(schema.ValueTypeIDCard, forged, nil); err == nil {
			t.Fatalf("CE-6 failed: impossible birthday id_card %q with valid checksum was accepted", forged)
		}
	})

	// CE-7: 封闭 TypeRef — struct_ref 仅在 type 为 struct 或 struct[] 时合法；type=list/string 带 struct_ref 或 type=struct 缺 struct_ref 必拒。
	t.Run("CE-7_ClosedTypeRefStructRefScoping", func(t *testing.T) {
		if _, err := schema.ResolvePropertyTypeRef("struct[]", "Money"); err != nil {
			t.Fatalf("CE-7 failed: struct[] + Money should pass: %v", err)
		}
		for _, bad := range [][2]string{
			{"list", "Money"},
			{"string", "Money"},
			{"struct", ""},
			{"struct[]", ""},
		} {
			if _, err := schema.ResolvePropertyTypeRef(bad[0], bad[1]); err == nil {
				t.Fatalf("CE-7 failed: expected (%q, %q) to be rejected", bad[0], bad[1])
			}
		}
	})

	// CE-8: 载体专属 EntityRef 边界 — PropertyDef 使用 object_ref 必拒；FunctionPort kind=value 同时携带 object_type_ref 必拒。
	t.Run("CE-8_EntityRefCarrierIsolation", func(t *testing.T) {
		if _, err := schema.ResolvePropertyTypeRef("object_ref", ""); err == nil {
			t.Fatal("CE-8 failed: PropertyDef allowed object_ref")
		}
		if _, err := schema.ResolveFunctionPortTypeRef(schema.FunctionPort{
			Name: "p", Kind: "value", Type: "int64", ObjectTypeRef: "Company",
		}); err == nil {
			t.Fatal("CE-8 failed: FunctionPort kind=value allowed object_type_ref")
		}
		if _, err := schema.ResolveFunctionPortTypeRef(schema.FunctionPort{
			Name: "snap", Kind: "object_snapshot", ObjectTypeRef: "Company",
		}); err != nil {
			t.Fatalf("CE-8 failed: valid FunctionPort object_snapshot rejected: %v", err)
		}
	})

	// CE-9 (Part A): term_ref 是纯语义弱引用，绝不驱动运行时校验器（属性为普通 string 且挂了“统一社会信用代码”术语，输入任意字符串必须通过）。
	t.Run("CE-9A_TermRefNeverDrivesRuntimeValidation", func(t *testing.T) {
		pd := schema.PropertyDef{Type: "string", TermRef: "统一社会信用代码"}
		if err := schema.ValidateScalarValue(pd.Type, "not-an-18-digit-code", pd.Validation); err != nil {
			t.Fatalf("CE-9A failed: term_ref leaked into runtime validation: %v", err)
		}
	})

	// CE-10: 目标同构映射 target_bindings 的五大违规组合全拦截 + 合法组合放行。
	t.Run("CE-10_TargetBindingsIsomorphicValidation", func(t *testing.T) {
		rawYAML := []byte(`
version: "1.0.0"
domain: "mozi_ce10"
description: "target_bindings checks"
dictionaries:
  - key: currency_dict
    alias: "币种字典"
    entries:
      - { code: "01", label: "CNY" }
entity_types:
  Contract:
    alias: "授信合同"
    identity_fields: ["id"]
    properties:
      id: { type: string, required: true, supply: { kind: sourced } }
      title: { type: string, supply: { kind: sourced } }
      amount_both: { type: struct, struct_ref: Money, supply: { kind: sourced } }
      amount_incomplete: { type: struct, struct_ref: Money, supply: { kind: sourced } }
      valid_amount: { type: struct, struct_ref: Money, supply: { kind: sourced, descriptor: { source_ref: wide_contract_table } } }
    bound_mappings:
      - key: wide_contract_table
        binds_entity: Contract
        identity_map: { cntr_id: id }
        target_bindings:
          title:
            fields:
              sub: col_a
          amount_both:
            column: raw_money_json
            fields:
              amount_fen: amt_col
              currency: ccy_col
          amount_incomplete:
            fields:
              amount_fen:
                column: amt_wan
                normalizer: evil_eval_script
              ghost_field:
                column: x_col
                dict_ref: missing_dict
          valid_amount:
            fields:
              amount_fen:
                column: amt_wan
                normalizer: wan_to_fen
              currency:
                column: ccy_code
                dict_ref: currency_dict
                default: CNY
    storage: { primary: relational }
    conflict_strategy: human_review
`)
		if _, err := loader.Parse(rawYAML); err == nil {
			t.Fatal("expected loader.Parse to reject invalid ontology YAML")
		}
		var m schema.OntologyModel
		if err := yaml.Unmarshal(rawYAML, &m); err != nil {
			t.Fatalf("yaml.Unmarshal failed: %v", err)
		}
		report := modelcheck.ValidateModel(&m)
		for _, wantCode := range []string{
			"mapping.scalar_fields_forbidden",
			"mapping.struct_ambiguous_binding",
			"mapping.normalizer_invalid",
			"mapping.struct_field_unknown",
			"mapping.dict_ref_dangling",
			"mapping.struct_required_field_missing",
		} {
			if !hasIssueCode(report, wantCode) {
				t.Fatalf("CE-10 failed: missing expected error %q in report: %+v", wantCode, report.Issues)
			}
		}
		for _, issue := range report.Issues {
			if strings.Contains(issue.Location, "valid_amount") {
				t.Fatalf("CE-10 failed: valid_amount binding triggered unexpected issue: %+v", issue)
			}
		}
	})
}
