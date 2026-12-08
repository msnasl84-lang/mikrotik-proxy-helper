package healthmonitor

import (
 "context"
 "errors"
 "io"
 "net"
 "net/netip"
 "time"

 cp "github.com/OWNER/mikrotik-proxy-helper/internal/controlplane"
)

// ScopedDial must bind the socket to the requested target and generation.
// Underlay, local SOCKS and tunneled dialers are separate capabilities.
// No default dialer or direct fallback is supplied by this package.
type ScopedDial func(context.Context,cp.Target,uint64,string,string)(net.Conn,error)

type ProbeConfig struct {
 Timeout time.Duration
 Endpoint netip.AddrPort
 SOCKS netip.AddrPort
 TunnelTarget netip.AddrPort
}

type Prober struct{
 cfg ProbeConfig
 underlay,local,tunnel ScopedDial
}

func NewProber(c ProbeConfig,underlay,local,tunnel ScopedDial)(*Prober,error){
 valid:=func(a netip.AddrPort)bool{return a.IsValid()&&a.Port()!=0&&a.Addr().Zone()==""&&!a.Addr().IsUnspecified()&&!a.Addr().IsMulticast()}
 if c.Timeout<=0||!valid(c.Endpoint)||!valid(c.SOCKS)||!valid(c.TunnelTarget)||!(c.SOCKS.Addr().IsPrivate()||c.SOCKS.Addr().IsLoopback())||underlay==nil||local==nil||tunnel==nil{return nil,errors.New("invalid scoped probe configuration")}
 return &Prober{c,underlay,local,tunnel},nil
}

// Measure performs a TCP connection test or SOCKS5 greeting only.
// Endpoint PASS is TCP reachability, not provider protocol authentication.
// CoreReady PASS is SOCKS readiness, not proof of upstream connectivity.
// TunnelTCP PASS depends on the trusted tunneled dialer contract.
func(p *Prober) Measure(parent context.Context,target cp.Target,generation uint64,kind Kind)(Observation,error){
 o:=Observation{Target:target,Generation:generation,Kind:kind,State:cp.Unknown}
 if generation==0||target.Core==""||target.ProfileID==""||target.WAN==""{return o,errors.New("invalid probe scope")}
 var dial ScopedDial
 var addr netip.AddrPort
 switch kind{
 case Underlay:dial=p.underlay;addr=p.cfg.Endpoint
 case CoreReady:dial=p.local;addr=p.cfg.SOCKS
 case TunnelTCP:dial=p.tunnel;addr=p.cfg.TunnelTarget
 default:return o,errors.New("unsupported probe dimension")
 }
 start:=time.Now()
 ctx,cancel:=context.WithTimeout(parent,p.cfg.Timeout)
 defer cancel()
 conn,err:=dial(ctx,target,generation,"tcp",addr.String())
 if conn!=nil{
  defer conn.Close()
 }
 if err==nil&&conn!=nil{
  stop:=context.AfterFunc(ctx,func(){conn.Close()})
  defer stop()
  deadline,_:=ctx.Deadline()
  err=conn.SetDeadline(deadline)
  if err==nil&&kind==CoreReady{
   var reply [2]byte
   var n int
   n,err=conn.Write([]byte{5,1,0})
   if err==nil&&n!=3{err=io.ErrShortWrite}
   if err==nil{_,err=io.ReadFull(conn,reply[:])}
   if err==nil&&(reply[0]!=5||reply[1]!=0){err=errors.New("SOCKS greeting rejected")}
  }
 }else if err==nil{err=errors.New("missing probe connection")}
 o.ObservedAt=time.Now()
 o.Latency=o.ObservedAt.Sub(start)
 if parent.Err()!=nil{return o,parent.Err()}
 // Explicitly unverified routing must be reported using ErrPathUnverified.
 if errors.Is(err,ErrPathUnverified){return o,nil}
 if err!=nil||ctx.Err()!=nil{o.State=cp.Fail}else{o.State=cp.Pass}
 return o,nil
}

// A dialer must return this sentinel rather than a connectivity failure when
// path authorization or runtime generation is not established.
var ErrPathUnverified=errors.New("probe path unverified")
