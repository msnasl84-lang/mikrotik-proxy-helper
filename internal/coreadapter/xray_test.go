package coreadapter

import (
 "context"
 "encoding/json"
 "strings"
 "testing"
)

const sample="vless://00000000-0000-4000-8000-000000000001@example.invalid:443"

func TestBuildVLESS(t *testing.T){
 b,err:=(Xray{}).BuildVLESS(context.Background(),sample+"?type=tcp&security=none&encryption=none&headerType=http&path=%2Ftest",1080)
 if err!=nil{t.Fatal(err)}
 var cfg struct{
 Inbounds []struct{Listen string; Settings struct{UDP bool}}
 Outbounds []struct{Protocol string; StreamSettings struct{Network string}}
 }
 if json.Unmarshal(b,&cfg)!=nil||len(cfg.Inbounds)!=1||len(cfg.Outbounds)!=1{t.Fatal("invalid config")}
 if cfg.Inbounds[0].Listen!="127.0.0.1"||!cfg.Inbounds[0].Settings.UDP||cfg.Outbounds[0].Protocol!="vless"||cfg.Outbounds[0].StreamSettings.Network!="raw"{t.Fatal("unexpected config")}
}
func TestUnsupportedRejected(t *testing.T){
 for _,q:=range []string{"?security=tls","?security=reality","?type=ws","?flow=xtls-rprx-vision","?encryption=other","?type=tcp&type=raw","?path=/test","?unknown=secret"}{
 _,err:=(Xray{}).BuildVLESS(context.Background(),sample+q,1080)
 if err==nil||strings.Contains(err.Error(),"secret"){t.Fatal("unsafe acceptance or error")}
 }
}
