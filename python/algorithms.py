def binary_search(a: list[int], target: int) -> int:
    lo, hi = 0, len(a)
    while lo < hi:
        m = (lo + hi) // 2
        if a[m] < target:
            lo = m + 1
        else:
            hi = m
    return lo if lo < len(a) and a[lo] == target else -1

def merge_sort(a: list[int]) -> list[int]:
    return _merge(a)[0]

def inversion_count(a: list[int]) -> int:
    return _merge(a)[1]

def _merge(a: list[int]) -> tuple[list[int], int]:
    if len(a) < 2:
        return a[:], 0
    l, x = _merge(a[:len(a)//2])
    r, y = _merge(a[len(a)//2:])
    i = j = 0
    out = []
    count = x + y
    while i < len(l) and j < len(r):
        if l[i] <= r[j]:
            out.append(l[i]); i += 1
        else:
            out.append(r[j]); j += 1
            count += len(l)-i
    return out+l[i:]+r[j:], count

def quick_sort(a: list[int]) -> list[int]:
    if len(a) < 2:
        return a[:]
    p = a[len(a)//2]
    return quick_sort([x for x in a if x < p])+[x for x in a if x == p]+quick_sort([x for x in a if x > p])

def karatsuba(a: int, b: int) -> int:
    if a < 0 or b < 0:
        return (-1 if (a < 0) != (b < 0) else 1)*karatsuba(abs(a), abs(b))
    if min(a,b) < 10:
        return a*b
    m = max(a.bit_length(), b.bit_length())//2
    base = 1 << m
    x,y = divmod(a,base)
    u,v = divmod(b,base)
    z0,z2 = karatsuba(y,v),karatsuba(x,u)
    z1 = karatsuba(x+y,u+v)-z0-z2
    return z2*base*base+z1*base+z0
