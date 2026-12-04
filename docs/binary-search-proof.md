# Binary search — correctness and complexity

**Precondition:** The input is sorted in nondecreasing order. **Postcondition:** Return the smallest index whose value equals the target, or -1 if none exists.

**Invariant:** At each iteration, every index strictly below `lo` has value less than the target; every index at or above `hi` has value at least the target. The candidate range is `[lo, hi)`.

**Initialization:** `lo=0` and `hi=n`, so both excluded regions are empty.

**Preservation:** For midpoint `mid`, if `values[mid] < target`, sortedness makes every index up to `mid` too small; setting `lo=mid+1` preserves the invariant. Otherwise `values[mid] >= target`, and setting `hi=mid` preserves the upper-region invariant.

**Termination:** Each iteration strictly reduces `hi-lo`. At `lo=hi`, the index is the first position where a value could be at least the target. Checking equality distinguishes a leftmost match from absence.

**Complexity:** The candidate interval is at most halved per iteration, giving O(log(n+1)) time and O(1) auxiliary space.
