// Package coreadapter contains offline configuration adapters.
// It deliberately does not start a process or establish a provider session.
package coreadapter

import (
 "context"
 "encoding/json"
 "errors"
 "net/url"
 "strconv"
 "strings"
)

type Xray struct {}

// BuildVLESS accepts only the existing raw/TCP, security=none subset.
// All other options fail closed rather than being silently dropped.
func (Xray) BuildVLESS(ctx context.Context, raw string, port int) ([]byte,error) {
 if err:=ctx.Err();err!=nil{return nil,err}
 if port<1 || port>65535{return nil,errors.New("invalid local port")}
 u,err:=url.Parse(raw)
 if err!=nil || u.Scheme!="vless" || u.User==nil || u.Hostname()=="" || u.Path!="" {return nil,errors.New("invalid VLESS URI")}
 if _,ok:=u.User.Password();ok{return nil,errors.New("unexpected password field")}
 id:=u.User.Username()
 if !validUUID(id){return nil,errors.New("invalid VLESS UUID")}
 remote,err:=strconv.Atoi(u.Port())
 if err!=nil || remote<1 || remote>65535{return nil,errors.New("invalid remote port")}
 q,err:=url.ParseQuery(u.RawQuery)
 if err!=nil{return nil,errors.New("invalid parameters")}
 allowed:=map[string]bool{"type":true,"security":true,"encryption":true,"headerType":true,"path":true}
 for k,v:=range q {if !allowed[k] || len(v)!=1{return nil,errors.New("unsupported or ambiguous VLESS parameter")}}
 if t:=q.Get("type");t!="" && t!="raw" && t!="tcp"{return nil,errors.New("unsupported transport")}
 if s:=q.Get("security");s!="" && s!="none"{return nil,errors.New("unsupported security")}
 if e:=q.Get("encryption");e!="" && e!="none"{return nil,errors.New("unsupported encryption")}
 header:=q.Get("headerType")
 if header==""{header="none"}
 if header!="none" && header!="http"{return nil,errors.New("unsupported header")}
 if header=="none" && q.Get("path")!="" {return nil,errors.New("path without HTTP header")}
 h:=map[string]any{"type":header}
 if header=="http" && q.Get("path")!=""{h["request"]=map[string]any{"path":[]string{q.Get("path")}}}
 cfg:=map[string]any{
 "log":map[string]any{"loglevel":"warning"},
 "inbounds":[]any{map[string]any{"tag":"local-socks","listen":"127.0.0.1","port":port,"protocol":"socks","settings":map[string]any{"auth":"noauth","udp":true}}},
 "outbounds":[]any{map[string]any{"tag":"selected-proxy","protocol":"vless","settings":map[string]any{"vnext":[]any{map[string]any{"address":u.Hostname(),"port":remote,"users":[]any{map[string]any{"id":id,"encryption":"none"}}}}},"streamSettings":map[string]any{"network":"raw","security":"none","rawSettings":map[string]any{"header":h}}}},
 "routing":map[string]any{"domainStrategy":"AsIs","rules":[]any{map[string]any{"type":"field","inboundTag":[]string{"local-socks"},"outboundTag":"selected-proxy"}}},
 }
 return json.Marshal(cfg)
}

func validUUID(s string)bool{
 if len(s)!=36{return false}
 for i,c:=range s{
 if i==8||i==13||i==18||i==23{if c!='-'{return false};continue}
 if !strings.ContainsRune("0123456789abcdefABCDEF",c){return false}
 }
 return true
}
