"""Minimum spanning forest for vertices 0..n-1; undirected integer edges."""
def kruskal(n, edges):
    if n < 0:
        raise ValueError("negative vertex count")
    edges = list(edges)
    if any(not (0 <= u < n and 0 <= v < n) for u, v, w in edges):
        raise ValueError("invalid endpoint")
    parent = list(range(n))
    size = [1] * n

    def find(x):
        while parent[x] != x:
            parent[x] = parent[parent[x]]
            x = parent[x]
        return x

    forest = []
    for u, v, w in sorted(edges, key=lambda e: (e[2], e[0], e[1])):
        a, b = find(u), find(v)
        if a == b:
            continue
        if size[a] < size[b]:
            a, b = b, a
        parent[b] = a
        size[a] += size[b]
        forest.append((u, v, w))
    return forest
