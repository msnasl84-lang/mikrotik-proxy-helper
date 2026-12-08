package coreadapter

import (
 "context"
 "encoding/json"
 "testing"
)

func TestSingBoxPlainTCP(t *testing.T){
 b,err:=(SingBox{}).BuildVLESS(context.Background(),sample+"?type=tcp&security=none&encryption=none",1080)
 if err!=nil{t.Fatal(err)}
 var cfg struct{
 Inbounds []struct{Type,Listen string}
 Outbounds []struct{Type,Server,UUID string}
 Route struct{Final string}
 }
 if json.Unmarshal(b,&cfg)!=nil||len(cfg.Inbounds)!=1||len(cfg.Outbounds)!=1{t.Fatal("bad config")}
 if cfg.Inbounds[0].Listen!="127.0.0.1"||cfg.Inbounds[0].Type!="socks"||cfg.Outbounds[0].Type!="vless"||cfg.Route.Final!="selected-proxy"{t.Fatal("bad routing")}
}
func TestSingBoxRejectUnsupported(t *testing.T){
 for _,q:=range []string{"?headerType=http","?type=tcp&path=%2Fa","?security=reality","?type=ws","?encryption=other","?type=tcp&type=raw","?flow=vision"}{
 if _,err:=(SingBox{}).BuildVLESS(context.Background(),sample+q,1080);err==nil{t.Fatal("unsupported profile accepted")}
 }
}
