package scc

import (
 "math/rand"
 "testing"
)

func TestRandomOracle(t *testing.T) {
 rng:=rand.New(rand.NewSource(170))
 for n:=1;n<=12;n++ {
  for trial:=0;trial<30;trial++ {
   graph:=map[int][]int{}
   reach:=make([][]bool,n)
   for v:=0;v<n;v++ {
    graph[v]=nil
    reach[v]=make([]bool,n)
    reach[v][v]=true
    for w:=0;w<n;w++ {
     if rng.Intn(4)==0 { graph[v]=append(graph[v],w); reach[v][w]=true }
    }
   }
   for k:=0;k<n;k++ { for i:=0;i<n;i++ { for j:=0;j<n;j++ {
    reach[i][j]=reach[i][j] || (reach[i][k] && reach[k][j])
   } } }
   for _,algorithm:=range []func(map[int][]int)[][]int{Kosaraju,Tarjan} {
    labels:=map[int]int{}
    for id,part:=range algorithm(graph) { for _,v:=range part {
     if _,ok:=labels[v];ok || v<0 || v>=n { t.Fatal("invalid partition") }
     labels[v]=id
    } }
    if len(labels)!=n { t.Fatal("missing vertices") }
    for i:=0;i<n;i++ { for j:=0;j<n;j++ {
     if (labels[i]==labels[j]) != (reach[i][j] && reach[j][i]) { t.Fatalf("incorrect partition n=%d trial=%d",n,trial) }
    } }
   }
  }
 }
}
