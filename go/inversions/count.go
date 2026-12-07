// Package inversions counts strict inversions using merge sort.
package inversions

// Count returns the number of pairs i < j with values[i] > values[j].
func Count(values []int) int64 {
 _, n := solve(values)
 return n
}

func solve(a []int) ([]int, int64) {
 if len(a)<2 { return append([]int(nil),a...),0 }
 mid:=len(a)/2
 left,x:=solve(a[:mid])
 right,y:=solve(a[mid:])
 out:=make([]int,0,len(a))
 i,j,total:=0,0,x+y
 for i<len(left)&&j<len(right) {
  if left[i]<=right[j] {
   out=append(out,left[i]);i++
  } else {
   out=append(out,right[j]);j++;total+=int64(len(left)-i)
  }
 }
 out=append(out,left[i:]...)
 return append(out,right[j:]...),total
}
