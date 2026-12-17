# Bellman–Ford

Distances omit unreachable vertices. A reachable negative cycle rejects the entire result; disconnected negative cycles do not. Go uses exact intermediate integers and rejects final distances outside int64.

After k complete passes, every path with at most k edges has been considered or improved upon. Every finite label is the length of an actual walk. Without reachable negative cycles, a shortest simple path uses at most V−1 edges, so V−1 passes suffice. If another relaxation succeeds, the labels cannot be final; conversely a reachable negative cycle cannot satisfy all edge inequalities, since summing them would imply its negative total is nonnegative. An unchanged pass permits early termination.

Time O(V+VE) arithmetic operations and O(V+E) auxiliary space in Python (edge list); Go uses O(V) auxiliary integer objects. Exact integer arithmetic incurs additional bit costs. Shared fixtures cover negative edges, reachable and unreachable cycles, self-loops and empty graphs. Seeded nonnegative graphs are cross-checked against Dijkstra.
