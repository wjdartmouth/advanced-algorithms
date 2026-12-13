package scc

import (
 "encoding/json"
 "os"
 "reflect"
 "sort"
 "testing"
)

func TestSharedFixtures(t *testing.T) {
 raw,err:=os.ReadFile("../../fixtures/scc.json")
 if err!=nil { t.Fatal(err) }
 var cases []struct { Graph map[int][]int; Components [][]int }
 if err=json.Unmarshal(raw,&cases);err!=nil { t.Fatal(err) }
 for _,c:=range cases {
  got:=Kosaraju(c.Graph)
  for _,part:=range got { sort.Ints(part) }
  sort.Slice(got,func(i,j int)bool{return got[i][0]<got[j][0]})
  if !reflect.DeepEqual(got,c.Components) { t.Errorf("got %v want %v",got,c.Components) }
 }
}

func TestLongChain(t *testing.T) {
 graph:=map[int][]int{}
 for i:=0;i<5000;i++ { graph[i]=[]int{i+1} }
 if got:=len(Kosaraju(graph));got!=5001 { t.Fatalf("got %d components",got) }
}

func BenchmarkKosaraju(b *testing.B) {
 graph:=map[int][]int{}
 for i:=0;i<1000;i++ { graph[i]=[]int{(i+1)%1000} }
 b.ResetTimer()
 for i:=0;i<b.N;i++ { Kosaraju(graph) }
}
