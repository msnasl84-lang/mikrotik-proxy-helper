package dnsengine

import (
 "context"
 "errors"
 "net"
 "net/netip"
 "sync"
 "time"

 cp "github.com/OWNER/mikrotik-proxy-helper/internal/controlplane"
)

// Guard confines this DNS client to a configured literal SOCKS endpoint.
// It cannot enforce the proxy's upstream routing or other LAN applications.
type Guard struct {
 mu sync.Mutex
 target cp.Target
 generation uint64
 proxy netip.AddrPort
 allowed map[netip.AddrPort]bool
 active bool
 epoch context.Context
 cancel context.CancelFunc
}

func NewGuard(proxy netip.AddrPort, allowed []netip.AddrPort)(*Guard,error){
 ip:=proxy.Addr()
 if !proxy.IsValid()||proxy.Port()==0||ip.Zone()!=""||!(ip.IsLoopback()||ip.IsPrivate())||len(allowed)==0||len(allowed)>64{return nil,errors.New("invalid private proxy or resolver list")}
 g:=&Guard{proxy:proxy,allowed:make(map[netip.AddrPort]bool)}
 for _,a:=range allowed{
  if !a.IsValid()||a.Port()==0||a.Addr().Zone()!=""||!a.Addr().IsGlobalUnicast()||a.Addr().IsPrivate(){return nil,errors.New("invalid resolver destination")}
  g.allowed[a]=true
 }
 return g,nil
}

// Enable must follow independently verified runtime readiness. Generations
// must increase even after Block. Never enable while routing is transitioning.
func(g *Guard) Enable(t cp.Target,gen uint64)error{
 g.mu.Lock();defer g.mu.Unlock()
 if gen<=g.generation||t.Core==""||t.ProfileID==""||t.WAN==""{return errors.New("invalid runtime generation")}
 if g.cancel!=nil{g.cancel()}
 g.epoch,g.cancel=context.WithCancel(context.Background())
 g.target=t;g.generation=gen;g.active=true
 return nil
}

func(g *Guard) Block(){
 g.mu.Lock();defer g.mu.Unlock()
 g.active=false
 if g.cancel!=nil{g.cancel()}
}

// Dialer is bound to one target and generation. UDP is deliberately rejected
// until a verified SOCKS UDP association is implemented.
func(g *Guard) Dialer(t cp.Target,gen uint64) TunnelDial{
 return func(ctx context.Context,network,address string)(net.Conn,error){
  dest,err:=netip.ParseAddrPort(address)
  if err!=nil||network!="tcp"{return nil,errors.New("unsupported DNS destination or transport")}
  g.mu.Lock()
  if !g.active||g.target!=t||g.generation!=gen||!g.allowed[dest]{
   g.mu.Unlock();return nil,errors.New("DNS path blocked")
  }
  epoch:=g.epoch
  proxy:=g.proxy
  g.mu.Unlock()
  ctx,cancel:=context.WithTimeout(ctx,10*time.Second)
  defer cancel()
  stop:=context.AfterFunc(epoch,cancel)
  defer stop()
  if epoch.Err()!=nil{return nil,errors.New("DNS generation revoked")}
  conn,err:=(&net.Dialer{}).DialContext(ctx,"tcp",proxy.String())
  if err!=nil{return nil,errors.New("SOCKS unavailable")}
  abort:=context.AfterFunc(ctx,func(){conn.Close()})
  defer abort()
  deadline,_:=ctx.Deadline()
  if err=conn.SetDeadline(deadline);err!=nil{conn.Close();return nil,err}
  if err=socksConnect(conn,dest);err!=nil{conn.Close();return nil,err}
  if !abort()||ctx.Err()!=nil||epoch.Err()!=nil{conn.Close();return nil,errors.New("DNS connection revoked")}
  if err=conn.SetDeadline(time.Time{});err!=nil{conn.Close();return nil,err}
  wrapped:=&guardConn{Conn:conn}
  wrapped.stop=context.AfterFunc(epoch,func(){conn.Close()})
  if epoch.Err()!=nil{wrapped.Close();return nil,errors.New("DNS generation revoked")}
  return wrapped,nil
 }
}

type guardConn struct{
 net.Conn
 stop func()bool
}
func(c *guardConn) Close()error{c.stop();return c.Conn.Close()}
