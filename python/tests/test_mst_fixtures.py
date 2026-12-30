import json
import unittest
from pathlib import Path
from algorithms.kruskal import kruskal


class SharedMSTFixtures(unittest.TestCase):
    def test_shared_cases(self):
        cases = json.loads((Path(__file__).resolve().parents[2] / "fixtures" / "mst.json").read_text())
        for case in cases:
            with self.subTest(case=case["name"]):
                edges = [tuple(e) for e in case["edges"]]
                forest = kruskal(case["n"], edges)
                self.assertEqual(len(forest), case["count"])
                self.assertEqual(sum(e[2] for e in forest), case["weight"])
                self.assertTrue(all(e in edges for e in forest))
