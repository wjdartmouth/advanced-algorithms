import json
import unittest
from pathlib import Path

from algorithms.forest_validation import validate_forest
from algorithms.kruskal import kruskal
from algorithms.prim import prim


FIXTURES = Path(__file__).resolve().parents[2] / "fixtures"


class ForestValidationTests(unittest.TestCase):
    def test_shared_validation_cases(self):
        cases = json.loads((FIXTURES / "forest_validation.json").read_text())
        for c in cases:
            with self.subTest(name=c["name"]):
                edges = [tuple(e) for e in c["edges"]]
                forest = [tuple(e) for e in c["forest"]]
                before = (edges[:], forest[:])
                if c["error"]:
                    with self.assertRaisesRegex(ValueError, c["error"]):
                        validate_forest(c["n"], edges, forest)
                else:
                    validate_forest(c["n"], edges, forest)
                self.assertEqual((edges, forest), before)

    def test_both_algorithms_on_shared_mst_cases(self):
        cases = json.loads((FIXTURES / "mst.json").read_text())
        for c in cases:
            for algorithm in (kruskal, prim):
                with self.subTest(name=c["name"], algorithm=algorithm.__name__):
                    edges = [tuple(e) for e in c["edges"]]
                    forest = algorithm(c["n"], edges)
                    validate_forest(c["n"], edges, forest)
                    self.assertEqual(len(forest), c["count"])
                    self.assertEqual(sum(e[2] for e in forest), c["weight"])

    def test_iterables_and_deep_chain(self):
        n = 5000
        edges = [(i, i + 1, -i) for i in range(n - 1)]
        validate_forest(n, iter(edges), ((v, u, w) for u, v, w in edges))
