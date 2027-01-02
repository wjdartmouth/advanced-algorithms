# Independent spanning-forest validation

`algorithms.forest_validation.validate_forest(n, edges, forest)` (Python) raises
`ValueError` for invalid structure and returns normally otherwise.
`mst.ValidateForest(n, edges, forest)` (Go) returns an error or nil.
Both accept undirected integer-weight edges over vertices 0 through n-1. They
do not mutate either input and do not invoke Prim, Kruskal, or union-find.

The validator:

1. Checks vertex count and endpoints. Canonicalizes each edge by sorting its two
   endpoints, retaining its weight; a multiset tracks available occurrences.
2. Consumes one occurrence for every selected edge, rejecting foreign edges,
   wrong weights, excess copies and selected self-loops.
3. Labels input and output components with iterative DFS, starting at the
   smallest unvisited vertex. The label arrays must match, including isolates.
4. Requires exactly n-c selected edges, where c is the input component count.

**Why this works:** A connected undirected multigraph on k vertices requires
at least k-1 edges. With identical component partitions, summing this lower
bound over components gives n-c. Equality forces each component to have exactly
k-1 edges and hence be a tree. Extra parallel edges would form a cycle and
violate equality. The multiset check establishes that every selected edge
belongs to the original graph. Conversely, every spanning forest of the input
satisfies these conditions. Under normal hash-table performance, validation
takes O(n+m+f) time and space for m input and f selected edges. No recursion
or integer weight summation is needed.

**Scope:** This verifies spanning-forest structure, not minimum weight. In
particular, a structurally valid but heavier tree is accepted intentionally.
For minimality, both algorithms are tested against the
[exhaustive subset oracle](mst-oracle.md) on all 64 four-vertex graphs and against
expected weights in shared fixtures. The benchmark prechecks additionally
validate structure and compare weights outside timed loops.

The shared `fixtures/forest_validation.json` covers 15 cases, including
a cycle with the correct total weight and edge count that isolates a vertex,
reversed orientations, parallel edges, self-loops, foreign and overused edges,
isolates, malformed endpoints and a nonminimum but valid forest.
Both languages also test a 5,000-vertex chain.

Run the Python unit suite and Go unit suite as described in
[verification](verification.md).
