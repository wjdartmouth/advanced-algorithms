import random
import unittest
from algorithms.scc import kosaraju, tarjan

class OracleTests(unittest.TestCase):
    def test_random_graphs(self):
        rng = random.Random(170)
        for n in range(1, 13):
            for _ in range(30):
                graph = {v: [w for w in range(n) if rng.random() < .25]
                         for v in range(n)}
                reach = [[v == w or w in graph[v] for w in range(n)]
                         for v in range(n)]
                for k in range(n):
                    for i in range(n):
                        for j in range(n):
                            reach[i][j] |= reach[i][k] and reach[k][j]
                expected = sorted({tuple(w for w in range(n)
                                         if reach[v][w] and reach[w][v])
                                   for v in range(n)})
                for algorithm in (kosaraju, tarjan):
                    self.assertEqual(sorted(tuple(sorted(c)) for c in algorithm(graph)), expected)
