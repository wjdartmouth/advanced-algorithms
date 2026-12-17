"""Bellman–Ford single-source shortest paths."""
def bellman_ford(graph, start):
    vertices = {start, *graph}
    edges = [(v, u, w) for v, adj in graph.items() for u, w in adj]
    vertices.update(u for _, u, _ in edges)
    dist = {start: 0}
    for _ in range(len(vertices) - 1):
        changed = False
        for v, u, w in edges:
            if v in dist and (u not in dist or dist[v] + w < dist[u]):
                dist[u] = dist[v] + w
                changed = True
        if not changed:
            return dist
    for v, u, w in edges:
        if v in dist and (u not in dist or dist[v] + w < dist[u]):
            raise ValueError("reachable negative cycle")
    return dist
