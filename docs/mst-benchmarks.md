# Matched minimum spanning forest benchmarks

Run from repository root:

```sh
PYTHONPATH=python python python/benchmarks/mst.py
(cd go && go test ./mst -run '^$' -bench '^BenchmarkMatchedMST$' -benchmem -count=3)
```

Both suites generate identical undirected connected graphs at 64, 128 and 256 vertices. Sparse graphs connect each vertex to up to four subsequent vertices; dense graphs include every unordered pair. Weight is (17u + 13v) mod 97 minus 48. Generation and correctness prechecks are outside timed loops. Prechecks compare edge count and total weight; independent structural correctness is covered separately by existing oracle tests.

Python reports best milliseconds per call across five batches of three calls; Go reports ns/op and allocation statistics. These are not identical statistical estimators. Record machine, OS, language versions and commit before comparing results. No measured performance claims are made here.
