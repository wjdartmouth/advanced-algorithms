"""Lazy heap Prim minimum spanning forest; preserves original edge orientation."""
import heapq


def prim(n, edges):
    if n < 0:
        raise ValueError("negative vertex count")
    adj = [[] for _ in range(n)]
    for i, (u, v, w) in enumerate(edges):
        if not (0 <= u < n and 0 <= v < n):
            raise ValueError("invalid endpoint")
        item = (w, i, u, v)
        adj[u].append(item)
        adj[v].append(item)
    seen = [False] * n
    forest = []
    heap = []

    def visit(v):
        seen[v] = True
        for item in adj[v]:
            if not (seen[item[2]] and seen[item[3]]):
                heapq.heappush(heap, item)

    for root in range(n):
        if seen[root]:
            continue
        visit(root)
        while heap:
            w, _, u, v = heapq.heappop(heap)
            if seen[u] and seen[v]:
                continue
            forest.append((u, v, w))
            visit(v if seen[u] else u)
    return forest
