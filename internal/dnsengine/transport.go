package dnsengine

import (
 "bytes"
 "context"
 "crypto/tls"
 "encoding/binary"
 "errors"
 "io"
 "mime"
 "net"
 "net/http"
 "net/netip"
 "net/url"
 "strconv"
 "strings"
 "time"
)

// TunnelDial must use the already active tunnel, including for literal IPs.
// It must never fall back to a direct connection. UDP returns a connected
// datagram-preserving net.Conn. Runtime wiring must prove these properties.
type TunnelDial func(context.Context,string,string)(net.Conn,error)

type Endpoint struct {
 Transport Transport
 IP netip.Addr
 Port uint16
 ServerName string
 Path string
}

type Client struct {
 Dial TunnelDial
 Timeout time.Duration
 AllowPlain bool
}

func (c Client) Exchange(ctx context.Context,e Endpoint,query []byte)([]byte,error){
 if c.Dial==nil||c.Timeout<=0||!e.IP.IsValid()||e.IP.Zone()!=""||e.IP.IsUnspecified()||e.IP.IsMulticast()||e.Port==0||len(query)<12||len(query)>65535||query[2]&128!=0{return nil,errors.New("invalid DNS exchange")}
 if (e.Transport==TCP||e.Transport==UDP)&&!c.AllowPlain{return nil,errors.New("plain DNS disabled")}
 ctx,cancel:=context.WithTimeout(ctx,c.Timeout)
 defer cancel()
 address:=net.JoinHostPort(e.IP.String(),strconv.Itoa(int(e.Port)))
 var response []byte
 var err error
 switch e.Transport {
 case DoH:
  response,err=c.https(ctx,e,address,query)
 case DoT,TCP,UDP:
  response,err=c.stream(ctx,e,address,query)
 default:return nil,errors.New("unsupported DNS transport")
 }
 if err!=nil{return nil,err}
 if len(response)<12||!bytes.Equal(query[:2],response[:2])||response[2]&128==0||response[2]&120!=query[2]&120{return nil,errors.New("DNS response mismatch")}
 if response[2]&2!=0{return nil,errors.New("truncated DNS response")}
 // Full question/record validation and DNSSEC are separate integrity gates.
 return response,nil
}

func validName(s string)bool{
 if len(s)==0||len(s)>253||net.ParseIP(s)!=nil{return false}
 for _,part:=range strings.Split(s,"."){
  if len(part)==0||len(part)>63||part[0]=='-'||part[len(part)-1]=='-'{return false}
  for _,ch:=range part{if !(ch>='a'&&ch<='z'||ch>='A'&&ch<='Z'||ch>='0'&&ch<='9'||ch=='-'){return false}}
 }
 return true
}

func(c Client) stream(ctx context.Context,e Endpoint,address string,q []byte)([]byte,error){
 network:="tcp"
 if e.Transport==UDP{network="udp"}
 if e.Transport==DoT&&!validName(e.ServerName){return nil,errors.New("TLS identity required")}
 conn,err:=c.Dial(ctx,network,address)
 if err!=nil{return nil,errors.New("tunnel dial failed")}
 if conn==nil{return nil,errors.New("missing tunnel connection")}
 defer conn.Close()
 stop:=context.AfterFunc(ctx,func(){conn.Close()})
 defer stop()
 deadline,_:=ctx.Deadline()
 if err=conn.SetDeadline(deadline);err!=nil{return nil,err}
 if e.Transport==UDP{
  n,err:=conn.Write(q)
  if err!=nil||n!=len(q){return nil,errors.New("UDP write failed")}
  b:=make([]byte,65536)
  n,err=conn.Read(b)
  if err!=nil||n>65535{return nil,errors.New("UDP read failed")}
  return b[:n],nil
 }
 var stream net.Conn=conn
 if e.Transport==DoT{
  secure:=tls.Client(conn,&tls.Config{ServerName:e.ServerName,MinVersion:tls.VersionTLS12})
  if err=secure.HandshakeContext(ctx);err!=nil{return nil,errors.New("DNS TLS handshake failed")}
  stream=secure
 }
 frame:=make([]byte,2+len(q))
 binary.BigEndian.PutUint16(frame,uint16(len(q)))
 copy(frame[2:],q)
 for len(frame)>0{
  n,err:=stream.Write(frame)
  if err!=nil||n<=0{return nil,errors.New("DNS stream write failed")}
  frame=frame[n:]
 }
 var size [2]byte
 if _,err=io.ReadFull(stream,size[:]);err!=nil{return nil,err}
 n:=int(binary.BigEndian.Uint16(size[:]))
 if n<12{return nil,errors.New("invalid DNS frame")}
 b:=make([]byte,n)
 _,err=io.ReadFull(stream,b)
 return b,err
}

func(c Client) https(ctx context.Context,e Endpoint,address string,q []byte)([]byte,error){
 if !validName(e.ServerName)||!strings.HasPrefix(e.Path,"/")||strings.HasPrefix(e.Path,"//")||strings.ContainsAny(e.Path,"?#"){return nil,errors.New("invalid DoH endpoint")}
 authority:=net.JoinHostPort(e.ServerName,strconv.Itoa(int(e.Port)))
 u:=url.URL{Scheme:"https",Host:authority,Path:e.Path}
 tr:=&http.Transport{
  Proxy:nil,DisableKeepAlives:true,DisableCompression:true,
  TLSClientConfig:&tls.Config{ServerName:e.ServerName,MinVersion:tls.VersionTLS12},
  DialContext:func(ctx context.Context,network,host string)(net.Conn,error){
   if network!="tcp"||host!=authority{return nil,errors.New("unexpected DoH dial")}
   conn,err:=c.Dial(ctx,"tcp",address)
   if err==nil&&conn==nil{return nil,errors.New("missing tunnel connection")}
   return conn,err
  },
 }
 defer tr.CloseIdleConnections()
 client:=&http.Client{Transport:tr,CheckRedirect:func(*http.Request,[]*http.Request)error{return errors.New("DNS redirect blocked")}}
 req,err:=http.NewRequestWithContext(ctx,http.MethodPost,u.String(),bytes.NewReader(q))
 if err!=nil{return nil,err}
 req.Header.Set("Content-Type","application/dns-message")
 req.Header.Set("Accept","application/dns-message")
 resp,err:=client.Do(req)
 if err!=nil{return nil,errors.New("DoH request failed")}
 defer resp.Body.Close()
 typ,_,err:=mime.ParseMediaType(resp.Header.Get("Content-Type"))
 if err!=nil||resp.StatusCode!=200||typ!="application/dns-message"{return nil,errors.New("invalid DoH response")}
 b,err:=io.ReadAll(io.LimitReader(resp.Body,65536))
 if err!=nil||len(b)>65535{return nil,errors.New("invalid DoH response size")}
 return b,nil
}
