import json
import unittest
from pathlib import Path

from algorithms.merge_sort import merge_sort

FIXTURES = Path(__file__).resolve().parents[2] / "fixtures" / "merge_sort.json"


class MergeSortTests(unittest.TestCase):
    def test_shared_fixtures(self):
        for case in json.loads(FIXTURES.read_text()):
            original = list(case["input"])
            with self.subTest(case=case):
                self.assertEqual(merge_sort(original), case["expected"])
                self.assertEqual(original, case["input"])


if __name__ == "__main__":
    unittest.main()
