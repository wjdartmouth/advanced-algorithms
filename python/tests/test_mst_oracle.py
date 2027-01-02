import itertools
import unittest
from algorithms.kruskal import kruskal
from algorithms.prim import prim
from algorithms.forest_validation import validate_forest


def components(n, edges):
    groups = [{i} for i in range(n)]
    for u, v, _ in edges:
        a = next(g for g in groups if u in g)
        b = next(g for g in groups if v in g)
        if a is not b:
            groups.remove(b)
            a.update(b)
    return {frozenset(g) for g in groups}


class TestMSTOracle(unittest.TestCase):
    def test_all_four_vertex_graphs(self):
        pairs = list(itertools.combinations(range(4), 2))
        for mask in range(64):
            edges = [(u, v, i % 3 - 1) for i, (u, v) in enumerate(pairs)
                     if mask & (1 << i)]
            target = components(4, edges)
            count = 4 - len(target)
            best = min(sum(e[2] for e in subset)
                       for subset in itertools.combinations(edges, count)
                       if components(4, subset) == target)
            for algorithm in (kruskal, prim):
                with self.subTest(mask=mask, algorithm=algorithm.__name__):
                    result = algorithm(4, edges)
                    validate_forest(4, edges, result)
                    self.assertEqual(len(result), count, mask)
                    self.assertEqual(components(4, result), target, mask)
                    self.assertEqual(sum(e[2] for e in result), best, mask)
                    self.assertTrue(all(e in edges for e in result), mask)
