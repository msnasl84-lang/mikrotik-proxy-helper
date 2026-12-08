package subscriptionstore

import (
 "errors"
 "net/url"
 "strconv"
 "strings"
 "unicode"
)

// ValidateURL checks syntax only. It does not resolve or contact the host,
// establish reachability, or authorize a URL for network fetching.
func ValidateURL(raw string) error {
 invalid := errors.New("invalid subscription URL")
 if len(raw)==0 || len(raw)>4096 || strings.IndexFunc(raw,func(r rune) bool { return unicode.IsSpace(r)||unicode.IsControl(r) })>=0 {
  return invalid
 }
 u,err:=url.Parse(raw)
 if err!=nil || u==nil || (u.Scheme!="https" && u.Scheme!="http") || u.Opaque!="" || u.Hostname()=="" || u.User!=nil || u.Fragment!="" {
  return invalid
 }
 if strings.HasSuffix(u.Host,":") { return invalid }
 if p:=u.Port();p!="" {
  n,err:=strconv.Atoi(p)
  if err!=nil||n<1||n>65535 { return invalid }
 }
 return nil
}
