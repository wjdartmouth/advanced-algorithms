"""Strongly connected components of a directed integer graph."""

def kosaraju(graph):
    """Return SCCs as lists; component and vertex order are unspecified."""
    reverse = {v: [] for v in graph}
    for v, neighbors in graph.items():
        for w in neighbors:
            reverse.setdefault(w, []).append(v)
    seen, order = set(), []
    for root in reverse:
        if root in seen:
            continue
        seen.add(root)
        stack = [(root, iter(graph.get(root, ())))]
        while stack:
            v, edges = stack[-1]
            w = next(edges, None)
            if w is None:
                order.append(v)
                stack.pop()
            elif w not in seen:
                seen.add(w)
                stack.append((w, iter(graph.get(w, ()))))
    seen.clear()
    components = []
    for root in reversed(order):
        if root in seen:
            continue
        seen.add(root)
        stack, component = [root], []
        while stack:
            v = stack.pop()
            component.append(v)
            for w in reverse[v]:
                if w not in seen:
                    seen.add(w)
                    stack.append(w)
        components.append(component)
    return components
