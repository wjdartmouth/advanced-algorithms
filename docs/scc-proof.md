# Strongly connected components — Kosaraju

The graph contains every key and every edge endpoint. Isolated vertices, self-loops and repeated edges are supported. Output is a partition; ordering is unspecified.

Contract: two vertices belong to the same component exactly when each is reachable from the other.

Proof: Contract each SCC into a vertex. The resulting graph is acyclic. For an edge from component C to distinct component D, the maximum first-pass DFS finishing time of C exceeds that of D: if C is discovered first it can reach D before finishing; if D is discovered first it cannot reach C and finishes before C is discovered. Thus the highest remaining finishing time belongs to a source of the remaining condensation graph. In the transpose that source has no outgoing edge to any remaining distinct component. DFS from its highest-finishing vertex therefore visits exactly its SCC, ignoring previously assigned vertices. Induction over the remaining components proves the partition.

Both passes use explicit stacks, avoiding recursion limits. Time O(V+E), auxiliary space O(V+E) including the transpose. The Go benchmark uses a directed cycle of 1000 vertices; no timing results are claimed.

Next: Tarjan's algorithm and randomized mutual-reachability oracle tests.
