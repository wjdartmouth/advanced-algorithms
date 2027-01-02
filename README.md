# Advanced Algorithms — CS 170 study portfolio

Original Python and Go implementations of algorithms from the themes of [UC Berkeley CS 170](https://cs170.org/). This repository is an independent study project, not an official course repository.

## Sprint 1: divide-and-conquer foundations

- [x] Binary search (Python + Go)
- [x] Merge sort (Python + Go)
- [x] Quicksort (Python + Go)
- [x] Inversion counting (Python + Go)
- [x] Karatsuba multiplication (Python + Go)
- [ ] Shared test fixtures, correctness proofs and benchmarks

## Roadmap

1. Divide and conquer: search, sorting, inversion counting, fast multiplication, recurrence analysis
2. Graphs: traversal, strongly connected components, shortest paths, minimum spanning trees
3. Greedy algorithms: exchange arguments and scheduling
4. Dynamic programming: sequence, path, and knapsack problems
5. Optimization and network flows
6. Complexity, reductions, approximation and randomized algorithms
7. Visualizations and applied capstones
8. March 2027: tested bilingual portfolio showcase

Each algorithm should include a clear contract, complexity analysis, original implementation in both languages, deterministic tests, and proof sketch. Run tests locally and via CI once configured.

## Current status

All five foundational algorithms have Python and Go implementations and associated tests. Test execution and CI verification must be checked separately; checklist completion indicates implementation, not a verified test run.

## Graphs — Sprint 8

BFS and iterative DFS are implemented in Python and Go with shared fixtures and [correctness and complexity notes](docs/graph-traversal-proof.md). Next: strongly connected components. CI status must be verified on the corresponding PR.

## Graphs — Sprint 9A

Iterative Kosaraju SCC in Python and Go, shared fixtures, deep-chain tests, Go benchmark and [proof](docs/scc-proof.md). Next: Tarjan and randomized oracle tests. Execution status is tracked separately.

## Graphs — Sprint 9B

Recursive Tarjan SCC, independent seeded transitive-closure oracle tests in both languages, and Python SCC benchmark. Use iterative Kosaraju for deep graphs. Next: shortest paths. Foundational benchmark coverage remains open.

## Graphs — Sprint 10A

Dijkstra shortest paths in Python and Go with shared fixtures, seeded relaxation-oracle tests and [correctness proof](docs/dijkstra-proof.md). Next: Bellman–Ford and shortest-path benchmarks. Foundational benchmark coverage remains open.

## Graphs — Sprint 10B

Bellman–Ford in Python and Go with reachable negative-cycle detection, shared fixtures, Dijkstra cross-checks and [proof](docs/bellman-ford-proof.md). Next: shortest-path and foundational benchmarks.

## Graphs — Sprint 10C.1

Added matched sparse/dense shortest-path benchmarks in Python and Go. See [reproduction instructions](docs/shortest-path-benchmarks.md). Measurements and foundational Go benchmark audit remain pending.

## Sprint 10C.2 — matched foundational benchmarks

All five foundational Go packages already contain individual benchmarks. Added a matched Python/Go workload suite without removing existing benchmarks. See [reproduction instructions](docs/foundational-benchmarks.md). Execution and measured results remain pending.

## Sprint 11A — minimum spanning forests

Original Python and Go Kruskal implementations with union by size and path compression, deterministic regression tests and [proof](docs/kruskal-proof.md). Next: shared fixtures, independent oracle and Prim. Sprint 10C.3 benchmark collection is merged; measured report availability is tracked separately.

## Sprint 11B — Prim minimum spanning forest

Added lazy heap Prim in Python and Go, shared fixture tests, four-vertex cross-checks against Kruskal and [proof and complexity](docs/prim-proof.md). Next: comparative benchmarks and stronger independent forest validation. CI evidence is tracked separately.

## Sprint 11C — matched MST benchmarks

Added deterministic sparse and dense Prim/Kruskal workloads in both languages. See [benchmark instructions](docs/mst-benchmarks.md). CI benchmark evidence was collected in Sprint 11C.1 and reviewed in Sprint 11C.2.


## Sprint 11C.2 — independent structural validation

Added linear-time (expected) [spanning-forest validators](docs/mst-validation.md)
in Python and Go, shared adversarial fixtures, iterative deep-chain tests,
and independent exhaustive minimum-weight oracle checks for both Prim and
Kruskal. Matched benchmark prechecks now reject malformed forests outside
timed loops. See [measured CI benchmark results](docs/mst-benchmarks.md).
Next: Sprint 12A — interval scheduling and greedy exchange arguments.
