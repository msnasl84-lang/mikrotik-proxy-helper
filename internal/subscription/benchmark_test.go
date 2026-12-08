package subscription

import (
 "fmt"
 "strings"
 "testing"
)

func BenchmarkInventory(b *testing.B){
 for _,n:=range []int{10,100,1000,4096}{b.Run(fmt.Sprint(n),func(b *testing.B){
  var s strings.Builder
  for i:=0;i<n;i++{fmt.Fprintf(&s,"vless://00000000-0000-4000-8000-000000000001@node%d.example.invalid:443?type=tcp&security=none&encryption=none\n",i)}
  body:=[]byte(s.String())
  b.ReportAllocs()
  b.SetBytes(int64(len(body)))
  b.ResetTimer()
  for i:=0;i<b.N;i++{p,err:=Parse(body);if err!=nil||len(p)!=n{b.Fatal("inventory failed")}}
 })}
}
