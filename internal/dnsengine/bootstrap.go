package dnsengine

import (
 "context"
 "errors"
 "net/netip"
 "strings"
 "sync"
 "time"
)

// BootstrapScope is deliberately separate from client DNS. Only the exact
// configured provider hostname, on an authorized WAN, can be resolved.
type BootstrapScope struct {
 Host string
 WAN string
 ProfileID string
}

type BootstrapAnswer struct {
 IPs []netip.Addr
 TTL time.Duration
 Authenticated bool
}

// BootstrapLookup must use an independently authorized, authenticated
// resolver path, not the tunnel that is being established.
type BootstrapLookup func(context.Context, BootstrapScope)(BootstrapAnswer,error)

type Bootstrap struct {
 mu sync.Mutex
 allowed map[BootstrapScope]bool
 cache map[BootstrapScope]bootstrapEntry
 lookup BootstrapLookup
 maxTTL,timeLimit time.Duration
}

type bootstrapEntry struct {
 ips []netip.Addr
 expires time.Time
}

func NewBootstrap(scopes []BootstrapScope,lookup BootstrapLookup,maxTTL,timeLimit time.Duration)(*Bootstrap,error){
 if len(scopes)==0||len(scopes)>4096||lookup==nil||maxTTL<=0||timeLimit<=0{return nil,errors.New("invalid bootstrap policy")}
 b:=&Bootstrap{allowed:make(map[BootstrapScope]bool),cache:make(map[BootstrapScope]bootstrapEntry),lookup:lookup,maxTTL:maxTTL,timeLimit:timeLimit}
 for _,s:=range scopes{
  s.Host=strings.ToLower(s.Host)
  if !validName(s.Host)||s.WAN==""||s.ProfileID==""{return nil,errors.New("invalid bootstrap scope")}
  b.allowed[s]=true
 }
 return b,nil
}

// Resolve returns only unexpired authenticated endpoint addresses. Cache
// misses are serialized to avoid concurrent bootstrap lookups. The supplied
// lookup must honor its context. No system DNS fallback or stale serving.
func(b *Bootstrap) Resolve(ctx context.Context,s BootstrapScope)([]netip.Addr,error){
 s.Host=strings.ToLower(s.Host)
 b.mu.Lock()
 defer b.mu.Unlock()
 if err:=ctx.Err();err!=nil{return nil,err}
 if !b.allowed[s]{return nil,errors.New("bootstrap scope not allowed")}
 now:=time.Now()
 if e,ok:=b.cache[s];ok&&now.Before(e.expires){return append([]netip.Addr(nil),e.ips...),nil}
 delete(b.cache,s)
 ctx,cancel:=context.WithTimeout(ctx,b.timeLimit)
 defer cancel()
 a,err:=b.lookup(ctx,s)
 if err!=nil||ctx.Err()!=nil||!a.Authenticated||a.TTL<=0||len(a.IPs)==0||len(a.IPs)>64{return nil,errors.New("bootstrap lookup not verified")}
 ips:=make([]netip.Addr,0,len(a.IPs))
 seen:=map[netip.Addr]bool{}
 for _,ip:=range a.IPs{
  ip=ip.Unmap()
  if !ip.IsValid()||ip.Zone()!=""||!ip.IsGlobalUnicast()||ip.IsPrivate(){return nil,errors.New("invalid bootstrap address")}
  if !seen[ip]{seen[ip]=true;ips=append(ips,ip)}
 }
 ttl:=a.TTL
 if ttl>b.maxTTL{ttl=b.maxTTL}
 // Conservatively count lookup duration against the TTL.
 expiry:=now.Add(ttl)
 if !time.Now().Before(expiry){return nil,errors.New("bootstrap answer expired")}
 b.cache[s]=bootstrapEntry{ips:ips,expires:expiry}
 return append([]netip.Addr(nil),ips...),nil
}

func(b *Bootstrap) Invalidate(){
 b.mu.Lock()
 defer b.mu.Unlock()
 clear(b.cache)
}
