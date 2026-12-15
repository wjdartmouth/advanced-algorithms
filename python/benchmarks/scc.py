"""Run from root: PYTHONPATH=python python python/benchmarks/scc.py."""
from timeit import repeat
from algorithms.scc import kosaraju, tarjan

if __name__ == "__main__":
    graph = {v: [(v + 1) % 300] for v in range(300)}
    for algorithm in (kosaraju, tarjan):
        print(algorithm.__name__, min(repeat(lambda: algorithm(graph), number=100, repeat=5)) / 100, "seconds/run")
