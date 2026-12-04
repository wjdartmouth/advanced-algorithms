"""Binary search for the first occurrence in a sorted sequence.

Precondition: values is sorted in nondecreasing order.
Time: O(log n); extra space: O(1).
"""

from collections.abc import Sequence


def binary_search(values: Sequence[int], target: int) -> int:
    """Return the leftmost index of target, or -1 if absent."""
    lo, hi = 0, len(values)
    while lo < hi:
        mid = lo + (hi - lo) // 2
        if values[mid] < target:
            lo = mid + 1
        else:
            hi = mid
    return lo if lo < len(values) and values[lo] == target else -1
