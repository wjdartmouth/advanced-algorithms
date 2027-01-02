package mst

import (
 "fmt"
 "testing"
)

func benchmarkMSTGraph(n int, dense bool) []Edge {
 edges := make([]Edge, 0)
 for u:=0;u<n;u++ {
  for v:=u+1;v<n && (dense || v<u+5);v++ {
   edges=append(edges,Edge{u,v,int64((u*17+v*13)%97-48)})
  }
 }
 return edges
}

func benchmarkMSTWeight(edges []Edge) int64 {
 var total int64
 for _,e:=range edges {total+=e.Weight}
 return total
}

func BenchmarkMatchedMST(b *testing.B) {
 for _,n:=range []int{64,128,256} {
  for _,dense:=range []bool{false,true} {
   edges:=benchmarkMSTGraph(n,dense)
   a,errA:=Kruskal(n,edges)
   p,errP:=Prim(n,edges)
   if errA!=nil || errP!=nil || len(a)!=n-1 || len(p)!=n-1 || benchmarkMSTWeight(a)!=benchmarkMSTWeight(p) {b.Fatal("forest mismatch")}
   if err:=ValidateForest(n,edges,a);err!=nil {b.Fatalf("Kruskal: %v",err)}
   if err:=ValidateForest(n,edges,p);err!=nil {b.Fatalf("Prim: %v",err)}
   for _,c:=range []struct{name string; run func(int,[]Edge)([]Edge,error)}{{"Kruskal",Kruskal},{"Prim",Prim}} {
    b.Run(fmt.Sprintf("%s/V=%d/E=%d",c.name,n,len(edges)),func(b *testing.B){
     b.ReportAllocs()
     for i:=0;i<b.N;i++ {if _,err:=c.run(n,edges);err!=nil {b.Fatal(err)}}
    })
   }
  }
 }
}
