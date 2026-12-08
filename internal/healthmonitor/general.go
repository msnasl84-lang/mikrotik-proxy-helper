package healthmonitor

import (
 "bytes"
 "context"
 "crypto/tls"
 "crypto/x509"
 "errors"
 "io"
 "net"
 "net/http"
 "net/netip"
 "net/url"
 "strconv"
 "strings"
 "time"
 cp "github.com/OWNER/mikrotik-proxy-helper/internal/controlplane"
)

type HTTPSProbe struct {
 ID string
 Address netip.AddrPort
 Host, Path string
 Status int
 Body []byte
}
type GeneralConfig struct {
 Timeout, PerProbeTimeout time.Duration
 MinimumSuccesses int
 Probes []HTTPSProbe
}
type GeneralProber struct {
 cfg GeneralConfig
 dial ScopedDial
 roots *x509.CertPool
}
func NewGeneralProber(c GeneralConfig,dial ScopedDial,roots *x509.CertPool)(*GeneralProber,error){
 if c.Timeout<=0||c.PerProbeTimeout<=0||c.PerProbeTimeout>c.Timeout||dial==nil||len(c.Probes)<2||len(c.Probes)>8||c.MinimumSuccesses<1||c.MinimumSuccesses>len(c.Probes){return nil,errors.New("invalid general probe policy")}
 ids:=map[string]bool{}
 hosts:=map[string]bool{}
 ips:=map[netip.Addr]bool{}
 probes:=make([]HTTPSProbe,len(c.Probes))
 for i,p:=range c.Probes{
  p.Host=strings.ToLower(p.Host)
  ip:=p.Address.Addr()
  if p.ID==""||ids[p.ID]||hosts[p.Host]||ips[ip.Unmap()]||!validProbeHost(p.Host)||!p.Address.IsValid()||p.Address.Port()==0||ip.Zone()!=""||!ip.IsGlobalUnicast()||ip.IsPrivate()||!strings.HasPrefix(p.Path,"/")||strings.HasPrefix(p.Path,"//")||strings.ContainsAny(p.Path,"?#")||p.Status<200||p.Status>299||len(p.Body)>4096||(p.Status==204&&len(p.Body)!=0)||(p.Status!=204&&len(p.Body)==0){return nil,errors.New("invalid or duplicate HTTPS probe")}
  ids[p.ID]=true;hosts[p.Host]=true;ips[ip.Unmap()]=true
  p.Body=append([]byte(nil),p.Body...);probes[i]=p
 }
 c.Probes=probes
 if roots!=nil{roots=roots.Clone()}
 return &GeneralProber{c,dial,roots},nil
}
func validProbeHost(s string)bool{
 if len(s)==0||len(s)>253||net.ParseIP(s)!=nil{return false}
 for _,part:=range strings.Split(s,"."){
  if len(part)==0||len(part)>63||part[0]=='-'||part[len(part)-1]=='-'{return false}
  for _,ch:=range part{if !(ch>='a'&&ch<='z'||ch>='0'&&ch<='9'||ch=='-'){return false}}
 }
 return true
}
type GeneralResult struct{
 Observation Observation
 Passed,Failed,Unknown int
}
func(p *GeneralProber) Measure(parent context.Context,target cp.Target,generation uint64)(GeneralResult,error){
 start:=time.Now()
 r:=GeneralResult{Observation:Observation{Target:target,Generation:generation,Kind:General,State:cp.Unknown}}
 if generation==0||target.Core==""||target.ProfileID==""||target.WAN==""{return r,errors.New("invalid probe scope")}
 ctx,cancel:=context.WithTimeout(parent,p.cfg.Timeout)
 defer cancel()
 for _,probe:=range p.cfg.Probes{
  if ctx.Err()!=nil{r.Unknown++;continue}
  attempt,stop:=context.WithTimeout(ctx,p.cfg.PerProbeTimeout)
  err:=p.exchange(attempt,target,generation,probe)
  stop()
  switch{
  case ctx.Err()!=nil||errors.Is(err,ErrPathUnverified):r.Unknown++
  case err!=nil:r.Failed++
  default:r.Passed++
  }
 }
 r.Observation.ObservedAt=time.Now();r.Observation.Latency=r.Observation.ObservedAt.Sub(start)
 if parent.Err()!=nil{return r,parent.Err()}
 if ctx.Err()!=nil{return r,nil}
 if r.Passed>=p.cfg.MinimumSuccesses{r.Observation.State=cp.Pass}else if r.Passed+r.Unknown<p.cfg.MinimumSuccesses{r.Observation.State=cp.Fail}
 return r,nil
}
func(p *GeneralProber) exchange(ctx context.Context,target cp.Target,generation uint64,probe HTTPSProbe)error{
 authority:=net.JoinHostPort(probe.Host,strconv.Itoa(int(probe.Address.Port())))
 u:=url.URL{Scheme:"https",Host:authority,Path:probe.Path}
 tr:=&http.Transport{
  Proxy:nil,DisableKeepAlives:true,DisableCompression:true,
  TLSClientConfig:&tls.Config{ServerName:probe.Host,MinVersion:tls.VersionTLS12,RootCAs:p.roots},
  MaxResponseHeaderBytes:16384,
  DialContext:func(ctx context.Context,network,address string)(net.Conn,error){
   if network!="tcp"||address!=authority{return nil,ErrPathUnverified}
   conn,err:=p.dial(ctx,target,generation,"tcp",probe.Address.String())
   if err!=nil&&conn!=nil{conn.Close();conn=nil}
   if err==nil&&conn==nil{return nil,ErrPathUnverified}
   return conn,err
  },
 }
 defer tr.CloseIdleConnections()
 client:=&http.Client{Transport:tr,CheckRedirect:func(*http.Request,[]*http.Request)error{return errors.New("probe redirect rejected")}}
 req,err:=http.NewRequestWithContext(ctx,http.MethodGet,u.String(),nil)
 if err!=nil{return err}
 req.Header.Set("Cache-Control","no-cache, no-store")
 resp,err:=client.Do(req)
 if err!=nil{return err}
 defer resp.Body.Close()
 if resp.StatusCode!=probe.Status{return errors.New("unexpected probe status")}
 b,err:=io.ReadAll(io.LimitReader(resp.Body,4097))
 if err!=nil||!bytes.Equal(b,probe.Body){return errors.New("unexpected probe content")}
 return nil
}
