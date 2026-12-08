package dnsengine

import (
 "errors"
 "sync"
 "time"

 cp "github.com/OWNER/mikrotik-proxy-helper/internal/controlplane"
)

type Decision string
const (
 Hold Decision = "hold"
 Await Decision = "await-evidence"
 Switch Decision = "switch-resolver"
 BlockDNS Decision = "block-dns"
)

type FailoverConfig struct {
 Policy Policy
 FailureThreshold int
 MinimumProbeInterval time.Duration
}

type Failover struct {
 mu sync.Mutex
 config FailoverConfig
 target cp.Target
 generation uint64
 current string
 failures int
 lastProbe time.Time
}

// Reset is required for each runtime generation. No resolver selection carries
// over from a previous profile, core or WAN. Only one controller may own a
// generation; this object does not activate a VPN or modify routes.
func(f *Failover) Reset(target cp.Target,generation uint64)error{
 f.mu.Lock();defer f.mu.Unlock()
 if generation<=f.generation||target.Core==""||target.ProfileID==""||target.WAN==""{return errors.New("invalid DNS runtime generation")}
 f.target=target;f.generation=generation;f.current="";f.failures=0;f.lastProbe=time.Time{}
 return nil
}

func NewFailover(c FailoverConfig)(*Failover,error){
 if c.Policy.MaxAge<=0||c.FailureThreshold<1||c.FailureThreshold>100||c.MinimumProbeInterval<=0||c.MinimumProbeInterval>c.Policy.MaxAge{return nil,errors.New("invalid DNS failover configuration")}
 return &Failover{config:c},nil
}

type Result struct {
 Decision Decision
 Resolver Resolver
}

// Evaluate uses verified, independently collected resolver evidence.
// A transient reachability failure blocks serving until recovery or a verified
// alternative is selected. Integrity/path/authentication failures bypass the
// debounce. Missing or stale evidence never authorizes serving.
func(f *Failover) Evaluate(target cp.Target,generation uint64,resolvers []Resolver,observations []Evidence,now time.Time) Result{
 f.mu.Lock();defer f.mu.Unlock()
 blocked:=Result{Decision:BlockDNS}
 if generation==0||f.target!=target||f.generation!=generation{return blocked}
 // SOCKS guard currently implements TCP only. Never select UDP here.
 eligible:=make([]Resolver,0,len(resolvers))
 for _,r:=range resolvers{if r.Transport!=UDP{eligible=append(eligible,r)}}
 choose:=func(exclude string)(Resolver,error){
  list:=make([]Resolver,0,len(eligible))
  for _,r:=range eligible{if r.ID!=exclude{list=append(list,r)}}
  return f.config.Policy.Select(list,observations,target,generation,now)
 }
 if f.current==""{
  r,err:=choose("")
  if err!=nil{return blocked}
  f.current=r.ID;f.failures=0;f.lastProbe=time.Time{}
  return Result{Switch,r}
 }
 var current Resolver
 count:=0
 for _,r:=range eligible{if r.ID==f.current{current=r;count++}}
 var e Evidence
 n:=0
 for _,v:=range observations{
  if v.ResolverID==f.current&&v.Target==target&&v.Generation==generation{e=v;n++}
 }
 fresh:=n==1&&!e.ObservedAt.IsZero()&&!e.ObservedAt.After(now)&&now.Sub(e.ObservedAt)<=f.config.Policy.MaxAge
 valid:=count==1&&current.Route==Tunnel
 if valid&&fresh{
  if _,err:=f.config.Policy.Select([]Resolver{current},observations,target,generation,now);err==nil{
   // An older success cannot reset a newer recorded failure.
   if e.ObservedAt.Before(f.lastProbe){return blocked}
   f.failures=0;f.lastProbe=e.ObservedAt
   return Result{Hold,current}
  }
 }
 // Only an explicit reachability failure with other checks intact is debounced.
 transient:=valid&&fresh&&e.Reachability==cp.Fail&&e.Integrity==cp.Pass&&e.TunnelPath==cp.Pass&&
 ((current.Transport==DoH||current.Transport==DoT)&&e.Authenticated==cp.Pass||current.Transport==TCP&&f.config.Policy.AllowPlainTunnelDNS)
 if transient{
  if f.lastProbe.IsZero()||e.ObservedAt.Sub(f.lastProbe)>=f.config.MinimumProbeInterval{
   f.failures++;f.lastProbe=e.ObservedAt
  }
  if f.failures<f.config.FailureThreshold{return Result{Decision:Await}}
 }
 r,err:=choose(f.current)
 if err!=nil{return blocked}
 f.current=r.ID;f.failures=0;f.lastProbe=time.Time{}
 return Result{Switch,r}
}
