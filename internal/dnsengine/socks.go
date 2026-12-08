package dnsengine

import (
 "encoding/binary"
 "errors"
 "io"
 "net"
 "net/netip"
)

func writeAll(w io.Writer,b []byte)error{
 for len(b)>0{
  n,err:=w.Write(b)
  if err!=nil{return err}
  if n<=0||n>len(b){return io.ErrShortWrite}
  b=b[n:]
 }
 return nil
}

// No-auth SOCKS5 CONNECT, for a trusted private proxy only. Literal destination
// addresses prevent implicit local hostname resolution.
func socksConnect(c net.Conn,dest netip.AddrPort)error{
 if err:=writeAll(c,[]byte{5,1,0});err!=nil{return err}
 var reply [4]byte
 if _,err:=io.ReadFull(c,reply[:2]);err!=nil{return err}
 if reply[0]!=5||reply[1]!=0{return errors.New("SOCKS authentication rejected")}
 req:=[]byte{5,1,0}
 ip:=dest.Addr().Unmap()
 if ip.Is4(){a:=ip.As4();req=append(req,1);req=append(req,a[:]...)}else{a:=ip.As16();req=append(req,4);req=append(req,a[:]...)}
 req=binary.BigEndian.AppendUint16(req,dest.Port())
 if err:=writeAll(c,req);err!=nil{return err}
 if _,err:=io.ReadFull(c,reply[:]);err!=nil{return err}
 if reply[0]!=5||reply[1]!=0||reply[2]!=0{return errors.New("SOCKS CONNECT rejected")}
 n:=0
 switch reply[3]{
 case 1:n=4
 case 4:n=16
 case 3:
  var l [1]byte
  if _,err:=io.ReadFull(c,l[:]);err!=nil{return err}
  if l[0]==0{return errors.New("invalid SOCKS reply")}
  n=int(l[0])
 default:return errors.New("invalid SOCKS address type")
 }
 _,err:=io.CopyN(io.Discard,c,int64(n+2))
 return err
}
