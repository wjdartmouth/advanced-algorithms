// Package graphtraversal implements deterministic directed graph traversal.
package graphtraversal

// BFS returns reachable vertices in breadth-first order.
func BFS(graph map[int][]int, start int) []int {
 seen := map[int]bool{start:true}
 queue := []int{start}
 order := []int{}
 for head:=0; head<len(queue); head++ {
  v:=queue[head]
  order=append(order,v)
  for _,w:=range graph[v] {
   if !seen[w] { seen[w]=true; queue=append(queue,w) }
  }
 }
 return order
}

// DFS returns iterative depth-first preorder in adjacency order.
func DFS(graph map[int][]int,start int) []int {
 seen:=map[int]bool{}
 stack:=[]int{start}
 order:=[]int{}
 for len(stack)>0 {
  v:=stack[len(stack)-1]
  stack=stack[:len(stack)-1]
  if seen[v] { continue }
  seen[v]=true
  order=append(order,v)
  neighbors:=graph[v]
  for i:=len(neighbors)-1;i>=0;i-- { stack=append(stack,neighbors[i]) }
 }
 return order
}
