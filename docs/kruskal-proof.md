# Kruskal minimum spanning forest

Vertices are numbered 0 through n-1. Edges are undirected; negative weights, parallel edges, isolated vertices and self-loops are allowed. Invalid endpoints are rejected. The result is a forest, not a total weight, avoiding overflow when summing Go int64 weights.

The disjoint-set partition equals the connected components of the selected edges: initially all vertices are isolated, and each accepted edge joins distinct components. Thus no accepted edge creates a cycle. For an accepted edge crossing a current component cut, no lighter crossing edge can remain unprocessed: any earlier crossing edge would have joined the components. By the cut/exchange property, a minimum spanning forest containing the selected edges can be modified to contain this edge without increasing weight. Induction proves optimality. At termination every original edge has endpoints in the same selected component, so the forest spans every connected component.

Sorting costs O(E log E); union by size and path compression give amortized O(E alpha(V)) disjoint-set work. Initialization costs O(V); auxiliary space is O(V+E), including the copied edge list.

Next: shared fixtures, exhaustive small-graph oracle and Prim cross-check.
