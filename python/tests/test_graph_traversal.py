import json
from pathlib import Path
import unittest

from algorithms.graph_traversal import bfs, dfs


class GraphTraversalTests(unittest.TestCase):
    def test_shared_fixtures(self):
        path = Path(__file__).resolve().parents[2] / "fixtures" / "graph_traversal.json"
        for case in json.loads(path.read_text()):
            graph = {int(k): v for k, v in case["graph"].items()}
            with self.subTest(case=case):
                self.assertEqual(bfs(graph, case["start"]), case["bfs"])
                self.assertEqual(dfs(graph, case["start"]), case["dfs"])
