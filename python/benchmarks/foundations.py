"""Deterministic microbenchmark for the five divide-and-conquer algorithms.

Run from repository root:
    PYTHONPATH=python python python/benchmarks/foundations.py

Numbers are illustrative and depend on hardware and Python version.
"""
import random
import time
from algorithms.binary_search import binary_search
from algorithms.merge_sort import merge_sort
from algorithms.quick_sort import quick_sort
from algorithms.inversion_count import count_inversions
from algorithms.karatsuba import karatsuba


def measure(label, fn, iterations=10):
    started = time.perf_counter()
    for _ in range(iterations):
        fn()
    print(f"{label:24} {(time.perf_counter()-started)/iterations*1000:10.3f} ms")


def main():
    rng = random.Random(170)
    values = [rng.randrange(100_000) for _ in range(2_000)]
    ordered = sorted(values)
    measure("binary search", lambda: binary_search(ordered, 50_000), 1000)
    measure("merge sort", lambda: merge_sort(values))
    measure("quicksort", lambda: quick_sort(values))
    measure("inversion count", lambda: count_inversions(values))
    x, y = 10**120 + 123456789, 10**119 + 987654321
    measure("karatsuba", lambda: karatsuba(x, y))


if __name__ == "__main__":
    main()
