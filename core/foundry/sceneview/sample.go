package sceneview

import "github.com/andrew-sillycat/cognitive/core/ontology/schema"

// A real model can share the domain and schema of the reference pack.
// Require an explicit sample marker before exposing any synthetic records.
func isSampleModel(m *schema.OntologyModel) bool {
	return m.Domain == "njcb_corporate_credit_dd" && m.Source != nil &&
		m.Source.Kind == "sample" && m.Source.SolutionID == "njcb-credit-dd-sample"
}

// These are synthetic scenario fixtures, never imported from a customer file.
// Values use the units and leaf paths in the NJCB runtime pack. Evidence codes
// indicate illustrative material locations, not documents received from a bank.
func sampleRecords(entity string) []Record {
	switch entity {
	case "CollateralAsset":
		return []Record{
			{ID: "DD-001", Label: "示例厂房 A", Values: map[string]any{
				"asset_cert_no": "DEMO-001", "collateral_kind": "industrial_plant", "book_value_fen": int64(520000000), "appraised_value_fen": int64(480000000), "discount_cap_bps": 6000, "lien_rank": 2, "prior_lien_fen": int64(80000000),
				"lease_info.is_leased": true, "lease_info.lessee_name": "示例承租方甲", "lease_info.lease_start_date": "2026-01-01", "lease_info.lease_end_date": "2028-12-31", "lease_info.annual_rent_fen": int64(16000000), "lease_info.has_waiver_letter": false,
			}, Evidence: map[string]string{
				"asset_cert_no": "M51 · 示例权证 1 页", "book_value_fen": "M09 · 示例附注 6 页", "appraised_value_fen": "M56 · 示例评估表 3 页", "prior_lien_fen": "M57 · 示例登记 2 页", "lien_rank": "M57 · 示例登记 2 页",
				"lease_info.is_leased": "M77 · 示例租约 1 页", "lease_info.lessee_name": "M77 · 示例租约 1 页", "lease_info.lease_start_date": "M77 · 示例租约 2 页", "lease_info.lease_end_date": "M77 · 示例租约 2 页", "lease_info.annual_rent_fen": "M77 · 示例租约 3 页", "lease_info.has_waiver_letter": "M78 · 示例材料未收齐",
			}},
			{ID: "DD-002", Label: "示例商铺 B", Values: map[string]any{
				"asset_cert_no": "DEMO-002", "collateral_kind": "commercial_realty", "book_value_fen": int64(230000000), "appraised_value_fen": int64(250000000), "discount_cap_bps": 5500, "lien_rank": 1, "prior_lien_fen": int64(0),
				"lease_info.is_leased": true, "lease_info.lessee_name": "示例承租方乙", "lease_info.lease_start_date": "2026-06-01", "lease_info.lease_end_date": "2029-05-31", "lease_info.has_waiver_letter": true,
			}, Evidence: map[string]string{
				"asset_cert_no": "M51 · 示例权证 1 页", "book_value_fen": "M09 · 示例附注 3 页", "appraised_value_fen": "M56 · 示例评估表 1 页", "prior_lien_fen": "M57 · 示例登记 1 页", "lien_rank": "M57 · 示例登记 1 页",
				"lease_info.is_leased": "M77 · 示例租约 1 页", "lease_info.lessee_name": "M77 · 示例租约 1 页", "lease_info.lease_start_date": "M77 · 示例租约 3 页", "lease_info.lease_end_date": "M77 · 示例租约 3 页", "lease_info.has_waiver_letter": "M78 · 示例承诺书 1 页",
			}},
			{ID: "DD-003", Label: "示例住宅 C", Values: map[string]any{
				"asset_cert_no": "DEMO-003", "collateral_kind": "residential", "book_value_fen": int64(135000000), "appraised_value_fen": int64(150000000), "discount_cap_bps": 7000, "lien_rank": 1, "prior_lien_fen": int64(0),
				"lease_info.is_leased": false, "lease_info.has_waiver_letter": false,
			}, Evidence: map[string]string{"asset_cert_no": "M51 · 示例权证 1 页", "appraised_value_fen": "M56 · 示例评估表 1 页", "lien_rank": "M57 · 示例登记 1 页", "lease_info.is_leased": "M77 · 示例无租赁声明"}},
		}
	case "BusinessContract":
		return []Record{{ID: "CON-001", Label: "示例采购合同", Values: map[string]any{
			"contract_no": "DEMO-CT-001", "contract_kind": "procurement", "amount_fen": int64(130000000), "settlement_mode": "按进度结算",
			"fulfillment_info.delivered_fen": int64(85000000), "fulfillment_info.invoiced_fen": int64(80000000), "fulfillment_info.settled_fen": int64(64000000),
		}, Evidence: map[string]string{"contract_no": "M27 · 示例合同 1 页", "amount_fen": "M27 · 示例合同 2 页", "fulfillment_info.delivered_fen": "M31 · 示例交付记录", "fulfillment_info.invoiced_fen": "M35 · 示例发票", "fulfillment_info.settled_fen": "M37 · 示例结算记录"}}}
	case "Organization":
		return []Record{{ID: "ORG-001", Label: "示例企业甲", Values: map[string]any{"credit_code": "DEMO-ORG-001", "legal_name": "示例企业甲", "reg_capital_fen": int64(500000000), "is_lgfv": false, "track": "manufacturing"}, Evidence: map[string]string{"credit_code": "M01 · 示例执照", "legal_name": "M01 · 示例执照", "reg_capital_fen": "M01 · 示例执照"}}}
	case "NaturalPerson":
		return []Record{{ID: "P-001", Label: "示例自然人", Values: map[string]any{"id_hash": "DEMO-P-001", "masked_name": "示例人甲", "credit_overdue_cnt": 0}, Evidence: map[string]string{}}}
	case "CreditFacility":
		return []Record{{ID: "FAC-001", Label: "示例流动资金融资", Values: map[string]any{"facility_id": "DEMO-FAC-001", "scope": "apply_this_case", "variety_code": "DEMO-WC", "nominal_amount_fen": int64(280000000), "exposure_amount_fen": int64(250000000), "margin_ratio_bps": 1000}, Evidence: map[string]string{"scope": "M40 · 示例融资资料"}}}
	}
	return nil
}
