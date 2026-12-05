# Three-way quicksort: correctness and complexity

The input is copied before sorting, so callers retain their original slice/list.

**Partition invariant:** During each partition pass, the current interval is divided into elements less than the pivot (`[lo,lt)`), equal to the pivot (`[lt,i)`), unclassified (`[i,gt]`), and greater than the pivot (`(gt,hi]`). Each comparison moves one unclassified element into its correct region, reducing the unclassified interval. When `i > gt`, every element in the middle region equals the pivot, and all smaller/larger elements lie on their respective sides.

**Induction:** An interval of length zero or one is sorted. For larger intervals, partitioning preserves the multiset and establishes the order between the three regions. Recursively sorting the strictly smaller and strictly larger regions therefore sorts the entire interval. The iterative stack performs the same recursive decomposition.

**Complexity:** Each partition is linear in its interval length. Balanced partitions give O(n log n) time; adversarially unbalanced partitions can give O(n²). Equal elements are grouped in one pass. The explicit stack is O(n) worst case. This algorithm is not stable.
