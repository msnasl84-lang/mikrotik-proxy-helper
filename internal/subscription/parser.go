// Package subscription inventories provider links without activating them.
package subscription

import (
 "crypto/sha256"
 "encoding/base64"
 "encoding/hex"
 "encoding/json"
 "errors"
 "net/url"
 "strconv"
 "strings"
)

const MaxBytes = 2 << 20
const MaxProfiles = 4096

// Metadata is safe to serialize with respect to credentials. Endpoints and
// provider labels may still be private. Raw links must never be logged.
type Profile struct {
 ID string
 Protocol string
 Host string
 Port int
 Transport string
 Security string
 Encryption string
 Status string
 Raw string `json:"-"`
}

func decode(s string) ([]byte,error) {
 for _,enc:=range []*base64.Encoding{base64.StdEncoding,base64.RawStdEncoding,base64.URLEncoding,base64.RawURLEncoding} {
  if b,err:=enc.DecodeString(s);err==nil{return b,nil}
 }
 return nil,errors.New("invalid base64")
}

func Parse(body []byte) ([]Profile,error) {
 if len(body)==0 || len(body)>MaxBytes{return nil,errors.New("invalid subscription size")}
 s:=strings.TrimSpace(string(body))
 if !strings.Contains(s,"://"){
  compact:=strings.Join(strings.Fields(s),"")
  if b,err:=decode(compact);err==nil{s=strings.TrimSpace(string(b))}
 }
 if strings.HasPrefix(s,"{") || strings.HasPrefix(s,"["){return nil,errors.New("structured subscription not implemented")}
 seen:=map[string]bool{}
 var out []Profile
 for _,line:=range strings.Split(s,"\n"){
  line=strings.TrimSpace(line)
  if line==""{continue}
  if len(out)>=MaxProfiles{return nil,errors.New("profile limit exceeded")}
  p,err:=parseLink(line)
  if err!=nil{return nil,err}
  if !seen[p.ID]{seen[p.ID]=true;out=append(out,p)}
 }
 if len(out)==0{return nil,errors.New("no profiles")}
 return out,nil
}

func parseLink(raw string)(Profile,error){
 scheme,rest,ok:=strings.Cut(raw,"://")
 if !ok || rest=="" {return Profile{},errors.New("invalid profile URI")}
 scheme=strings.ToLower(scheme)
 sum:=sha256.Sum256([]byte(raw))
 p:=Profile{ID:hex.EncodeToString(sum[:]),Protocol:scheme,Raw:raw,Status:"unvalidated"}
 switch scheme {
 case "vmess":
  b,err:=decode(strings.SplitN(rest,"#",2)[0])
  if err!=nil{return Profile{},errors.New("invalid VMess payload")}
  var m struct{ Host string `json:"add"`; Port json.RawMessage `json:"port"`; Network string `json:"net"`; TLS string `json:"tls"`; Cipher string `json:"scy"` }
  if json.Unmarshal(b,&m)!=nil{return Profile{},errors.New("invalid VMess JSON")}
  p.Host=m.Host;p.Port,_=strconv.Atoi(strings.Trim(string(m.Port),"\""));p.Transport=m.Network;p.Security=m.TLS;p.Encryption=m.Cipher
 case "vless","trojan","hysteria2","hy2","tuic","wireguard","ss","shadowsocks","socks","socks5","http","https","anytls":
  u,err:=url.Parse(raw)
  if err!=nil{return Profile{},errors.New("invalid profile URI")}
  if scheme=="ss" || scheme=="shadowsocks" {p.Protocol="shadowsocks";p.Status="format-validation-required";return p,nil}
  p.Host=u.Hostname();p.Port,_=strconv.Atoi(u.Port())
  q,err:=url.ParseQuery(u.RawQuery)
  if err!=nil{return Profile{},errors.New("invalid profile parameters")}
  for _,key:=range []string{"type","security","encryption","flow"} {if len(q[key])>1{return Profile{},errors.New("ambiguous profile parameters")}}
  p.Transport=q.Get("type");p.Security=q.Get("security");p.Encryption=q.Get("encryption")
  if scheme=="hy2"{p.Protocol="hysteria2"}
  if scheme=="vless" && (u.User==nil || u.User.Username()==""){return Profile{},errors.New("missing VLESS credentials")}
 default:
  p.Status="unknown-protocol"
  return p,nil
 }
 if p.Host=="" || p.Port<1 || p.Port>65535 {p.Status="endpoint-validation-required"}
 return p,nil
}
