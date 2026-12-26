package mst

import (
 "reflect"
 "testing"
)

func TestKruskalForest(t *testing.T) {
 edges:=[]Edge{{0,1,4},{0,1,-2},{1,2,1},{0,2,5},{3,3,-9}}
 original:=append([]Edge(nil),edges...)
 got,err:=Kruskal(5,edges)
 want:=[]Edge{{0,1,-2},{1,2,1}}
 if err!=nil || !reflect.DeepEqual(got,want) || !reflect.DeepEqual(edges,original) {t.Fatalf("got %v, %v",got,err)}
}
func TestKruskalValidation(t *testing.T) {
 if got,err:=Kruskal(0,nil);err!=nil||len(got)!=0{t.Fatal(got,err)}
 if _,err:=Kruskal(2,[]Edge{{0,2,1}});err==nil{t.Fatal("invalid endpoint accepted")}
 if _,err:=Kruskal(-1,nil);err==nil{t.Fatal("negative count accepted")}
}
