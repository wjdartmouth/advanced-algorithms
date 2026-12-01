package binarysearch

import (
 "encoding/json"
 "os"
 "testing"
)

func TestSharedFixtures(t *testing.T) {
 var cases []struct {
  Values []int `json:"values"`
  Target int `json:"target"`
  Expected int `json:"expected"`
 }
 data,err:=os.ReadFile("../../fixtures/binary_search.json")
 if err!=nil {t.Fatal(err)}
 if err:=json.Unmarshal(data,&cases);err!=nil {t.Fatal(err)}
 for _,c:=range cases {
  if got:=Search(c.Values,c.Target);got!=c.Expected {t.Errorf("Search(%v,%d)=%d, want %d",c.Values,c.Target,got,c.Expected)}
 }
}

func BenchmarkSearch(b *testing.B) {
 values:=make([]int,1<<16)
 for i:=range values {values[i]=2*i}
 b.ResetTimer()
 for i:=0;i<b.N;i++ {Search(values,65536)}
}
