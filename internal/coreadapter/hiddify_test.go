package coreadapter

import (
 "bytes"
 "context"
 "testing"
)

func TestHiddifyConservativeSchema(t *testing.T){
 ctx:=context.Background()
 raw:=sample+"?type=tcp&security=none&encryption=none"
 got,err:=(Hiddify{}).BuildVLESS(ctx,raw,1080)
 if err!=nil{t.Fatal(err)}
 want,err:=(SingBox{}).BuildVLESS(ctx,raw,1080)
 if err!=nil||!bytes.Equal(got,want){t.Fatal("shared schema mismatch")}
 for _,q:=range []string{"?headerType=http","?security=reality","?type=ws","?unknown=value"}{
  if _,err:=(Hiddify{}).BuildVLESS(ctx,sample+q,1080);err==nil{t.Fatal("unsupported profile accepted")}
 }
 cancelled,cancel:=context.WithCancel(ctx)
 cancel()
 if _,err:=(Hiddify{}).BuildVLESS(cancelled,raw,1080);err==nil{t.Fatal("cancelled build accepted")}
}
