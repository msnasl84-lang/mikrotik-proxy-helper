package dnsengine

import (
 "testing"
 "time"
 cp "github.com/OWNER/mikrotik-proxy-helper/internal/controlplane"
)

func TestResolverFailoverSticky(t *testing.T){
 f,err:=NewFailover(FailoverConfig{Policy:Policy{MaxAge:time.Minute},FailureThreshold:2,MinimumProbeInterval:time.Second})
 if err!=nil{t.Fatal(err)}
 target:=cp.Target{Core:cp.Xray,ProfileID:"a",WAN:"wan"}
 if err=f.Reset(target,1);err!=nil{t.Fatal(err)}
 rs:=[]Resolver{{"first",DoH,Tunnel},{"second",DoT,Tunnel},{"udp",UDP,Tunnel}}
 now:=time.Now()
 obs:=func(at time.Time,first,second cp.CheckState)[]Evidence{
  return []Evidence{{"first",target,1,at,first,cp.Pass,cp.Pass,cp.Pass},{"second",target,1,at,second,cp.Pass,cp.Pass,cp.Pass}}
 }
 check:=func(at time.Time,e []Evidence,d Decision,id string){
  t.Helper();r:=f.Evaluate(target,1,rs,e,at)
  if r.Decision!=d||r.Resolver.ID!=id{t.Fatalf("got %+v want %s %s",r,d,id)}
 }
 check(now,obs(now,cp.Pass,cp.Pass),Switch,"first")
 at:=now.Add(time.Second)
 e:=obs(at,cp.Fail,cp.Pass)
 check(at,e,Await,"")
 check(at,e,Await,"")
 at=at.Add(time.Second)
 check(at,obs(at,cp.Fail,cp.Pass),Switch,"second")
 at=at.Add(time.Second)
 check(at,obs(at,cp.Pass,cp.Pass),Hold,"second")
 e=obs(at,cp.Pass,cp.Pass);e[1].Integrity=cp.Fail
 check(at,e,Switch,"first")
 e[0].TunnelPath=cp.Fail
 check(at,e,BlockDNS,"")
 if err=f.Reset(target,2);err!=nil{t.Fatal(err)}
 if r:=f.Evaluate(target,1,rs,e,at);r.Decision!=BlockDNS{t.Fatal("old generation accepted")}
 if r:=f.Evaluate(target,2,rs,e,at);r.Decision!=BlockDNS{t.Fatal("old evidence accepted")}
}
func TestResolverFailoverNoUDPOrDirect(t *testing.T){
 f,_:=NewFailover(FailoverConfig{Policy:Policy{MaxAge:time.Minute,AllowPlainTunnelDNS:true},FailureThreshold:1,MinimumProbeInterval:time.Second})
 target:=cp.Target{Core:cp.Xray,ProfileID:"a",WAN:"wan"}
 f.Reset(target,1)
 now:=time.Now()
 rs:=[]Resolver{{"udp",UDP,Tunnel},{"direct",DoH,"direct"}}
 es:=[]Evidence{{"udp",target,1,now,cp.Pass,cp.Pass,cp.Pass,cp.Pass},{"direct",target,1,now,cp.Pass,cp.Pass,cp.Pass,cp.Pass}}
 if r:=f.Evaluate(target,1,rs,es,now);r.Decision!=BlockDNS{t.Fatal("unsafe fallback")}
}
