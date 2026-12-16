// Package shortestpath implements Dijkstra's algorithm.
package shortestpath

import (
 "container/heap"
 "fmt"
 "math"
)

type Edge struct { To int; Weight int64 }
type entry struct { vertex int; distance int64 }
type queue []entry
func(q queue) Len()int{return len(q)}
func(q queue) Less(i,j int)bool{return q[i].distance<q[j].distance}
func(q queue) Swap(i,j int){q[i],q[j]=q[j],q[i]}
func(q *queue) Push(x any){*q=append(*q,x.(entry))}
func(q *queue) Pop()any{a:=*q;x:=a[len(a)-1];*q=a[:len(a)-1];return x}

// Dijkstra returns distances to reachable vertices; negative weights and
// overflow in a reachable relaxation are rejected.
func Dijkstra(graph map[int][]Edge,start int)(map[int]int64,error){
 for _,edges:=range graph{for _,e:=range edges{if e.Weight<0{return nil,fmt.Errorf("negative edge weight")}}}
 dist:=map[int]int64{start:0}
 q:=&queue{{start,0}}
 heap.Init(q)
 for q.Len()>0{
  x:=heap.Pop(q).(entry)
  if dist[x.vertex]!=x.distance{continue}
  for _,e:=range graph[x.vertex]{
   if x.distance>math.MaxInt64-e.Weight{return nil,fmt.Errorf("distance overflow")}
   d:=x.distance+e.Weight
   old,ok:=dist[e.To]
   if !ok||d<old{dist[e.To]=d;heap.Push(q,entry{e.To,d})}
  }
 }
 return dist,nil
}
