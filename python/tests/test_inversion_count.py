import json
import itertools
import unittest
from pathlib import Path
from algorithms.inversion_count import count_inversions

class InversionTests(unittest.TestCase):
    def test_fixtures(self):
        for case in json.loads((Path(__file__).resolve().parents[2] / "fixtures/inversion_count.json").read_text()):
            values = case["input"][:]
            self.assertEqual(count_inversions(values), case["expected"])
            self.assertEqual(values, case["input"])

    def test_exhaustive_small(self):
        for n in range(7):
            for a in itertools.product(range(3), repeat=n):
                expected = sum(x > y for i, x in enumerate(a) for y in a[i+1:])
                self.assertEqual(count_inversions(list(a)), expected)
