package mst

import "fmt"

// ValidateForest checks that forest spans exactly the input components and is
// acyclic. Edge orientation is immaterial; each selected edge must consume
// an input occurrence with the same weight. This does not check minimum weight.
// Neither slice is modified.
func ValidateForest(n int, edges, forest []Edge) error {
	if n < 0 {
		return fmt.Errorf("negative vertex count")
	}
	canonical := func(e Edge) (Edge, error) {
		if e.U < 0 || e.U >= n || e.V < 0 || e.V >= n {
			return Edge{}, fmt.Errorf("invalid endpoint")
		}
		if e.U > e.V {
			e.U, e.V = e.V, e.U
		}
		return e, nil
	}
	available := make(map[Edge]int)
	for _, edge := range edges {
		e, err := canonical(edge)
		if err != nil {
			return err
		}
		available[e]++
	}
	selected := make([]Edge, 0, len(forest))
	for _, edge := range forest {
		e, err := canonical(edge)
		if err != nil {
			return err
		}
		if available[e] == 0 {
			return fmt.Errorf("forest edge missing from input or overused")
		}
		available[e]--
		if e.U == e.V {
			return fmt.Errorf("forest contains self-loop")
		}
		selected = append(selected, e)
	}

	// Distinct input edges suffice for computing the input partition.
	original := make([]Edge, 0, len(available))
	for e := range available {
		original = append(original, e)
	}
	target, components := forestComponentLabels(n, original)
	actual, _ := forestComponentLabels(n, selected)
	for v := range target {
		if actual[v] != target[v] {
			return fmt.Errorf("forest does not span input components")
		}
	}
	// With equal component partitions, exactly n-c edges is equivalent to
	// acyclicity, including cycles formed by parallel edges.
	if len(selected) != n-components {
		return fmt.Errorf("forest contains a cycle")
	}
	return nil
}

// Label each component by its smallest vertex via iterative DFS, without
// using the union-find or heap implementation under test.
func forestComponentLabels(n int, edges []Edge) ([]int, int) {
	adj := make([][]int, n)
	for _, e := range edges {
		adj[e.U] = append(adj[e.U], e.V)
		adj[e.V] = append(adj[e.V], e.U)
	}
	labels := make([]int, n)
	for v := range labels {
		labels[v] = -1
	}
	components := 0
	stack := make([]int, 0)
	for root := 0; root < n; root++ {
		if labels[root] != -1 {
			continue
		}
		components++
		labels[root] = root
		stack = append(stack, root)
		for len(stack) > 0 {
			u := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			for _, v := range adj[u] {
				if labels[v] == -1 {
					labels[v] = root
					stack = append(stack, v)
				}
			}
		}
	}
	return labels, components
}
