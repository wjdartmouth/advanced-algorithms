import json
import unittest
from pathlib import Path

from algorithms.quick_sort import quick_sort

FIXTURES = Path(__file__).resolve().parents[2] / "fixtures" / "quick_sort.json"


class QuickSortTests(unittest.TestCase):
    def test_shared_fixtures(self):
        for case in json.loads(FIXTURES.read_text()):
            values = list(case["input"])
            self.assertEqual(quick_sort(values), case["expected"])
            self.assertEqual(values, case["input"])


if __name__ == "__main__":
    unittest.main()
