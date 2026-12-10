package karatsuba

import "math/big"

// Multiply returns a*b without modifying either input. It uses three
// recursive multiplications per split and supports arbitrary signed integers.
func Multiply(a, b *big.Int) *big.Int {
 if a == nil || b == nil { panic("karatsuba: nil operand") }
 x:=new(big.Int).Abs(a)
 y:=new(big.Int).Abs(b)
 result:=multiplyPositive(x,y)
 if a.Sign()*b.Sign()<0 {result.Neg(result)}
 return result
}

func multiplyPositive(a,b *big.Int)*big.Int {
 if a.Sign()==0 || b.Sign()==0 {return new(big.Int)}
 if a.BitLen()<=32 || b.BitLen()<=32 {return new(big.Int).Mul(a,b)}
 digits:=len(a.String())
 if n:=len(b.String());n>digits {digits=n}
 split:=digits/2
 base:=new(big.Int).Exp(big.NewInt(10),big.NewInt(int64(split)),nil)
 highA,lowA:=new(big.Int),new(big.Int)
 highB,lowB:=new(big.Int),new(big.Int)
 highA.QuoRem(a,base,lowA)
 highB.QuoRem(b,base,lowB)
 high:=multiplyPositive(highA,highB)
 low:=multiplyPositive(lowA,lowB)
 sumA:=new(big.Int).Add(highA,lowA)
 sumB:=new(big.Int).Add(highB,lowB)
 cross:=multiplyPositive(sumA,sumB)
 cross.Sub(cross,high).Sub(cross,low)
 result:=new(big.Int).Mul(high,new(big.Int).Mul(base,base))
 result.Add(result,new(big.Int).Mul(cross,base))
 return result.Add(result,low)
}
