import importlib.util
import tempfile
import unittest
import zipfile
from pathlib import Path


HERE = Path(__file__).resolve().parent
SPEC = importlib.util.spec_from_file_location("local_parser_provider", HERE / "provider.py")
MODULE = importlib.util.module_from_spec(SPEC)
assert SPEC and SPEC.loader
SPEC.loader.exec_module(MODULE)


class LocalParserTest(unittest.TestCase):
    def test_pptx_emits_slide_locators(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "sample.pptx"
            with zipfile.ZipFile(path, "w") as package:
                package.writestr(
                    "ppt/slides/slide1.xml",
                    '<p:sld xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main" '
                    'xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main">'
                    '<a:p><a:r><a:t>标题</a:t></a:r></a:p>'
                    '<a:p><a:r><a:t>正文</a:t></a:r></a:p></p:sld>',
                )
            blocks = MODULE._pptx(str(path))
            self.assertEqual([item["block_kind"] for item in blocks], ["heading", "paragraph"])
            self.assertEqual(blocks[0]["_source_slide"], 1)

    def test_xlsx_emits_sheet_and_rows(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "sample.xlsx"
            with zipfile.ZipFile(path, "w") as package:
                package.writestr(
                    "xl/worksheets/sheet1.xml",
                    '<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">'
                    '<sheetData><row r="1"><c r="A1" t="inlineStr"><is><t>指标</t></is></c>'
                    '<c r="B1" t="inlineStr"><is><t>值</t></is></c></row></sheetData></worksheet>',
                )
            blocks = MODULE._xlsx(str(path))
            self.assertEqual(blocks[0]["block_kind"], "heading")
            self.assertEqual(blocks[1]["block_kind"], "table_row")
            self.assertEqual(blocks[1]["text"], "指标\t值")
            self.assertEqual(blocks[1]["_source_sheet"], 1)


if __name__ == "__main__":
    unittest.main()
