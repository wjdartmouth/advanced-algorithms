// Package quicksort implements iterative three-way partition quicksort.
package quicksort

// Sort returns a sorted copy; average O(n log n), worst O(n²).
func Sort(values []int) []int {
 result:=append([]int{},values...)
 if len(result)<2 {return result}
 type interval struct{lo,hi int}
 pending:=[]interval{{0,len(result)-1}}
 for len(pending)>0 {
  p:=pending[len(pending)-1]
  pending=pending[:len(pending)-1]
  if p.lo>=p.hi {continue}
  pivot:=result[p.lo+(p.hi-p.lo)/2]
  lt,i,gt:=p.lo,p.lo,p.hi
  for i<=gt {
   if result[i]<pivot {
    result[lt],result[i]=result[i],result[lt]
    lt++;i++
   } else if result[i]>pivot {
    result[i],result[gt]=result[gt],result[i]
    gt--
   } else {i++}
  }
  pending=append(pending,interval{p.lo,lt-1},interval{gt+1,p.hi})
 }
 return result
}
