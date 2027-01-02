"""Matched connected graph workloads; run with PYTHONPATH=python."""
from timeit import repeat
from algorithms.kruskal import kruskal
from algorithms.prim import prim
from algorithms.forest_validation import validate_forest


def graph(n, dense):
    return [(u, v, (u * 17 + v * 13) % 97 - 48)
            for u in range(n) for v in range(u + 1, n if dense else min(n, u + 5))]


def main():
    for n in (64, 128, 256):
        for dense in (False, True):
            edges = graph(n, dense)
            a, b = kruskal(n, edges), prim(n, edges)
            validate_forest(n, edges, a)
            validate_forest(n, edges, b)
            if len(a) != n - 1 or len(b) != n - 1 or sum(e[2] for e in a) != sum(e[2] for e in b):
                raise RuntimeError("forest mismatch")
            for fn in (kruskal, prim):
                samples = repeat(lambda: fn(n, edges), number=3, repeat=5)
                print(f"{fn.__name__} V={n} E={len(edges)} best_ms={min(samples)*1000/3:.3f}")


if __name__ == "__main__":
    main()
