import unittest
from algorithms.kruskal import kruskal

class KruskalTests(unittest.TestCase):
    def test_disconnected_negative_parallel(self):
        edges = [(0, 1, 4), (0, 1, -2), (1, 2, 1), (0, 2, 5), (3, 3, -9)]
        original = edges[:]
        self.assertEqual(kruskal(5, edges), [(0, 1, -2), (1, 2, 1)])
        self.assertEqual(edges, original)

    def test_empty_and_invalid(self):
        self.assertEqual(kruskal(0, []), [])
        with self.assertRaises(ValueError):
            kruskal(2, [(0, 2, 1)])
        with self.assertRaises(ValueError):
            kruskal(-1, [])
