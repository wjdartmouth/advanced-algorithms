import json
from pathlib import Path
import unittest
import random
from algorithms.dijkstra import dijkstra

class DijkstraTests(unittest.TestCase):
    def test_fixtures(self):
        for c in json.loads((Path(__file__).resolve().parents[2] / "fixtures/dijkstra.json").read_text()):
            graph = {int(v): [(e["to"], e["weight"]) for e in edges] for v, edges in c["graph"].items()}
            self.assertEqual(dijkstra(graph, c["start"]), {int(v): d for v, d in c["dist"].items()})

    def test_negative(self):
        with self.assertRaises(ValueError):
            dijkstra({9: [(8, -1)]}, 0)

    def test_oracle(self):
        rng = random.Random(170)
        for _ in range(100):
            graph = {v: [(u, rng.randrange(10)) for u in range(8) if rng.random() < .25] for v in range(8)}
            expected = {0: 0}
            for _ in range(7):
                for v, edges in graph.items():
                    if v in expected:
                        for u, w in edges:
                            expected[u] = min(expected.get(u, float("inf")), expected[v] + w)
            self.assertEqual(dijkstra(graph, 0), expected)
