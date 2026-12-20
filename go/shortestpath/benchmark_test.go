package shortestpath

import (
 "fmt"
 "reflect"
 "testing"
)

func benchmarkGraph(n, degree int) map[int][]Edge {
 g := make(map[int][]Edge,n)
 for v:=0;v<n;v++ {
  for k:=1;k<=degree;k++ {
   g[v]=append(g[v],Edge{To:(v+k)%n,Weight:int64(1+(v*17+k*13)%97)})
  }
 }
 return g
}

func BenchmarkShortestPaths(b *testing.B) {
 for _,n:=range []int{64,128,256} {
  for _,degree:=range []int{4,n-1} {
   g:=benchmarkGraph(n,degree)
   d,e:=Dijkstra(g,0)
   f,e2:=BellmanFord(g,0)
   if e!=nil||e2!=nil||!reflect.DeepEqual(d,f){b.Fatal("distance mismatch",e,e2)}
   for _,algo:=range []struct{name string; run func(map[int][]Edge,int)(map[int]int64,error)}{{"Dijkstra",Dijkstra},{"BellmanFord",BellmanFord}} {
    b.Run(fmt.Sprintf("%s/V%d/E%d",algo.name,n,n*degree),func(b *testing.B){
     b.ReportAllocs()
     b.ResetTimer()
     for i:=0;i<b.N;i++ {if _,err:=algo.run(g,0);err!=nil{b.Fatal(err)}}
    })
   }
  }
 }
}
