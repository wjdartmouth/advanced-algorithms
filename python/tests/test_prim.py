import json
import unittest
from pathlib import Path
from algorithms.prim import prim
from algorithms.kruskal import kruskal


class PrimTests(unittest.TestCase):
    def test_fixtures(self):
        cases = json.loads((Path(__file__).resolve().parents[2] / "fixtures/mst.json").read_text())
        for c in cases:
            with self.subTest(name=c["name"]):
                edges = [tuple(e) for e in c["edges"]]
                before = edges[:]
                result = prim(c["n"], edges)
                self.assertEqual(len(result), c["count"])
                self.assertEqual(sum(e[2] for e in result), c["weight"])
                self.assertTrue(all(e in edges for e in result))
                self.assertEqual(edges, before)

    def test_all_four_vertex_graphs(self):
        pairs = [(u, v, u-v) for u in range(4) for v in range(u+1, 4)]
        for mask in range(64):
            edges = [e for i, e in enumerate(pairs) if mask & (1 << i)]
            a, b = prim(4, edges), kruskal(4, edges)
            self.assertEqual((len(a), sum(e[2] for e in a)), (len(b), sum(e[2] for e in b)))

    def test_invalid(self):
        for n, edges in [(-1, []), (2, [(0, 2, 1)]), (2, [(-1, 0, 1)])]:
            with self.assertRaises(ValueError):
                prim(n, edges)
