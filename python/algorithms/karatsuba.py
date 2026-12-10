"""Karatsuba multiplication for arbitrary signed Python integers."""

def karatsuba(a: int, b: int) -> int:
    """Multiply two integers using three recursive half-size products."""
    if not isinstance(a, int) or not isinstance(b, int):
        raise TypeError("karatsuba expects integer operands")
    sign = -1 if (a < 0) != (b < 0) else 1
    return sign * _multiply(abs(a), abs(b))


def _multiply(a: int, b: int) -> int:
    if a < 10 or b < 10:
        return a * b
    digits = max(len(str(a)), len(str(b)))
    split = digits // 2
    base = 10 ** split
    high_a, low_a = divmod(a, base)
    high_b, low_b = divmod(b, base)
    high = _multiply(high_a, high_b)
    low = _multiply(low_a, low_b)
    cross = _multiply(high_a + low_a, high_b + low_b) - high - low
    return high * base * base + cross * base + low
