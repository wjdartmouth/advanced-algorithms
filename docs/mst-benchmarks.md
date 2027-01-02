# Matched minimum spanning forest benchmarks

Run from repository root:

```sh
PYTHONPATH=python python python/benchmarks/mst.py
(cd go && go test ./mst -run '^$' -bench '^BenchmarkMatchedMST$' -benchmem -count=3)
```

Both suites generate identical undirected connected graphs at 64, 128 and 256 vertices. Sparse graphs connect each vertex to up to four subsequent vertices; dense graphs include every unordered pair. Weight is (17u + 13v) mod 97 minus 48. Generation and correctness prechecks are outside timed loops. Prechecks verify edge count, total weight agreement and [independent forest structure](mst-validation.md). The structural checks are outside the timed loops; exhaustive small-graph oracle tests independently verify minimum weight.

Python reports best milliseconds per call across five batches of three calls; Go reports ns/op and allocation statistics. These are not identical statistical estimators. Record machine, OS, language versions and commit before comparing results. The following is an observed baseline, not a universal performance guarantee.


## Sprint 11C.1 measured baseline (2027-01-02)

Source: [successful CI run 53276809035](https://github.com/wjdartmouth/advanced-algorithms/actions/runs/53276809035)
at commit `1cf1f458181b75e12d03134fcb754fcf824d6768`
([benchmark-report artifact](https://github.com/wjdartmouth/advanced-algorithms/actions/runs/53276809035/artifacts/18457885097)).
Runner: Linux amd64, AMD EPYC 9V74, Python 3.11.18, Go 1.21.13;
Go benchmark suffix -4. Python columns are best ms/call as emitted by the
script; Go columns are the median ns/op of three repetitions.

| Vertices | Edges | Python Kruskal ms | Python Prim ms | Go Kruskal ns/op | Go Prim ns/op |
|---:|---:|---:|---:|---:|---:|
| 64 | 246 | 0.095 | 0.099 | 19,599 | 36,681 |
| 64 | 2,016 | 0.814 | 1.040 | 201,219 | 452,585 |
| 128 | 502 | 0.195 | 0.237 | 43,150 | 80,482 |
| 128 | 8,128 | 3.729 | 5.166 | 1,247,058 | 2,192,924 |
| 256 | 1,014 | 0.413 | 0.525 | 95,375 | 182,181 |
| 256 | 32,640 | 16.412 | 27.255 | 5,859,999 | 12,189,060 |

Kruskal was faster on all six graph workloads in this run. At 256 vertices
and 32,640 edges, Go Kruskal recorded 802,890 median B/op and 15 allocs/op;
lazy Prim recorded 11,228,030 median B/op and 67,620 allocs/op. The results
are consistent with the extra adjacency and heap work of this Prim
implementation; they do not establish general superiority over other Prim
variants. The single runner, synthetic graphs, and unequal timing estimators
do not support general cross-language speedup claims. Sprint 11C.2 adds stronger
prechecks without changing the timed algorithms or treating this earlier
baseline as a measurement of the new commit.
