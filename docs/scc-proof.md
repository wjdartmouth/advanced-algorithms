# Strongly connected components — Kosaraju

The graph contains every key and every edge endpoint. Isolated vertices, self-loops and repeated edges are supported. Output is a partition; ordering is unspecified.

Contract: two vertices belong to the same component exactly when each is reachable from the other.

Proof: Contract each SCC into a vertex. The resulting graph is acyclic. For an edge from component C to distinct component D, the maximum first-pass DFS finishing time of C exceeds that of D: if C is discovered first it can reach D before finishing; if D is discovered first it cannot reach C and finishes before C is discovered. Thus the highest remaining finishing time belongs to a source of the remaining condensation graph. In the transpose that source has no outgoing edge to any remaining distinct component. DFS from its highest-finishing vertex therefore visits exactly its SCC, ignoring previously assigned vertices. Induction over the remaining components proves the partition.

Both passes use explicit stacks, avoiding recursion limits. Time O(V+E), auxiliary space O(V+E) including the transpose. The Go benchmark uses a directed cycle of 1000 vertices; no timing results are claimed.

Next: Tarjan's algorithm and randomized mutual-reachability oracle tests.

## Tarjan

DFS assigns increasing discovery indices. The low-link value records the smallest index reachable by descending DFS tree edges followed by an edge to an active vertex. Completed components are excluded. When a vertex's low-link equals its index, no descendant still on the active stack can reach an earlier active vertex; the stack suffix through that vertex is exactly its SCC, since each suffix vertex can reach the root and is reachable from it. Popping that suffix preserves the invariant for remaining vertices. Each edge and vertex is processed once: O(V+E) time and O(V) auxiliary space including recursion. Python recursion depth limits this implementation; use iterative Kosaraju for deep graphs.

The seeded oracle computes transitive closure independently and checks mutual reachability. Python benchmark uses a 300-vertex cycle; no timing results claimed.
