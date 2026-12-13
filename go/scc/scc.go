// Package scc implements strongly connected components.
package scc

// Kosaraju returns the SCC partition, in unspecified order.
func Kosaraju(graph map[int][]int) [][]int {
 reverse := make(map[int][]int)
 for v, edges := range graph {
  if _, ok := reverse[v]; !ok { reverse[v] = nil }
  for _, w := range edges { reverse[w] = append(reverse[w], v) }
 }
 seen := make(map[int]bool)
 order := []int{}
 type frame struct { v, next int }
 for root := range reverse {
  if seen[root] { continue }
  seen[root] = true
  stack := []frame{{v:root}}
  for len(stack)>0 {
   f := &stack[len(stack)-1]
   edges := graph[f.v]
   if f.next == len(edges) {
    order = append(order,f.v)
    stack = stack[:len(stack)-1]
    continue
   }
   w := edges[f.next]
   f.next++
   if !seen[w] { seen[w]=true; stack=append(stack,frame{v:w}) }
  }
 }
 seen = make(map[int]bool)
 result := [][]int{}
 for i:=len(order)-1;i>=0;i-- {
  root:=order[i]
  if seen[root] { continue }
  seen[root]=true
  stack, component := []int{root}, []int{}
  for len(stack)>0 {
   v:=stack[len(stack)-1]
   stack=stack[:len(stack)-1]
   component=append(component,v)
   for _,w:=range reverse[v] {
    if !seen[w] { seen[w]=true; stack=append(stack,w) }
   }
  }
  result=append(result,component)
 }
 return result
}
