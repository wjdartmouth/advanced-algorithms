# Cross-language verification

The `Verify Python and Go algorithms` workflow runs on pull requests and pushes to `main`. It does not run benchmarks automatically, avoiding noisy timing results and unnecessary CI cost.

Run locally from the repository root:

```sh
PYTHONPATH=python python -m unittest discover -s python/tests -p 'test_*.py' -v
PYTHONPATH=python python python/benchmarks/foundations.py
(cd go && go test ./... && go vet ./...)
(cd go && go test ./... -run '^$' -bench . -benchmem)
```

Python and Go implementations use shared JSON fixtures where provided. Successful independent tests do not establish formal equivalence for every input; differential and property-based tests are a later milestone.

**CI status:** This file defines checks but does not claim they have passed. Inspect the actual pull-request checks before merging.
