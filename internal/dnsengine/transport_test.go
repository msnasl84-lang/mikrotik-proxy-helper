package dnsengine

import (
 "context"
 "encoding/binary"
 "io"
 "net"
 "net/netip"
 "testing"
 "time"
)

func TestTCPExchange(t *testing.T){
 q:=[]byte{1,2,1,0,0,0,0,0,0,0,0,0}
 for _,bad:=range []bool{false,true}{
 c:=Client{Timeout:time.Second,AllowPlain:true,Dial:func(_ context.Context,network,address string)(net.Conn,error){
  if network!="tcp"||address!="192.0.2.1:53"{t.Error("unexpected destination")}
  a,b:=net.Pipe()
  go func(){
   defer b.Close()
   var size [2]byte
   if _,err:=io.ReadFull(b,size[:]);err!=nil{return}
   p:=make([]byte,binary.BigEndian.Uint16(size[:]))
   if _,err:=io.ReadFull(b,p);err!=nil{return}
   p[2]|=128
   if bad{p[0]++}
   b.Write(append(size[:],p...))
  }()
  return a,nil
 }}
 r,err:=c.Exchange(context.Background(),Endpoint{Transport:TCP,IP:netip.MustParseAddr("192.0.2.1"),Port:53},q)
 if bad {if err==nil{t.Fatal("mismatched response accepted")}}else if err!=nil||len(r)!=12{t.Fatal("TCP exchange failed",err)}
 }
}

func TestNoImplicitDNSDial(t *testing.T){
 q:=make([]byte,12)
 calls:=0
 c:=Client{Timeout:time.Second,Dial:func(context.Context,string,string)(net.Conn,error){calls++;return nil,nil}}
 for _,e:=range []Endpoint{
 {Transport:TCP,IP:netip.MustParseAddr("192.0.2.1"),Port:53},
 {Transport:DoT,IP:netip.MustParseAddr("192.0.2.1"),Port:853},
 {Transport:DoH,IP:netip.MustParseAddr("192.0.2.1"),Port:443,ServerName:"example.invalid",Path:"//bad"},
 {Transport:DoH,Port:443,ServerName:"example.invalid",Path:"/dns-query"},
 }{if _,err:=c.Exchange(context.Background(),e,q);err==nil{t.Fatal("invalid endpoint accepted")}}
 if calls!=0{t.Fatal("invalid configuration dialed")}
}
