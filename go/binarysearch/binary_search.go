// Package binarysearch provides leftmost binary search on sorted integer slices.
package binarysearch

// Search returns the first index of target in nondecreasing values, or -1.
// It takes O(log n) time and O(1) auxiliary space.
func Search(values []int, target int) int {
 lo, hi := 0, len(values)
 for lo < hi {
  mid := lo + (hi-lo)/2
  if values[mid] < target { lo = mid+1 } else { hi = mid }
 }
 if lo < len(values) && values[lo] == target { return lo }
 return -1
}
