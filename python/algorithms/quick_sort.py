"""Original iterative quicksort using a three-way partition.

Average O(n log n), worst O(n²); returns a new list.
"""


def quick_sort(values: list[int]) -> list[int]:
    result = list(values)
    if len(result) < 2:
        return result
    pending = [(0, len(result) - 1)]
    while pending:
        lo, hi = pending.pop()
        if lo >= hi:
            continue
        pivot = result[lo + (hi - lo) // 2]
        lt, i, gt = lo, lo, hi
        while i <= gt:
            if result[i] < pivot:
                result[lt], result[i] = result[i], result[lt]
                lt += 1
                i += 1
            elif result[i] > pivot:
                result[i], result[gt] = result[gt], result[i]
                gt -= 1
            else:
                i += 1
        pending.append((lo, lt - 1))
        pending.append((gt + 1, hi))
    return result
