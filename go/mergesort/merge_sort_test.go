package mergesort

import (
 "encoding/json"
 "os"
 "reflect"
 "testing"
)

func TestSharedFixtures(t *testing.T) {
 var cases []struct {
  Input []int `json:"input"`
  Expected []int `json:"expected"`
 }
 data,err:=os.ReadFile("../../fixtures/merge_sort.json")
 if err!=nil {t.Fatal(err)}
 if err:=json.Unmarshal(data,&cases);err!=nil {t.Fatal(err)}
 for _,c:=range cases {
  before:=append([]int{},c.Input...)
  got:=Sort(c.Input)
  if !reflect.DeepEqual(got,c.Expected) {t.Errorf("Sort(%v)=%v, want %v",c.Input,got,c.Expected)}
  if !reflect.DeepEqual(c.Input,before) {t.Errorf("input mutated: %v",c.Input)}
 }
}

func BenchmarkSort(b *testing.B) {
 input:=make([]int,4096)
 for i:=range input {input[i]=len(input)-i}
 b.ResetTimer()
 for i:=0;i<b.N;i++ {Sort(input)}
}
