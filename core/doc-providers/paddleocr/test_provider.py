import importlib.util
import shutil
import unittest
from pathlib import Path


HERE = Path(__file__).resolve().parent
SPEC = importlib.util.spec_from_file_location("local_ocr_provider", HERE / "provider.py")
MODULE = importlib.util.module_from_spec(SPEC)
assert SPEC and SPEC.loader
SPEC.loader.exec_module(MODULE)


class OCRProviderTest(unittest.TestCase):
    def test_language_contract_uses_installed_tesseract_data(self):
        binary = shutil.which("tesseract")
        if not binary:
            self.skipTest("tesseract is not installed")
        self.assertEqual(MODULE._languages("en", binary), "eng")

    def test_missing_language_fails_closed(self):
        binary = shutil.which("tesseract")
        if not binary:
            self.skipTest("tesseract is not installed")
        if "chi_sim" in MODULE.subprocess.run([binary, "--list-langs"], check=False, capture_output=True, text=True).stdout:
            self.skipTest("Chinese tessdata is installed")
        with self.assertRaises(RuntimeError):
            MODULE._languages("zh-CN", binary)


if __name__ == "__main__":
    unittest.main()
