# Exhaustive small-graph oracle

Both language suites enumerate the same 64 simple undirected graphs on four labeled vertices. Edges in lexicographic endpoint order have weights -1, 0, 1, -1, 0, 1. Every candidate subset with the required forest edge count is checked for identical connectivity; the minimum weight is compared independently to both Kruskal and Prim. Both results also pass the separate [structural validator](mst-validation.md). The Python oracle uses explicit component sets; Go uses transitive closure. Existing parallel-edge and loop tests remain separate. This finite check is not a general proof.

Run Python unittest discovery and Go test ./mst from their documented roots. The existing cross-algorithm checks remain in place.
