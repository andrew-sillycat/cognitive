import unittest

from runner import handle


class RunnerTest(unittest.TestCase):
    def test_python_function_and_validation(self):
        source = "import math\ndef main(inputs):\n    return sum(math.sqrt(x) for x in inputs['values'])\n"
        request = {"source": source, "entry": "main", "mode": "validate"}
        self.assertIsNone(handle(request))
        request.update(mode="run", inputs={"values": [4, 9]})
        self.assertEqual(handle(request), 5)

    def test_invalid_entry_and_syntax(self):
        for source in ["def main(:", "def other(inputs): return 1", "def main(a, b): return a", "def main(inputs={}): return inputs"]:
            with self.assertRaises((ValueError, SyntaxError)):
                handle({"source": source, "entry": "main", "mode": "validate"})

    def test_validation_does_not_execute_module(self):
        source = "raise RuntimeError('must not execute')\ndef main(inputs): return 1"
        self.assertIsNone(handle({"source": source, "entry": "main", "mode": "validate"}))


if __name__ == "__main__":
    unittest.main()
