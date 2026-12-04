// Package mergesort provides a stable, non-mutating merge sort for integers.
package mergesort

// Sort returns a sorted copy of values in O(n log n) time and O(n) space.
func Sort(values []int) []int {
 if len(values)<2 { return append([]int{},values...) }
 mid:=len(values)/2
 left,right:=Sort(values[:mid]),Sort(values[mid:])
 result:=make([]int,0,len(values))
 i,j:=0,0
 for i<len(left)&&j<len(right) {
  if left[i]<=right[j] {result=append(result,left[i]);i++} else {result=append(result,right[j]);j++}
 }
 result=append(result,left[i:]...)
 return append(result,right[j:]...)
}
