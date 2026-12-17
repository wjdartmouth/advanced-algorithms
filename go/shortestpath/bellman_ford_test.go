package shortestpath

import (
 "encoding/json"
 "errors"
 "math"
 "math/rand"
 "os"
 "reflect"
 "testing"
)
func TestBellmanFordFixtures(t *testing.T){
 raw,err:=os.ReadFile("../../fixtures/bellman_ford.json");if err!=nil{t.Fatal(err)}
 var cases []struct{Graph map[int][]Edge;Start int;Dist map[int]int64;Negative bool}
 if err=json.Unmarshal(raw,&cases);err!=nil{t.Fatal(err)}
 for _,c:=range cases{
  got,err:=BellmanFord(c.Graph,c.Start)
  if c.Negative{if !errors.Is(err,ErrNegativeCycle){t.Fatalf("expected cycle, got %v",err)}}else if err!=nil||!reflect.DeepEqual(got,c.Dist){t.Fatalf("got %v err %v want %v",got,err,c.Dist)}
 }
}
func TestBellmanFordOracle(t *testing.T){
 rng:=rand.New(rand.NewSource(170))
 for trial:=0;trial<100;trial++{
  g:=map[int][]Edge{}
  for v:=0;v<8;v++{for u:=0;u<8;u++{if rng.Intn(4)==0{g[v]=append(g[v],Edge{u,int64(rng.Intn(10))})}}}
  want,err:=Dijkstra(g,0);if err!=nil{t.Fatal(err)}
  got,err:=BellmanFord(g,0);if err!=nil||!reflect.DeepEqual(got,want){t.Fatalf("got %v want %v err %v",got,want,err)}
 }
}
func TestBellmanFordOverflow(t *testing.T){
 g:=map[int][]Edge{0:{{1,math.MinInt64}},1:{{2,-1}}}
 if _,err:=BellmanFord(g,0);!errors.Is(err,ErrDistanceOverflow){t.Fatalf("got %v",err)}
 g[2]=[]Edge{{1,0}}
 if _,err:=BellmanFord(g,0);!errors.Is(err,ErrNegativeCycle){t.Fatalf("got %v",err)}
}
