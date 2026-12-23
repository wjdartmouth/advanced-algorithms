package foundations

import (
 "testing"
 "sort"
 "math/big"
 "github.com/wjdartmouth/advanced-algorithms/go/binarysearch"
 "github.com/wjdartmouth/advanced-algorithms/go/mergesort"
 "github.com/wjdartmouth/advanced-algorithms/go/quicksort"
 "github.com/wjdartmouth/advanced-algorithms/go/inversions"
 "github.com/wjdartmouth/advanced-algorithms/go/karatsuba"
)

func BenchmarkMatchedFoundations(b *testing.B){
 values:=make([]int,2000)
 for i:=range values{values[i]=(i*7919+170)%100000}
 ordered:=append([]int(nil),values...)
 sort.Ints(ordered)
 x:=new(big.Int).Exp(big.NewInt(10),big.NewInt(120),nil)
 x.Add(x,big.NewInt(123456789))
 y:=new(big.Int).Exp(big.NewInt(10),big.NewInt(119),nil)
 y.Add(y,big.NewInt(987654321))
 for _,c:=range []struct{name string;run func()}{
 {"binary_search",func(){binarysearch.Search(ordered,50000)}},
 {"merge_sort",func(){mergesort.Sort(values)}},
 {"quick_sort",func(){quicksort.Sort(values)}},
 {"inversions",func(){inversions.Count(values)}},
 {"karatsuba",func(){karatsuba.Multiply(x,y)}},
 }{
 b.Run(c.name,func(b *testing.B){b.ReportAllocs();for i:=0;i<b.N;i++{c.run()}})
 }
}
