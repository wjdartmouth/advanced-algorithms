"""Count strict inversions without modifying the input."""

def count_inversions(values: list[int]) -> int:
    def solve(a: list[int]) -> tuple[list[int], int]:
        if len(a) < 2:
            return a, 0
        mid = len(a) // 2
        left, x = solve(a[:mid])
        right, y = solve(a[mid:])
        i = j = 0
        out = []
        total = x + y
        while i < len(left) and j < len(right):
            if left[i] <= right[j]:
                out.append(left[i])
                i += 1
            else:
                out.append(right[j])
                j += 1
                total += len(left) - i
        return out + left[i:] + right[j:], total
    return solve(list(values))[1]
