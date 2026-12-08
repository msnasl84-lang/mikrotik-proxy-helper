package coreadapter

import (
 "context"
 "encoding/json"
 "errors"
 "net/url"
 "strconv"
)

// SingBox builds only plain VLESS TCP configurations. Xray HTTP header
// camouflage is not equivalent to the sing-box HTTP transport.
type SingBox struct{}

func (SingBox) BuildVLESS(ctx context.Context, raw string, port int) ([]byte,error) {
 if err:=ctx.Err();err!=nil{return nil,err}
 if port<1 || port>65535{return nil,errors.New("invalid local port")}
 u,err:=url.Parse(raw)
 if err!=nil || u.Scheme!="vless" || u.User==nil || u.Hostname()=="" || u.Path!="" {return nil,errors.New("invalid VLESS URI")}
 if _,ok:=u.User.Password();ok{return nil,errors.New("unexpected password field")}
 if !validUUID(u.User.Username()){return nil,errors.New("invalid VLESS UUID")}
 remote,err:=strconv.Atoi(u.Port())
 if err!=nil || remote<1 || remote>65535{return nil,errors.New("invalid remote port")}
 q,err:=url.ParseQuery(u.RawQuery)
 if err!=nil{return nil,errors.New("invalid parameters")}
 allowed:=map[string]bool{"type":true,"security":true,"encryption":true,"headerType":true}
 for k,v:=range q{if !allowed[k]||len(v)!=1{return nil,errors.New("unsupported or ambiguous parameter")}}
 if t:=q.Get("type");t!=""&&t!="raw"&&t!="tcp"{return nil,errors.New("unsupported transport")}
 if s:=q.Get("security");s!=""&&s!="none"{return nil,errors.New("unsupported security")}
 if e:=q.Get("encryption");e!=""&&e!="none"{return nil,errors.New("unsupported encryption")}
 if h:=q.Get("headerType");h!=""&&h!="none"{return nil,errors.New("unsupported TCP header")}
 cfg:=map[string]any{
  "log":map[string]any{"level":"warn"},
  "inbounds":[]any{map[string]any{"type":"socks","tag":"local-socks","listen":"127.0.0.1","listen_port":port}},
  "outbounds":[]any{map[string]any{"type":"vless","tag":"selected-proxy","server":u.Hostname(),"server_port":remote,"uuid":u.User.Username()}},
  "route":map[string]any{"final":"selected-proxy"},
 }
 return json.Marshal(cfg)
}
