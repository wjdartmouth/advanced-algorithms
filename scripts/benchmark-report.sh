#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export PYTHONPATH="$PWD/python"
echo "# Benchmark measurements"
echo
date -u
git rev-parse HEAD
uname -a
python --version
go version
if command -v lscpu >/dev/null; then lscpu; fi
echo "## Python foundations (ms/call)"
python python/benchmarks/foundations.py
echo "## Python shortest paths (best ms/call)"
python python/benchmarks/shortest_paths.py
echo "## Go foundations (ns/op, allocations)"
(cd go && go test ./foundations -run '^$' -bench '^BenchmarkMatchedFoundations$' -benchmem -count=3)
echo "## Go shortest paths (ns/op, allocations)"
(cd go && go test ./shortestpath -run '^$' -bench '^BenchmarkShortestPaths$' -benchmem -count=3)
echo "## Python MST (best ms/call)"
python python/benchmarks/mst.py
echo "## Go MST (ns/op, allocations)"
(cd go && go test ./mst -run '^$' -bench '^BenchmarkMatchedMST$' -benchmem -count=3)
