# Matched foundational benchmarks

All five Go packages already have individual benchmarks; retain them. The matched suite uses the same deterministic 2,000 integers, search target 50,000, and 121/120-digit multiplication operands as the Python runner. Setup is outside timed loops. Python reports milliseconds per call; Go reports ns/op and allocations. Divide Go ns/op by 1,000,000 to compare milliseconds. Different runtime, warmup and sampling policies limit direct comparisons.

From repository root:

```sh
PYTHONPATH=python python python/benchmarks/foundations.py
(cd go && go test ./foundations -run '^$' -bench BenchmarkMatchedFoundations -benchmem -count=3)
```

Record OS, CPU, Go/Python versions and repetitions with results. No measured timings are claimed here.
