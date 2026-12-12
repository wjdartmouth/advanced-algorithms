# Graph traversal

Directed adjacency lists preserve neighbor order. A missing key denotes a vertex with no outgoing edges. Both traversals include the start even if absent from the map, visit only reachable vertices, and do not mutate input.

BFS marks a vertex when enqueued, so each reachable vertex is queued once. FIFO processing ensures vertices are visited in nondecreasing distance from the start: all vertices at distance d are processed before newly discovered vertices at distance d+1. Every reachable vertex is eventually discovered by induction on a shortest path.

DFS marks on pop and pushes neighbors in reverse order. The top of the stack is therefore the first pending neighbor in adjacency order, reproducing recursive preorder while skipping previously visited vertices. Each reachable vertex is visited once, and its outgoing edges are scheduled once. Induction on paths establishes reachability completeness.

Both run in O(V+E) time over the reachable subgraph. BFS uses O(V) auxiliary space; this simple iterative DFS can use O(V+E) space because duplicate pending entries are possible. Cycles, duplicate edges, missing keys and disconnected vertices are covered by shared fixtures.
