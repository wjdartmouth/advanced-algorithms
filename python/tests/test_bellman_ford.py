import json
import random
import unittest
from pathlib import Path
from algorithms.bellman_ford import bellman_ford
from algorithms.dijkstra import dijkstra

class BellmanFordTests(unittest.TestCase):
    def test_fixtures(self):
        for c in json.loads((Path(__file__).resolve().parents[2] / "fixtures/bellman_ford.json").read_text()):
            g = {int(v): [(e["to"], e["weight"]) for e in edges] for v, edges in c["graph"].items()}
            if c.get("negative"):
                with self.assertRaisesRegex(ValueError, "negative cycle"):
                    bellman_ford(g, c["start"])
            else:
                self.assertEqual(bellman_ford(g, c["start"]), {int(v): d for v, d in c["dist"].items()})

    def test_nonnegative_oracle(self):
        rng = random.Random(170)
        for _ in range(100):
            g = {v: [(u, rng.randrange(10)) for u in range(8) if rng.random() < .25] for v in range(8)}
            self.assertEqual(bellman_ford(g, 0), dijkstra(g, 0))
