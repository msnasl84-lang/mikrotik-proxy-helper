package healthmonitor

import (
 "context"
 "io"
 "net"
 "net/netip"
 "testing"
 "time"
 cp "github.com/OWNER/mikrotik-proxy-helper/internal/controlplane"
)

func TestScopedProbes(t *testing.T){
 target:=cp.Target{Core:cp.Xray,ProfileID:"a",WAN:"wan"}
 cfg:=ProbeConfig{time.Second,netip.MustParseAddrPort("192.0.2.1:443"),netip.MustParseAddrPort("127.0.0.1:1080"),netip.MustParseAddrPort("192.0.2.2:443")}
 calls:=0
 mk:=func(want netip.AddrPort,greeting bool)ScopedDial{
  return func(_ context.Context,got cp.Target,gen uint64,network,addr string)(net.Conn,error){
   calls++
   if got!=target||gen!=1||network!="tcp"||addr!=want.String(){t.Error("wrong scoped path")}
   a,b:=net.Pipe()
   go func(){defer b.Close();if greeting{var q [3]byte;if _,err:=io.ReadFull(b,q[:]);err==nil{b.Write([]byte{5,0})}}else{var q [1]byte;b.Read(q[:])}}()
   return a,nil
  }
 }
 p,err:=NewProber(cfg,mk(cfg.Endpoint,false),mk(cfg.SOCKS,true),mk(cfg.TunnelTarget,false))
 if err!=nil{t.Fatal(err)}
 for _,k:=range []Kind{Underlay,CoreReady,TunnelTCP}{
  o,err:=p.Measure(context.Background(),target,1,k)
  if err!=nil||o.State!=cp.Pass||o.Kind!=k||o.Target!=target||o.Generation!=1{t.Fatal(o,err)}
 }
 if _,err=p.Measure(context.Background(),target,1,Mining);err==nil||calls!=3{t.Fatal("unsupported probe dialed")}
}
func TestUnverifiedAndFailedProbe(t *testing.T){
 cfg:=ProbeConfig{time.Second,netip.MustParseAddrPort("192.0.2.1:443"),netip.MustParseAddrPort("127.0.0.1:1080"),netip.MustParseAddrPort("192.0.2.2:443")}
 unknown:=func(context.Context,cp.Target,uint64,string,string)(net.Conn,error){return nil,ErrPathUnverified}
 bad:=func(context.Context,cp.Target,uint64,string,string)(net.Conn,error){return nil,io.EOF}
 p,err:=NewProber(cfg,unknown,bad,bad);if err!=nil{t.Fatal(err)}
 target:=cp.Target{Core:cp.Xray,ProfileID:"a",WAN:"wan"}
 for _,tc:=range []struct{k Kind;want cp.CheckState}{{Underlay,cp.Unknown},{CoreReady,cp.Fail},{TunnelTCP,cp.Fail}}{
  o,err:=p.Measure(context.Background(),target,1,tc.k);if err!=nil||o.State!=tc.want{t.Fatal(o,err)}
 }
 ctx,cancel:=context.WithCancel(context.Background());cancel()
 if o,err:=p.Measure(ctx,target,1,CoreReady);err==nil||o.State!=cp.Unknown{t.Fatal("cancelled probe counted as failure")}
}
