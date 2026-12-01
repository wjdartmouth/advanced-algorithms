import json
import unittest
from pathlib import Path

from algorithms.binary_search import binary_search

FIXTURES = Path(__file__).resolve().parents[2] / "fixtures" / "binary_search.json"


class BinarySearchTests(unittest.TestCase):
    def test_shared_fixtures(self):
        for case in json.loads(FIXTURES.read_text()):
            with self.subTest(case=case):
                self.assertEqual(binary_search(case["values"], case["target"]), case["expected"])


if __name__ == "__main__":
    unittest.main()
