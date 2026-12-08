package healthmonitor

import (
 "context"
 "crypto/x509"
 "net"
 "net/http"
 "net/http/httptest"
 "net/netip"
 "testing"
 "time"
 cp "github.com/OWNER/mikrotik-proxy-helper/internal/controlplane"
)
func TestGeneralHTTPS(t *testing.T){
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  switch r.URL.Path{
  case "/ok":w.Write([]byte("verified"))
  case "/wrong":w.Write([]byte("captive portal"))
  case "/redirect":http.Redirect(w,r,"https://example.invalid/",302)
  default:w.WriteHeader(503)
  }
 }))
 defer server.Close()
 roots:=x509.NewCertPool();roots.AddCert(server.Certificate())
 target:=cp.Target{Core:cp.Xray,ProfileID:"a",WAN:"wan"}
 a:=netip.MustParseAddrPort("192.0.2.1:443")
 b:=netip.MustParseAddrPort("192.0.2.2:443")
 dial:=func(ctx context.Context,got cp.Target,gen uint64,network,address string)(net.Conn,error){
  if got!=target||gen!=1||network!="tcp"||(address!=a.String()&&address!=b.String()){t.Error("unexpected path");return nil,ErrPathUnverified}
  return (&net.Dialer{}).DialContext(ctx,"tcp",server.Listener.Addr().String())
 }
 for _,tc:=range []struct{name,path,host string;want cp.CheckState}{
 {"valid","/ok","example.com",cp.Pass},
 {"wrong content","/wrong","example.com",cp.Fail},
 {"redirect","/redirect","example.com",cp.Fail},
 {"bad TLS hostname","/ok","wrong.invalid",cp.Fail},
 }{t.Run(tc.name,func(t *testing.T){
  cfg:=GeneralConfig{5*time.Second,2*time.Second,2,[]HTTPSProbe{{"a",a,tc.host,tc.path,200,[]byte("verified")},{"b",b,"b.example.com","/ok",200,[]byte("verified")}}}
  p,err:=NewGeneralProber(cfg,dial,roots);if err!=nil{t.Fatal(err)}
  r,err:=p.Measure(context.Background(),target,1)
  if err!=nil||r.Observation.State!=tc.want{t.Fatal(r,err)}
 })}
 cfg:=GeneralConfig{5*time.Second,2*time.Second,2,[]HTTPSProbe{{"a",a,"example.com","/ok",200,[]byte("verified")},{"b",b,"b.example.com","/ok",200,[]byte("verified")}}}
 unknown:=func(context.Context,cp.Target,uint64,string,string)(net.Conn,error){return nil,ErrPathUnverified}
 p,err:=NewGeneralProber(cfg,unknown,roots);if err!=nil{t.Fatal(err)}
 r,err:=p.Measure(context.Background(),target,1)
 if err!=nil||r.Observation.State!=cp.Unknown||r.Unknown!=2{t.Fatal(r,err)}
}
