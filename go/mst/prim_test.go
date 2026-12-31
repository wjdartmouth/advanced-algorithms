package mst

import (
 "encoding/json"
 "os"
 "reflect"
 "testing"
)

func TestPrimFixtures(t *testing.T) {
 raw,err:=os.ReadFile("../../fixtures/mst.json")
 if err!=nil {t.Fatal(err)}
 var cases []struct{Name string; N int; Edges [][3]int64; Weight int64; Count int}
 if err=json.Unmarshal(raw,&cases);err!=nil {t.Fatal(err)}
 for _,c:=range cases {
  t.Run(c.Name,func(t *testing.T){
   var edges []Edge
   allowed:=map[Edge]bool{}
   for _,e:=range c.Edges {edge:=Edge{int(e[0]),int(e[1]),e[2]};edges=append(edges,edge);allowed[edge]=true}
   before:=append([]Edge(nil),edges...)
   forest,err:=Prim(c.N,edges)
   if err!=nil {t.Fatal(err)}
   var weight int64
   for _,e:=range forest {if !allowed[e]{t.Fatal("unexpected edge")};weight+=e.Weight}
   if len(forest)!=c.Count || weight!=c.Weight || !reflect.DeepEqual(edges,before) {t.Fatal("fixture mismatch or input mutation")}
  })
 }
}

func TestPrimCrossCheck(t *testing.T) {
 var pairs []Edge
 for u:=0;u<4;u++ {for v:=u+1;v<4;v++ {pairs=append(pairs,Edge{u,v,int64(u-v)})}}
 weight:=func(es []Edge)int64{var w int64;for _,e:=range es{w+=e.Weight};return w}
 for mask:=0;mask<64;mask++ {
  var edges []Edge
  for i,e:=range pairs {if mask&(1<<i)!=0 {edges=append(edges,e)}}
  a,err:=Prim(4,edges);if err!=nil{t.Fatal(err)}
  b,err:=Kruskal(4,edges);if err!=nil{t.Fatal(err)}
  if len(a)!=len(b)||weight(a)!=weight(b){t.Fatalf("mask %d mismatch",mask)}
 }
}

func TestPrimInvalid(t *testing.T) {
 if _,err:=Prim(-1,nil);err==nil {t.Fatal("negative count accepted")}
 for _,e:=range []Edge{{0,2,1},{-1,0,1}} {
  if _,err:=Prim(2,[]Edge{e});err==nil {t.Fatal("invalid endpoint accepted")}
 }
}
