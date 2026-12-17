package shortestpath

import (
 "errors"
 "math/big"
)

var ErrNegativeCycle = errors.New("reachable negative cycle")
var ErrDistanceOverflow = errors.New("distance outside int64")

// BellmanFord returns reachable distances or an error for a reachable negative cycle.
// Exact intermediate arithmetic avoids overflow masking cycle detection.
func BellmanFord(graph map[int][]Edge,start int)(map[int]int64,error){
 vertices:=map[int]bool{start:true}
 for v,edges:=range graph{vertices[v]=true;for _,e:=range edges{vertices[e.To]=true}}
 dist:=map[int]*big.Int{start:big.NewInt(0)}
 relax:=func(apply bool)bool{
  changed:=false
  for v,edges:=range graph{
   for _,e:=range edges{
    d,ok:=dist[v];if !ok{continue}
    candidate:=new(big.Int).Add(d,big.NewInt(e.Weight))
    old,ok:=dist[e.To]
    if !ok||candidate.Cmp(old)<0{
     if !apply{return true}
     dist[e.To]=candidate;changed=true
    }
   }
  }
  return changed
 }
 for i:=1;i<len(vertices);i++{if !relax(true){break}}
 if relax(false){return nil,ErrNegativeCycle}
 result:=make(map[int]int64,len(dist))
 for v,d:=range dist{if !d.IsInt64(){return nil,ErrDistanceOverflow};result[v]=d.Int64()}
 return result,nil
}
