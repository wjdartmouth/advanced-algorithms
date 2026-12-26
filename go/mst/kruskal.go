// Package mst implements minimum spanning forests of undirected graphs.
package mst

import (
 "fmt"
 "sort"
)

type Edge struct { U, V int; Weight int64 }

// Kruskal returns a minimum spanning forest without modifying the input.
func Kruskal(n int, edges []Edge) ([]Edge, error) {
 if n < 0 { return nil, fmt.Errorf("negative vertex count") }
 for _, e := range edges {
  if e.U < 0 || e.U >= n || e.V < 0 || e.V >= n { return nil, fmt.Errorf("invalid endpoint") }
 }
 ordered := append([]Edge(nil), edges...)
 sort.Slice(ordered,func(i,j int)bool{
  a,b:=ordered[i],ordered[j]
  if a.Weight!=b.Weight{return a.Weight<b.Weight}
  if a.U!=b.U{return a.U<b.U}
  return a.V<b.V
 })
 parent,size:=make([]int,n),make([]int,n)
 for i:=range parent {parent[i]=i;size[i]=1}
 find:=func(x int)int{
  for parent[x]!=x {parent[x]=parent[parent[x]];x=parent[x]}
  return x
 }
 forest:=make([]Edge,0)
 for _,e:=range ordered {
  a,b:=find(e.U),find(e.V)
  if a==b{continue}
  if size[a]<size[b]{a,b=b,a}
  parent[b]=a
  size[a]+=size[b]
  forest=append(forest,e)
 }
 return forest,nil
}
