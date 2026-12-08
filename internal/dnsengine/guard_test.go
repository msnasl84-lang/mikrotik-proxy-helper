package dnsengine

import (
 "context"
 "io"
 "net"
 "net/netip"
 "testing"
 "time"

 cp "github.com/OWNER/mikrotik-proxy-helper/internal/controlplane"
)

func TestGuard(t *testing.T){
 listener,err:=net.Listen("tcp","127.0.0.1:0")
 if err!=nil{t.Fatal(err)}
 defer listener.Close()
 proxy:=netip.MustParseAddrPort(listener.Addr().String())
 dest:=netip.MustParseAddrPort("192.0.2.1:53")
 g,err:=NewGuard(proxy,[]netip.AddrPort{dest})
 if err!=nil{t.Fatal(err)}
 defer g.Block()
 target:=cp.Target{Core:cp.Xray,ProfileID:"a",WAN:"wan"}
 dial:=g.Dialer(target,1)
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second)
 defer cancel()
 if _,err=dial(ctx,"tcp",dest.String());err==nil{t.Fatal("initially open")}
 if err=g.Enable(target,1);err!=nil{t.Fatal(err)}
 for _,a:=range []string{"example.invalid:53","192.0.2.2:53"}{
  if _,err=dial(ctx,"tcp",a);err==nil{t.Fatal("unauthorized destination")}
 }
 if _,err=dial(ctx,"udp",dest.String());err==nil{t.Fatal("UDP bypass")}
 done:=make(chan error,1)
 go func(){
  c,err:=listener.Accept();if err!=nil{done<-err;return}
  defer c.Close()
  c.SetDeadline(time.Now().Add(3*time.Second))
  b:=make([]byte,3)
  if _,err=io.ReadFull(c,b);err!=nil{done<-err;return}
  if err=writeAll(c,[]byte{5,0});err!=nil{done<-err;return}
  req:=make([]byte,10)
  if _,err=io.ReadFull(c,req);err!=nil{done<-err;return}
  if req[0]!=5||req[1]!=1||req[3]!=1||req[4]!=192||req[7]!=1||req[9]!=53{done<-io.ErrUnexpectedEOF;return}
  if err=writeAll(c,[]byte{5,0,0,1,0,0,0,0,0,0});err!=nil{done<-err;return}
  _,err=c.Read(b)
  done<-err
 }()
 c,err:=dial(ctx,"tcp",dest.String());if err!=nil{t.Fatal(err)}
 defer c.Close()
 g.Block()
 c.SetReadDeadline(time.Now().Add(time.Second))
 if _,err=c.Read(make([]byte,1));err==nil{t.Fatal("connection not revoked")}
 if err=<-done;err!=io.EOF{t.Fatal("proxy did not see closure",err)}
 if err=g.Enable(target,1);err==nil{t.Fatal("generation reused")}
 if err=g.Enable(target,2);err!=nil{t.Fatal(err)}
 if _,err=dial(ctx,"tcp",dest.String());err==nil{t.Fatal("stale dialer accepted")}
}
