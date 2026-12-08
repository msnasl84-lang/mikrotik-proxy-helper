package subscription

import (
 "encoding/base64"
 "encoding/json"
 "strings"
 "testing"
)

func TestParseVLESS(t *testing.T){
 raw:="vless://synthetic-secret@example.invalid:443?type=ws&security=tls&encryption=none#test"
 for _,s:=range []string{raw,base64.RawURLEncoding.EncodeToString([]byte(raw)),raw+"\n"+raw}{
  p,err:=Parse([]byte(s))
  if err!=nil || len(p)!=1 {t.Fatal("parse failed",err)}
  if p[0].Protocol!="vless" || p[0].Transport!="ws" || p[0].Security!="tls" || p[0].Encryption!="none" || p[0].Raw!=raw || p[0].Status!="unvalidated"{t.Fatal("metadata mismatch")}
  b,_:=json.Marshal(p)
  if strings.Contains(string(b),"synthetic-secret"){t.Fatal("secret serialized")}
 }
}
func TestVMess(t *testing.T){
 raw:="vmess://"+base64.StdEncoding.EncodeToString([]byte(`{"add":"example.invalid","port":"443","net":"ws","tls":"tls","scy":"auto","id":"synthetic"}`))
 p,err:=Parse([]byte(raw));if err!=nil || len(p)!=1 || p[0].Port!=443 || p[0].Encryption!="auto"{t.Fatal("VMess parse failed",err)}
}
func TestRejectedAndUnknown(t *testing.T){
 for _,s:=range []string{"","not a link","vless://example.invalid:443","vless://x@example.invalid:443?security=tls&security=none","[]"}{
  if _,err:=Parse([]byte(s));err==nil{t.Fatal("accepted invalid input")}
 }
 p,err:=Parse([]byte("future://opaque"));if err!=nil || p[0].Status!="unknown-protocol"{t.Fatal("unknown protocol lost")}
 p,err=Parse([]byte("ss://opaque"));if err!=nil || p[0].Status!="format-validation-required"{t.Fatal("SS incorrectly classified")}
}
