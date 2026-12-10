# Karatsuba multiplication — correctness and complexity

For nonnegative integers, split at base B = 10^m:

a = a1 B + a0, b = b1 B + b0.

Compute p2 = a1 b1, p0 = a0 b0 and p1 = (a1+a0)(b1+b0) - p2 - p0.
Then ab = p2 B² + p1 B + p0, an exact algebraic identity.

**Induction:** The base case multiplies directly. Every recursive operand has fewer decimal digits (except that sums may gain one digit; they remain smaller than the original for sufficiently large inputs), so induction establishes the three subproducts. Substitution establishes the result. Signs are restored after multiplying absolute values.

**Cost:** Three half-size multiplications and linear-time additions yield T(n)=3T(n/2)+O(n), or O(n^log₂3) ≈ O(n^1.585) digit operations. The implementation uses decimal conversions and arbitrary-precision library arithmetic, so measured performance and constant factors depend on runtime; it is educational, not a claim to beat native multiplication.
