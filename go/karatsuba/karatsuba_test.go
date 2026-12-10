package karatsuba

import (
 "encoding/json"
 "math/big"
 "os"
 "testing"
)

func TestSharedFixtures(t *testing.T) {
 data,err:=os.ReadFile("../../fixtures/karatsuba.json")
 if err!=nil {t.Fatal(err)}
 var cases []struct{A string `json:"a"`;B string `json:"b"`;Product string `json:"product"`}
 if err:=json.Unmarshal(data,&cases);err!=nil {t.Fatal(err)}
 for _,tc:=range cases {
  a,ok:=new(big.Int).SetString(tc.A,10);if !ok {t.Fatal(tc.A)}
  b,ok:=new(big.Int).SetString(tc.B,10);if !ok {t.Fatal(tc.B)}
  got:=Multiply(a,b)
  if got.String()!=tc.Product {t.Errorf("%s * %s: got %s, want %s",tc.A,tc.B,got,tc.Product)}
  if a.String()!=tc.A||b.String()!=tc.B {t.Fatal("input mutated")}
 }
}
func TestSmallPairs(t *testing.T) {
 for a:=-40;a<=40;a++ {
  for b:=-40;b<=40;b++ {
   got:=Multiply(big.NewInt(int64(a)),big.NewInt(int64(b)))
   if got.Int64()!=int64(a*b) {t.Fatalf("%d * %d = %s",a,b,got)}
  }
 }
}
func BenchmarkKaratsuba(b *testing.B) {
 x,_:=new(big.Int).SetString("12345678901234567890123456789012345678901234567890",10)
 y,_:=new(big.Int).SetString("98765432109876543210987654321098765432109876543210",10)
 b.ResetTimer()
 for i:=0;i<b.N;i++ {Multiply(x,y)}
}
