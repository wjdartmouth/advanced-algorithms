# Merge sort — correctness and complexity

**Claim:** `merge_sort` / `Sort` returns a nondecreasing permutation of the input without modifying it.

**Base case:** For zero or one elements, copying the input is already sorted and preserves the multiset.

**Induction:** Assume the recursive calls correctly sort the left and right halves. During merging, the output is sorted and consists exactly of the elements already removed from the two halves. The next output is the smaller front element; because each half is sorted, no remaining element can be smaller. Appending the unconsumed suffix maintains order and preserves every element exactly once. Thus the full result is sorted and is a permutation.

**Stability:** Equal front elements are taken from the left half first (`<=`), preserving relative order across halves; induction gives stability within halves.

**Complexity:** `T(n)=2T(n/2)+O(n)=O(n log n)` by the Master Theorem. The merge allocates O(n) auxiliary memory; peak live auxiliary storage is O(n) across the recursion.
