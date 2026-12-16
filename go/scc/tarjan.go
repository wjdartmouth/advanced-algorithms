package scc

// Tarjan returns the SCC partition using recursive DFS.
func Tarjan(graph map[int][]int) [][]int {
 index, low := map[int]int{}, map[int]int{}
 active := map[int]bool{}
 stack := []int{}
 result := [][]int{}
 var visit func(int)
 visit = func(v int) {
  index[v] = len(index)
  low[v] = index[v]
  stack = append(stack,v)
  active[v] = true
  for _,w := range graph[v] {
   if _,ok := index[w]; !ok {
    visit(w)
    if low[w]<low[v] { low[v]=low[w] }
   } else if active[w] && index[w]<low[v] { low[v]=index[w] }
  }
  if low[v]==index[v] {
   part:=[]int{}
   for {
    w:=stack[len(stack)-1]
    stack=stack[:len(stack)-1]
    delete(active,w)
    part=append(part,w)
    if w==v { break }
   }
   result=append(result,part)
  }
 }
 for v:=range graph {
  if _,ok:=index[v]; !ok { visit(v) }
 }
 return result
}
