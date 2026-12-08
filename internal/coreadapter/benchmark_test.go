package coreadapter

import (
 "context"
 "testing"
)

func BenchmarkOfflineBuilders(b *testing.B){
 type builder interface{BuildVLESS(context.Context,string,int)([]byte,error)}
 for _,v:=range []struct{name string; builder builder}{{"Xray",Xray{}},{"SingBox",SingBox{}},{"Mihomo",Mihomo{}},{"Hiddify",Hiddify{}}}{
 b.Run(v.name,func(b *testing.B){
  ctx:=context.Background()
  raw:=sample+"?type=tcp&security=none&encryption=none"
  b.ReportAllocs()
  b.ResetTimer()
  for i:=0;i<b.N;i++{if _,err:=v.builder.BuildVLESS(ctx,raw,1080);err!=nil{b.Fatal(err)}}
 })
 }
}
