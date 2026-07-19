from __future__ import annotations

import importlib.util
import sys
import tempfile
import unittest
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]


def load_module(name: str, path: Path):
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    assert spec and spec.loader
    sys.modules[name] = module
    spec.loader.exec_module(module)
    return module


mineru = load_module("cognitive_mineru_provider", ROOT / "mineru" / "provider.py")
paddle = load_module("cognitive_paddle_provider", ROOT / "paddleocr" / "provider.py")
schema_extractor = load_module(
    "cognitive_schema_extractor_provider", ROOT / "schema-extractor" / "provider.py"
)


class ProviderContractTest(unittest.TestCase):
    def test_mineru_content_list_normalizes_layout_and_evidence(self):
        payload = [
            {"type": "title", "text": "经济运行分析", "text_level": 1, "page_idx": 0, "bbox": [1, 2, 3, 4]},
            {"type": "table", "table_body": "<table><tr><td>GDP</td><td>3.2%</td></tr></table>", "page_idx": 1},
        ]
        blocks = mineru.normalize_content_list(payload, Path("report.pdf"), "3.4.4")
        self.assertEqual([item["block_kind"] for item in blocks], ["heading", "table_row"])
        self.assertEqual(blocks[0]["_source_page"], 1)
        self.assertEqual(blocks[1]["_source_page"], 2)
        self.assertIn("GDP", blocks[1]["text"])
        self.assertFalse(blocks[0]["_ocr_required"])

    def test_mineru_table_normalization_preserves_rows_and_cells(self):
        payload = [{
            "type": "table",
            "table_body": "<table><tr><th>行业</th><th>增速</th></tr><tr><td>金融业</td><td>19.8</td></tr></table>",
            "page_idx": 0,
        }]
        blocks = mineru.normalize_content_list(payload, Path("report.pdf"), "3.4.4")
        self.assertEqual(blocks[0]["text"], "行业\t增速\n金融业\t19.8")

    def test_mineru_v2_page_blocks_normalize_nested_semantic_content(self):
        payload = [[
            {
                "type": "title",
                "content": {"title_content": [{"type": "text", "content": "月度经济运行"}], "level": 2},
                "bbox": [1, 2, 3, 4],
            },
            {
                "type": "paragraph",
                "content": {"paragraph_content": [{"type": "text", "content": "经济保持增长"}]},
            },
            {
                "type": "table",
                "content": {"html": "<table><tr><td>增加值</td><td>3.1%</td></tr></table>"},
            },
        ]]
        blocks = mineru.normalize_content_list(payload, Path("report.pdf"), "3.4.4")
        self.assertEqual([item["block_kind"] for item in blocks], ["heading", "paragraph", "table_row"])
        self.assertEqual([item["_source_page"] for item in blocks], [1, 1, 1])
        self.assertEqual(blocks[0]["heading_level"], 2)
        self.assertEqual(blocks[1]["text"], "经济保持增长")
        self.assertIn("增加值", blocks[2]["text"])

    def test_mineru_image_evidence_can_flow_to_ocr(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / "images").mkdir()
            (root / "images" / "chart.png").write_bytes(b"png-evidence")
            payload = [[{
                "type": "chart",
                "content": {
                    "image_source": {"path": "images/chart.png"},
                    "content": "",
                    "chart_caption": [{"type": "text", "content": "走势图"}],
                },
            }]]
            blocks = mineru.normalize_content_list(payload, Path("report.pdf"), "3.4.4", root)
            self.assertEqual(len(blocks), 1)
            self.assertTrue(blocks[0]["_ocr_required"])
            self.assertEqual(blocks[0]["_ocr_reason"], "missing_image_text")
            self.assertTrue(blocks[0]["_ocr_image_base64"])
            self.assertTrue(blocks[0]["_ocr_image_digest"].startswith("sha256:"))

    def test_paddle_result_unwraps_json_contract(self):
        class Result:
            json = {"res": {"rec_texts": ["增加值"], "rec_scores": [0.98]}}

        payload = paddle._result_payload(Result())
        self.assertEqual(payload["rec_texts"], ["增加值"])

    def test_schema_extractor_prefers_longest_industry_alias(self):
        self.assertEqual(
            schema_extractor._industry("非营利性服务业（占比 8.2%）"),
            ("non-profitable-services", "非营利性服务业"),
        )
        self.assertEqual(
            schema_extractor._industry("营利性服务业增加值"),
            ("profitable-services", "营利性服务业"),
        )

    def test_schema_extractor_emits_four_schema_bound_candidate_kinds(self):
        table = (
            "行业\t1-10月模拟\t增速\t拉动力\t1-9月\t拉动力\t比1-9月\t拉动力\n"
            "金融业（占41.1%）\t2167\t19.8\t7.45\t21.4\t8.03\t-1.6\t-0.58\n"
            "营利性服务业（占19.0%）\t1002\t5.0\t0.94\t5.4\t1.03\t-0.4\t-0.09"
        )
        chunks = [
            {
                "_chunk_id": "chunk-table", "_document_digest": "sha256:abc",
                "_source_path": "/evidence/report.pdf", "_source_page": 3,
                "_source_block_start": 8, "_source_block_end": 9,
                "_evidence_ref": "/evidence/report.pdf#page=3&blocks=8-9", "text": table,
            },
            {
                "_chunk_id": "chunk-claim", "_document_digest": "sha256:abc",
                "_source_path": "/evidence/report.pdf", "_source_page": 4,
                "_source_block_start": 10, "_source_block_end": 10,
                "_evidence_ref": "/evidence/report.pdf#page=4&blocks=10-10",
                "text": "金融业增速回落，主要是受证券交易额增速放缓影响。",
            },
        ]
        context = {
            "tenant_id": "tenant-a", "source_path": "/evidence/2025年1-10月报告.pdf",
            "document_digest": "sha256:abc", "document_provider": "mineru",
            "document_provider_version": "3.4.4", "first_chunk_id": "chunk-table",
            "text": "2025年第38期\n福田区 1-10 月经济运行分析\n严禁外传\n2025年11月25日",
        }

        def run(target, properties):
            return schema_extractor.extract({
                "target": {"kind": "entity", "ref": target},
                "schema": {"properties": {name: {} for name in properties}},
                "document_context": context, "chunks": chunks,
            })["candidates"]

        evidence = run("evidence", [
            "evidence_id", "artifact_id", "page_start", "page_end", "block_start", "block_end",
            "content_digest", "content_ref", "parser", "parser_version",
        ])
        industries = run("industry-performance", [
            "industry_id", "region_id", "period_id", "release_id", "total_value",
            "growth_rate", "gdp_share", "gdp_pull_pp", "evidence_refs",
        ])
        facts = run("indicator-fact", [
            "tenant_id", "indicator_version_id", "region_id", "subject_id", "period_id",
            "measure_type", "value", "value_qualifier", "unit", "statistic_state",
            "quality_state", "revision", "evidence_refs",
        ])
        claims = run("analysis-claim", [
            "claim_id", "claim_type", "subject_ref", "period_id", "statement",
            "assertion_level", "supporting_fact_ids", "evidence_refs", "review_state",
        ])
        self.assertEqual(len(evidence), 2)
        self.assertEqual(len(industries), 2)
        self.assertEqual(len(facts), 10)
        self.assertEqual(len(claims), 1)
        period_object_id = schema_extractor._entity_id("period", {"period_code": "2025-M10-YTD"})
        self.assertEqual(industries[0]["properties"]["period_id"], period_object_id)
        self.assertEqual(facts[0]["properties"]["tenant_id"], "tenant-a")
        self.assertEqual(claims[0]["properties"]["claim_type"], "contributing_factor")
        self.assertEqual(
            industries[0]["properties"]["evidence_refs"][0],
            schema_extractor._entity_id(
                "evidence", {"evidence_id": evidence[0]["properties"]["evidence_id"]}
            ),
        )

        support_specs = {
            "source-artifact": ["artifact_id", "title", "source_path", "media_type", "content_digest", "captured_at", "secrecy_level", "content_ref", "parser_profile"],
            "region": ["region_id", "name", "level", "valid_from"],
            "period": ["period_code", "year", "start_month", "end_month", "period_type"],
            "industry-definition": ["industry_code", "version", "name", "valid_from"],
            "any-business-subject": ["subject_id", "subject_type", "subject_ref", "name", "region_id"],
            "indicator-concept": ["concept_code", "canonical_name", "business_meaning", "preferred_direction"],
            "indicator-definition-version": ["indicator_code", "version", "concept_id", "name", "industry_id", "statistical_scope", "default_unit", "aggregation_type", "valid_from"],
            "indicator-set-edition": ["set_code", "version", "indicator_version_ids", "expected_indicator_count", "effective_from"],
            "economic-monitoring-series": ["tenant_id", "region_id", "series_code", "name", "valid_from"],
            "economic-analysis-year-edition": ["series_id", "analysis_year", "edition_version", "default_indicator_set_id", "default_methodology_revision_id", "status", "change_reason"],
            "methodology-revision": ["year_edition_id", "revision", "effective_from", "indicator_set_id", "formula_set_version", "comparison_policy_version", "assessment_policy_version", "procedure_version", "change_reason"],
            "monitoring-release": ["series_id", "year_edition_id", "methodology_revision_id", "period_id", "release_kind", "statistic_state", "revision", "published_at", "source_artifact_refs", "fact_snapshot_hash", "status"],
        }
        support = {target: run(target, properties) for target, properties in support_specs.items()}
        self.assertEqual({target: len(items) for target, items in support.items()}, {
            "source-artifact": 1, "region": 1, "period": 1, "industry-definition": 2,
            "any-business-subject": 3, "indicator-concept": 10,
            "indicator-definition-version": 10, "indicator-set-edition": 1,
            "economic-monitoring-series": 1, "economic-analysis-year-edition": 1,
            "methodology-revision": 1, "monitoring-release": 1,
        })
        self.assertEqual(support["source-artifact"][0]["properties"]["secrecy_level"], "secret")
        self.assertEqual(support["indicator-set-edition"][0]["properties"]["expected_indicator_count"], 10)
        region_object_id = schema_extractor._entity_id(
            "region", {"region_id": support["region"][0]["properties"]["region_id"]}
        )
        release_properties = support["monitoring-release"][0]["properties"]
        release_object_id = schema_extractor._entity_id(
            "monitoring-release",
            {
                "series_id": release_properties["series_id"],
                "period_id": release_properties["period_id"],
                "release_kind": release_properties["release_kind"],
                "revision": release_properties["revision"],
            },
        )
        artifact_properties = support["source-artifact"][0]["properties"]
        artifact_object_id = schema_extractor._entity_id(
            "source-artifact", {"artifact_id": artifact_properties["artifact_id"]}
        )
        financial_subject = next(
            item for item in support["any-business-subject"]
            if item["properties"]["subject_id"] == "subject:industry:financial"
        )["properties"]
        financial_subject_id = schema_extractor._entity_id(
            "any-business-subject", {"subject_id": financial_subject["subject_id"]}
        )
        financial_definition = next(
            item for item in support["indicator-definition-version"]
            if item["properties"]["indicator_code"] == "financial-value-added-total"
        )["properties"]
        financial_definition_id = schema_extractor._entity_id(
            "indicator-definition-version",
            {"indicator_code": financial_definition["indicator_code"], "version": financial_definition["version"]},
        )
        self.assertEqual(evidence[0]["properties"]["artifact_id"], artifact_object_id)
        self.assertEqual(facts[0]["properties"]["region_id"], region_object_id)
        self.assertEqual(facts[0]["properties"]["subject_id"], financial_subject_id)
        self.assertEqual(facts[0]["properties"]["indicator_version_id"], financial_definition_id)
        self.assertEqual(claims[0]["properties"]["subject_ref"], financial_subject_id)
        self.assertEqual(release_properties["source_artifact_refs"], [artifact_object_id])
        self.assertEqual(
            industries[0]["properties"]["release_id"],
            release_object_id,
        )


if __name__ == "__main__":
    unittest.main()
