package mst

import "testing"

// Reachability closure is independent of Kruskal's union-find.
func oracleClosure(edges []Edge) [4][4]bool {
 var a [4][4]bool
 for i:=0;i<4;i++ {a[i][i]=true}
 for _,e:=range edges {a[e.U][e.V]=true;a[e.V][e.U]=true}
 for k:=0;k<4;k++ {for i:=0;i<4;i++ {for j:=0;j<4;j++ {a[i][j]=a[i][j]||(a[i][k]&&a[k][j])}}}
 return a
}

func TestAllFourVertexGraphs(t *testing.T) {
 pairs:=[]Edge{{0,1,-1},{0,2,0},{0,3,1},{1,2,-1},{1,3,0},{2,3,1}}
 for mask:=0;mask<64;mask++ {
  edges:=[]Edge{}
  for i,e:=range pairs {if mask&(1<<i)!=0 {edges=append(edges,e)}}
  target:=oracleClosure(edges)
  count:=4
  for i:=0;i<4;i++ {first:=true;for j:=0;j<i;j++ {if target[i][j] {first=false}};if first {count--}}
  best:=int64(100)
  for sub:=0;sub<(1<<len(edges));sub++ {
   candidate:=[]Edge{};var weight int64
   for i,e:=range edges {if sub&(1<<i)!=0 {candidate=append(candidate,e);weight+=e.Weight}}
   if len(candidate)==count && oracleClosure(candidate)==target && weight<best {best=weight}
  }
  for _,algorithm:=range []struct{name string; run func(int,[]Edge)([]Edge,error)}{{"Kruskal",Kruskal},{"Prim",Prim}} {
   got,err:=algorithm.run(4,edges)
   if err!=nil {t.Fatal(err)}
   if err:=ValidateForest(4,edges,got);err!=nil {t.Fatalf("%s mask %d: %v",algorithm.name,mask,err)}
   var weight int64
   for _,e:=range got {weight+=e.Weight;found:=false;for _,original:=range edges {if e==original {found=true}};if !found {t.Fatalf("%s mask %d: foreign edge",algorithm.name,mask)}}
   if len(got)!=count || oracleClosure(got)!=target || weight!=best {t.Fatalf("%s mask %d: invalid forest %v, weight %d want %d",algorithm.name,mask,got,weight,best)}
  }
 }
}
