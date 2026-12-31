package mst

import (
 "container/heap"
 "fmt"
)

type primItem struct { edge Edge; index int }
type primHeap []primItem
func (h primHeap) Len() int { return len(h) }
func (h primHeap) Less(i,j int) bool {
 if h[i].edge.Weight != h[j].edge.Weight { return h[i].edge.Weight < h[j].edge.Weight }
 return h[i].index < h[j].index
}
func (h primHeap) Swap(i,j int) { h[i],h[j]=h[j],h[i] }
func (h *primHeap) Push(x any) { *h=append(*h,x.(primItem)) }
func (h *primHeap) Pop() any {
 old:=*h
 x:=old[len(old)-1]
 *h=old[:len(old)-1]
 return x
}

// Prim returns a minimum spanning forest without modifying the input.
func Prim(n int, edges []Edge) ([]Edge,error) {
 if n<0 {return nil,fmt.Errorf("negative vertex count")}
 adj:=make([][]primItem,n)
 for i,e:=range edges {
  if e.U<0 || e.U>=n || e.V<0 || e.V>=n {return nil,fmt.Errorf("invalid endpoint")}
  item:=primItem{e,i}
  adj[e.U]=append(adj[e.U],item)
  adj[e.V]=append(adj[e.V],item)
 }
 seen:=make([]bool,n)
 forest:=make([]Edge,0)
 h:=&primHeap{}
 visit:=func(v int){
  seen[v]=true
  for _,item:=range adj[v] {
   e:=item.edge
   if !(seen[e.U] && seen[e.V]) {heap.Push(h,item)}
  }
 }
 for root:=0;root<n;root++ {
  if seen[root] {continue}
  visit(root)
  for h.Len()>0 {
   e:=heap.Pop(h).(primItem).edge
   if seen[e.U] && seen[e.V] {continue}
   forest=append(forest,e)
   if seen[e.U] {visit(e.V)} else {visit(e.U)}
  }
 }
 return forest,nil
}
