"""Dijkstra for directed graphs with nonnegative integer edge weights."""
import heapq

def dijkstra(graph, start):
    if any(w < 0 for edges in graph.values() for _, w in edges):
        raise ValueError("negative edge weight")
    dist = {start: 0}
    queue = [(0, start)]
    while queue:
        d, v = heapq.heappop(queue)
        if d != dist[v]:
            continue
        for u, w in graph.get(v, ()):
            candidate = d + w
            if u not in dist or candidate < dist[u]:
                dist[u] = candidate
                heapq.heappush(queue, (candidate, u))
    return dist
