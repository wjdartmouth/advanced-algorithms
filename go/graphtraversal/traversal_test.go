package graphtraversal

import (
 "encoding/json"
 "os"
 "reflect"
 "testing"
)

func TestSharedFixtures(t *testing.T) {
 raw,err:=os.ReadFile("../../fixtures/graph_traversal.json")
 if err!=nil { t.Fatal(err) }
 var cases []struct {
  Graph map[int][]int
  Start int
  BFS []int
  DFS []int
 }
 if err=json.Unmarshal(raw,&cases);err!=nil { t.Fatal(err) }
 for _,c:=range cases {
  if got:=BFS(c.Graph,c.Start);!reflect.DeepEqual(got,c.BFS) { t.Errorf("BFS: got %v want %v",got,c.BFS) }
  if got:=DFS(c.Graph,c.Start);!reflect.DeepEqual(got,c.DFS) { t.Errorf("DFS: got %v want %v",got,c.DFS) }
 }
}
