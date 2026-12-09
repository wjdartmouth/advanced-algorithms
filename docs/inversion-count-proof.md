# Inversion counting

An inversion is a pair of indices i < j whose values satisfy a[i] > a[j].
Divide the input into contiguous halves. Every inversion belongs to exactly
one of three disjoint classes: inside the left half, inside the right half,
or crossing the split. Recursion counts the first two classes and sorts
both halves. During merging, when the next right value is strictly smaller
than the next left value, it is smaller than every remaining left value.
All those pairs are cross inversions, so add the remaining left length.
When the left value is smaller or equal, no cross inversion involving that
left value remains. Each cross pair is counted exactly once, when its right
value is emitted. Induction on input length establishes correctness.
Equal values never count as inversions.

Time: O(n log n); peak auxiliary space: O(n), including merge buffers.
Go uses int64 for counts. Both implementations preserve the input.
