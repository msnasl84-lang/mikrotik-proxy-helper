package dnsengine

import (
 "context"
 "encoding/binary"
 "net/netip"
 "testing"
 "time"
 cp "github.com/OWNER/mikrotik-proxy-helper/internal/controlplane"
)

func TestBootstrapScope(t *testing.T){
 s:=BootstrapScope{"node.example","wan","a"}
 calls:=0
 b,err:=NewBootstrap([]BootstrapScope{s},func(context.Context,BootstrapScope)(BootstrapAnswer,error){
  calls++
  return BootstrapAnswer{[]netip.Addr{netip.MustParseAddr("192.0.2.1")},time.Minute,true},nil
 },time.Minute,time.Second)
 if err!=nil{t.Fatal(err)}
 ctx:=context.Background()
 a,err:=b.Resolve(ctx,s);if err!=nil||len(a)!=1{t.Fatal("resolve",err)}
 a[0]=netip.Addr{}
 if a,err=b.Resolve(ctx,s);err!=nil||!a[0].IsValid()||calls!=1{t.Fatal("cache alias or miss")}
 other:=s;other.WAN="other"
 if _,err=b.Resolve(ctx,other);err==nil||calls!=1{t.Fatal("unauthorized WAN")}
 b.Invalidate()
 if _,err=b.Resolve(ctx,s);err!=nil||calls!=2{t.Fatal("invalidate")}
}
func TestCacheTTLAndScope(t *testing.T){
 c,err:=NewCache(1,30*time.Second);if err!=nil{t.Fatal(err)}
 s:=CacheScope{cp.Target{Core:cp.Xray,ProfileID:"a",WAN:"wan"},1,"resolver"}
 q:=testQuestion()
 r:=append([]byte(nil),q...)
 r[2]=129;r[3]=128;r[7]=1
 r=append(r,192,12,0,1,0,1,0,0,0,60,0,4,192,0,2,1)
 now:=time.Now()
 if c.Store(s,q,r,false,now)==nil{t.Fatal("unverified cached")}
 if err=c.Store(s,q,r,true,now);err!=nil{t.Fatal(err)}
 q[0]=42
 hit,ok:=c.Get(s,q,now.Add(10*time.Second))
 if !ok||hit[0]!=42||binary.BigEndian.Uint32(hit[len(q)+6:len(q)+10])!=20{t.Fatal("ID or TTL incorrect")}
 hit[0]=0
 if v,ok:=c.Get(s,q,now);!ok||v[0]!=42{t.Fatal("cache alias")}
 other:=s;other.Generation++
 if _,ok=c.Get(other,q,now);ok{t.Fatal("old generation used")}
 if _,ok=c.Get(s,q,now.Add(30*time.Second));ok{t.Fatal("expired cache served")}
}
