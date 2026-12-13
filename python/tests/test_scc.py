import json
from pathlib import Path
import unittest
from algorithms.scc import kosaraju

class SCCTests(unittest.TestCase):
    def test_shared_fixtures(self):
        path = Path(__file__).resolve().parents[2] / "fixtures" / "scc.json"
        for case in json.loads(path.read_text()):
            graph = {int(k): v for k, v in case["graph"].items()}
            self.assertEqual(sorted(map(sorted, kosaraju(graph))), case["components"])

    def test_long_chain(self):
        self.assertEqual(len(kosaraju({i: [i+1] for i in range(5000)})), 5001)
