package inversions

import (
 "encoding/json"
 "os"
 "reflect"
 "testing"
)

func TestFixtures(t *testing.T) {
 var cases []struct { Input []int; Expected int64 }
 data,err:=os.ReadFile("../../fixtures/inversion_count.json")
 if err!=nil {t.Fatal(err)}
 if err=json.Unmarshal(data,&cases);err!=nil {t.Fatal(err)}
 for _,c:=range cases {
  before:=append([]int{},c.Input...)
  if got:=Count(c.Input);got!=c.Expected {t.Errorf("%v: got %d want %d",c.Input,got,c.Expected)}
  if !reflect.DeepEqual(before,c.Input) {t.Fatal("input mutated")}
 }
}

func TestExhaustiveSmall(t *testing.T) {
 for n:=0;n<=6;n++ {
  a:=make([]int,n)
  var visit func(int)
  visit=func(i int) {
   if i==n {
    var want int64
    for j,x:=range a {for _,y:=range a[j+1:] {if x>y {want++}}}
    if got:=Count(a);got!=want {t.Fatalf("%v: got %d want %d",a,got,want)}
    return
   }
   for v:=0;v<3;v++ {a[i]=v;visit(i+1)}
  }
  visit(0)
 }
}

func BenchmarkCount(b *testing.B) {
 a:=make([]int,4096)
 for i:=range a {a[i]=len(a)-i}
 b.ResetTimer()
 for i:=0;i<b.N;i++ {Count(a)}
}
