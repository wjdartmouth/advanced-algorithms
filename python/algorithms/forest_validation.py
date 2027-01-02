"""Independent structural validation of undirected spanning forests."""
from collections import Counter


def validate_forest(n, edges, forest):
    """Raise ValueError unless forest spans each input component without cycles.

    Edges are (u, v, weight) integer triples; orientation is immaterial, but
    each selected edge must consume an input occurrence of the same weight.
    Isolated vertices and input self-loops are allowed. This checks structure,
    not minimum weight. Neither input iterable is modified.
    """
    if n < 0:
        raise ValueError("negative vertex count")

    def canonical(edge):
        u, v, w = edge
        if not (0 <= u < n and 0 <= v < n):
            raise ValueError("invalid endpoint")
        return (min(u, v), max(u, v), w)

    def labels(es):
        adj = [[] for _ in range(n)]
        for u, v, _ in es:
            adj[u].append(v)
            adj[v].append(u)
        component = [-1] * n
        count = 0
        for root in range(n):
            if component[root] != -1:
                continue
            count += 1
            component[root] = root
            stack = [root]
            while stack:
                u = stack.pop()
                for v in adj[u]:
                    if component[v] == -1:
                        component[v] = root
                        stack.append(v)
        return component, count

    available = Counter(canonical(e) for e in edges)
    selected = []
    for edge in forest:
        e = canonical(edge)
        if available[e] == 0:
            raise ValueError("forest edge missing from input or overused")
        available[e] -= 1
        if e[0] == e[1]:
            raise ValueError("forest contains self-loop")
        selected.append(e)

    # Distinct input edges suffice for computing the input partition.
    target, components = labels(available)
    actual, _ = labels(selected)
    if actual != target:
        raise ValueError("forest does not span input components")
    # With equal component partitions, exactly n-c edges is equivalent to
    # acyclicity, including cycles formed by parallel edges.
    if len(selected) != n - components:
        raise ValueError("forest contains a cycle")
