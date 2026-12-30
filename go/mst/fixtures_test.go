package mst

import (
 "encoding/json"
 "os"
 "testing"
)

func TestSharedMSTFixtures(t *testing.T) {
 raw,err:=os.ReadFile("../../fixtures/mst.json")
 if err!=nil {t.Fatal(err)}
 var cases []struct{Name string; N int; Edges [][3]int64; Weight int64; Count int}
 if err=json.Unmarshal(raw,&cases);err!=nil {t.Fatal(err)}
 for _,c:=range cases {
  t.Run(c.Name,func(t *testing.T){
   edges:=make([]Edge,0,len(c.Edges))
   allowed:=map[Edge]bool{}
   for _,e:=range c.Edges {edge:=Edge{int(e[0]),int(e[1]),e[2]};edges=append(edges,edge);allowed[edge]=true}
   forest,err:=Kruskal(c.N,edges)
   if err!=nil {t.Fatal(err)}
   var weight int64
   for _,e:=range forest {if !allowed[e]{t.Fatal("unexpected edge")};weight+=e.Weight}
   if len(forest)!=c.Count || weight!=c.Weight {t.Fatalf("got count %d weight %d",len(forest),weight)}
  })
 }
}
