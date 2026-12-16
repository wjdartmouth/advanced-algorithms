# Dijkstra correctness

The input is a directed integer-vertex graph with nonnegative integer weights. Missing adjacency entries are empty; unreachable vertices are omitted. Python uses arbitrary precision; Go rejects overflow in any reachable relaxation, even if an alternative shorter path exists.

Invariant: each tentative distance is the length of a discovered path, hence an upper bound on the shortest distance. When a current minimum entry is popped, suppose a shorter path exists. The first not-yet-settled vertex on that path has a settled predecessor whose relaxation gave it a tentative distance no larger than the shorter path length (nonnegative weights). This contradicts the minimum entry. Induction establishes final distances; stale entries are ignored. Every reachable vertex is eventually discovered by relaxation along a shortest path.

With lazy heap insertion there are at most E successful relaxations, so time is O(V+E+E log(E+1)) and auxiliary space O(V+E). This includes validation of disconnected edges. Parallel edges and zero-weight cycles are supported.

The tests compare against repeated edge relaxation on seeded random graphs. No benchmark measurements are claimed.
