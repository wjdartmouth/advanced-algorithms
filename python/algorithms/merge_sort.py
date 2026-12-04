"""Stable merge sort. Time O(n log n), auxiliary space O(n)."""

from collections.abc import Sequence


def merge_sort(values: Sequence[int]) -> list[int]:
    """Return a sorted copy, preserving input and equal-element order."""
    if len(values) < 2:
        return list(values)
    middle = len(values) // 2
    left = merge_sort(values[:middle])
    right = merge_sort(values[middle:])
    merged: list[int] = []
    i = j = 0
    while i < len(left) and j < len(right):
        if left[i] <= right[j]:
            merged.append(left[i])
            i += 1
        else:
            merged.append(right[j])
            j += 1
    merged.extend(left[i:])
    merged.extend(right[j:])
    return merged
