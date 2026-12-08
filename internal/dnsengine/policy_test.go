package dnsengine

import (
 "testing"
 "time"
 cp "github.com/OWNER/mikrotik-proxy-helper/internal/controlplane"
)

func TestDNSSelection(t *testing.T){
 now:=time.Now()
 target:=cp.Target{Core:cp.Xray,ProfileID:"a",WAN:"wan"}
 resolvers:=[]Resolver{{"udp",UDP,Tunnel},{"doh",DoH,Tunnel},{"tcp",TCP,Tunnel}}
 makeEvidence:=func(id string)Evidence{return Evidence{id,target,1,now,cp.Pass,cp.Pass,cp.Pass,cp.Pass}}
 for _,tc:=range []struct{name string; plain bool; mutate func([]Evidence); want string}{
 {"encrypted default",false,func([]Evidence){},"doh"},
 {"UDP failure",true,func(e []Evidence){e[0].Reachability=cp.Fail},"doh"},
 {"TCP fallback opt in",true,func(e []Evidence){e[0].Reachability=cp.Fail;e[1].Reachability=cp.Fail},"tcp"},
 {"no plaintext downgrade",false,func(e []Evidence){e[1].Reachability=cp.Fail},""},
 {"TLS not authenticated",false,func(e []Evidence){e[1].Authenticated=cp.Unknown},""},
 {"integrity failure",false,func(e []Evidence){e[1].Integrity=cp.Fail},""},
 {"path unverified",false,func(e []Evidence){e[1].TunnelPath=cp.Unknown},""},
 {"old generation",false,func(e []Evidence){e[1].Generation=2},""},
 {"wrong WAN",false,func(e []Evidence){e[1].Target.WAN="other"},""},
 {"stale",false,func(e []Evidence){e[1].ObservedAt=now.Add(-time.Hour)},""},
 {"future",false,func(e []Evidence){e[1].ObservedAt=now.Add(time.Second)},""},
 }{t.Run(tc.name,func(t *testing.T){
  e:=[]Evidence{makeEvidence("udp"),makeEvidence("doh"),makeEvidence("tcp")}
  tc.mutate(e)
  got,err:=(Policy{time.Minute,tc.plain}).Select(resolvers,e,target,1,now)
  if (err!=nil)!=(tc.want=="")||got.ID!=tc.want{t.Fatalf("got %q err %v",got.ID,err)}
 })}
 e:=makeEvidence("doh")
 p:=Policy{MaxAge:time.Minute}
 if _,err:=p.Select([]Resolver{{"doh",DoH,"direct"}},[]Evidence{e},target,1,now);err==nil{t.Fatal("direct fallback accepted")}
 if _,err:=p.Select(resolvers,[]Evidence{e,e},target,1,now);err==nil{t.Fatal("duplicate evidence accepted")}
}
