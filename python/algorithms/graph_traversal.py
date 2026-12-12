"""Directed adjacency lists; absent vertices have no outgoing edges."""
from collections import deque


def bfs(graph: dict[int, list[int]], start: int) -> list[int]:
    """Visit reachable vertices in breadth-first order."""
    seen = {start}
    queue = deque([start])
    order = []
    while queue:
        vertex = queue.popleft()
        order.append(vertex)
        for neighbor in graph.get(vertex, []):
            if neighbor not in seen:
                seen.add(neighbor)
                queue.append(neighbor)
    return order


def dfs(graph: dict[int, list[int]], start: int) -> list[int]:
    """Iterative depth-first preorder, respecting adjacency order."""
    seen = set()
    stack = [start]
    order = []
    while stack:
        vertex = stack.pop()
        if vertex in seen:
            continue
        seen.add(vertex)
        order.append(vertex)
        stack.extend(reversed(graph.get(vertex, [])))
    return order
