# Prim minimum spanning forest

Vertices are numbered 0 through n-1. Undirected edges may have negative weights, parallel edges and self-loops. Invalid endpoints and negative vertex counts are rejected. The input is not mutated. Ties use input order.

At each step the heap contains every edge crossing from visited to unvisited vertices in the current component. Stale edges with two visited endpoints are discarded. The cheapest remaining crossing edge is safe by the cut exchange argument: in an optimal tree containing the previously chosen edges, adding this edge creates a cycle containing another crossing edge of no smaller weight. Replacing that edge preserves optimality and the chosen prefix. Each accepted edge adds exactly one new vertex, so no cycle is introduced. When the heap empties, the component is exhausted; restarting at the next unvisited vertex yields a minimum spanning forest.

Adjacency construction costs O(V+E); each edge enters the heap at most once, giving O(V+E log(E+1)) time and O(V+E) space, including disconnected multigraphs.
