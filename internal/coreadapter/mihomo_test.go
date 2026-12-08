package coreadapter

import (
 "context"
 "encoding/json"
 "testing"
)

func TestMihomoPlainTCP(t *testing.T){
 b,err:=(Mihomo{}).BuildVLESS(context.Background(),sample+"?type=tcp&security=none&encryption=none",1080)
 if err!=nil{t.Fatal(err)}
 var cfg struct{
 Port int `json:"socks-port"`
 LAN bool `json:"allow-lan"`
 Bind string `json:"bind-address"`
 Mode string
 Proxies []struct{Name,Type,Network string; TLS,UDP bool}
 Rules []string
 }
 if json.Unmarshal(b,&cfg)!=nil||len(cfg.Proxies)!=1||len(cfg.Rules)!=1{t.Fatal("bad config")}
 p:=cfg.Proxies[0]
 if cfg.Port!=1080||cfg.LAN||cfg.Bind!="127.0.0.1"||cfg.Mode!="rule"||p.Type!="vless"||p.Network!="tcp"||p.TLS||!p.UDP||cfg.Rules[0]!="MATCH,"+p.Name{t.Fatal("bad routing")}
}

func TestMihomoRejectUnsupported(t *testing.T){
 for _,q:=range []string{"?headerType=http","?type=tcp&path=%2Fa","?security=reality","?type=ws","?encryption=other","?type=tcp&type=raw","?flow=vision"}{
 if _,err:=(Mihomo{}).BuildVLESS(context.Background(),sample+q,1080);err==nil{t.Fatal("unsupported profile accepted")}
 }
}
