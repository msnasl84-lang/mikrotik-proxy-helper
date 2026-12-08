package dnsengine

import (
 "context"
 "encoding/binary"
 "io"
 "net"
 "net/netip"
 "testing"
 "time"
 cp "github.com/OWNER/mikrotik-proxy-helper/internal/controlplane"
)

// Local synthetic SOCKS server; no provider or external DNS traffic.
func TestIntegratedDNSLifecycle(t *testing.T){
 l,err:=net.Listen("tcp","127.0.0.1:0")
 if err!=nil{t.Fatal(err)}
 defer l.Close()
 dest:=netip.MustParseAddrPort("192.0.2.1:53")
 g,err:=NewGuard(netip.MustParseAddrPort(l.Addr().String()),[]netip.AddrPort{dest})
 if err!=nil{t.Fatal(err)}
 defer g.Block()
 gate,_:=NewRouterGate(time.Minute)
 cache,_:=NewCache(16,time.Minute)
 f,_:=NewFailover(FailoverConfig{Policy:Policy{MaxAge:time.Minute,AllowPlainTunnelDNS:true},FailureThreshold:2,MinimumProbeInterval:time.Second})
 target:=cp.Target{Core:cp.Xray,ProfileID:"a",WAN:"wan"}
 now:=time.Now()
 s:=RouterSnapshot{Version:1,Generation:1,Sequence:1,ObservedAt:now,Mode:"vpn",MiningMode:"direct",Target:target,TunnelReady:cp.Pass,KillSwitchVerified:cp.Pass,LAN1Path:cp.Pass,LAN2Path:cp.Pass}
 if err=gate.Update(s,now);err!=nil{t.Fatal(err)}
 if gate.Path(LAN1,target,1,now)!=Tunneled||gate.Path(LAN2,target,1,now)!=Direct{t.Fatal("path classification")}
 if err=g.Enable(target,1);err!=nil{t.Fatal(err)}
 if err=f.Reset(target,1);err!=nil{t.Fatal(err)}
 rs:=[]Resolver{{"primary",TCP,Tunnel},{"backup",TCP,Tunnel}}
 es:=[]Evidence{{"primary",target,1,now,cp.Pass,cp.Pass,cp.Pass,cp.Unknown},{"backup",target,1,now,cp.Pass,cp.Pass,cp.Pass,cp.Unknown}}
 if r:=f.Evaluate(target,1,rs,es,now);r.Decision!=Switch||r.Resolver.ID!="primary"{t.Fatal(r)}
 done:=make(chan error,1)
 go func(){
  c,err:=l.Accept();if err!=nil{done<-err;return}
  defer c.Close()
  c.SetDeadline(time.Now().Add(5*time.Second))
  b:=make([]byte,3)
  if _,err=io.ReadFull(c,b);err!=nil{done<-err;return}
  if err=writeAll(c,[]byte{5,0});err!=nil{done<-err;return}
  req:=make([]byte,10)
  if _,err=io.ReadFull(c,req);err!=nil{done<-err;return}
  if req[1]!=1||req[3]!=1||req[4]!=192||req[7]!=1||req[9]!=53{done<-io.ErrUnexpectedEOF;return}
  if err=writeAll(c,[]byte{5,0,0,1,0,0,0,0,0,0});err!=nil{done<-err;return}
  var sz [2]byte
  if _,err=io.ReadFull(c,sz[:]);err!=nil{done<-err;return}
  q:=make([]byte,binary.BigEndian.Uint16(sz[:]))
  if _,err=io.ReadFull(c,q);err!=nil{done<-err;return}
  q[2]=129;q[3]=128;q[7]=1
  q=append(q,192,12,0,1,0,1,0,0,0,60,0,4,192,0,2,2)
  frame:=binary.BigEndian.AppendUint16(nil,uint16(len(q)))
  done<-writeAll(c,append(frame,q...))
 }()
 client:=Client{Dial:g.Dialer(target,1),Timeout:5*time.Second,AllowPlain:true}
 q:=testQuestion()
 endpoint:=Endpoint{Transport:TCP,IP:dest.Addr(),Port:dest.Port()}
 response,err:=client.Exchange(context.Background(),endpoint,q)
 if err!=nil{t.Fatal(err)}
 if err=<-done;err!=nil{t.Fatal(err)}
 scope:=CacheScope{target,1,"primary"}
 // Synthetic fixture asserts trusted evidence; not a real integrity probe.
 if err=cache.Store(scope,q,response,true,now);err!=nil{t.Fatal(err)}
 if _,ok:=cache.Get(scope,q,now);!ok{t.Fatal("cache miss")}
 es[0].Reachability=cp.Fail;es[0].ObservedAt=now.Add(time.Second)
 if r:=f.Evaluate(target,1,rs,es,now.Add(time.Second));r.Decision!=Await{t.Fatal(r)}
 es[0].ObservedAt=now.Add(2*time.Second)
 if r:=f.Evaluate(target,1,rs,es,now.Add(2*time.Second));r.Decision!=Switch||r.Resolver.ID!="backup"{t.Fatal(r)}
 // Coordinator sequence is exercised manually, not wired in production.
 gate.Block();g.Block();cache.Invalidate()
 if gate.Path(LAN1,target,1,now)!=Denied{t.Fatal("gate open")}
 if _,ok:=cache.Get(scope,q,now);ok{t.Fatal("cache retained")}
 if _,err=client.Exchange(context.Background(),endpoint,q);err==nil{t.Fatal("old client still usable")}
 next:=target;next.WAN="other"
 s.Generation=2;s.Sequence=1;s.Target=next;s.ObservedAt=now.Add(3*time.Second)
 if err=gate.Update(s,s.ObservedAt);err!=nil{t.Fatal(err)}
 if err=f.Reset(next,2);err!=nil{t.Fatal(err)}
 if err=g.Enable(next,2);err!=nil{t.Fatal(err)}
 if r:=f.Evaluate(next,2,rs,es,s.ObservedAt);r.Decision!=BlockDNS{t.Fatal("stale evidence accepted")}
 if _,err=client.Exchange(context.Background(),endpoint,q);err==nil{t.Fatal("old generation dialed")}
}
