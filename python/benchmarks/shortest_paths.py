"""Run with PYTHONPATH=python python python/benchmarks/shortest_paths.py."""
from timeit import repeat
from algorithms.dijkstra import dijkstra
from algorithms.bellman_ford import bellman_ford

def graph(n, degree):
    return {v: [((v + k) % n, 1 + (v * 17 + k * 13) % 97)
                for k in range(1, degree + 1)] for v in range(n)}

def main():
    for n in (64, 128, 256):
        for degree in (4, n - 1):
            g = graph(n, degree)
            assert dijkstra(g, 0) == bellman_ford(g, 0)
            for fn in (dijkstra, bellman_ford):
                samples = repeat(lambda: fn(g, 0), number=3, repeat=5)
                print(f"{fn.__name__} V={n} E={n*degree} best_ms={min(samples)*1000/3:.3f}")

if __name__ == "__main__":
    main()
