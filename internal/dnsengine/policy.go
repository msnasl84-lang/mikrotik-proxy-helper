// Package dnsengine defines fail-closed DNS transport selection.
package dnsengine

import (
 "errors"
 "time"

 cp "github.com/OWNER/mikrotik-proxy-helper/internal/controlplane"
)

type Transport string
const (
 DoH Transport = "doh"
 DoT Transport = "dot"
 TCP Transport = "tcp"
 UDP Transport = "udp"
)

type Route string
const Tunnel Route = "active-tunnel"

type Resolver struct {
 ID string
 Transport Transport
 Route Route
 // Bootstrap IP and authenticated server identity are configured separately
 // by the future runtime. Neither is learned from an untrusted DNS answer.
}

type Evidence struct {
 ResolverID string
 Target cp.Target
 Generation uint64
 ObservedAt time.Time
 Reachability cp.CheckState
 Integrity cp.CheckState
 TunnelPath cp.CheckState
 Authenticated cp.CheckState
}

type Policy struct {
 MaxAge time.Duration
 // Plain DNS inside the tunnel is opt-in; it lacks resolver authentication.
 AllowPlainTunnelDNS bool
}

// Select returns an eligible resolver, never a direct fallback. Order is
// operator preference. Evidence must match the current runtime generation.
func (p Policy) Select(resolvers []Resolver, observations []Evidence, target cp.Target, generation uint64, now time.Time)(Resolver,error){
 if p.MaxAge<=0||generation==0||target.Core==""||target.ProfileID==""||target.WAN==""{return Resolver{},errors.New("invalid DNS policy or runtime")}
 counts:=map[string]int{}
 evidence:=map[string]Evidence{}
 for _,e:=range observations{
  if e.Target!=target||e.Generation!=generation{continue}
  counts[e.ResolverID]++
  evidence[e.ResolverID]=e
 }
 ids:=map[string]int{}
 for _,r:=range resolvers{ids[r.ID]++}
 for _,r:=range resolvers{
  if r.ID==""||ids[r.ID]!=1||r.Route!=Tunnel||counts[r.ID]!=1{continue}
  e:=evidence[r.ID]
  if e.ObservedAt.IsZero()||e.ObservedAt.After(now)||now.Sub(e.ObservedAt)>p.MaxAge{continue}
  if e.Reachability!=cp.Pass||e.Integrity!=cp.Pass||e.TunnelPath!=cp.Pass{continue}
  switch r.Transport{
  case DoH,DoT:
   if e.Authenticated!=cp.Pass{continue}
  case TCP,UDP:
   if !p.AllowPlainTunnelDNS{continue}
  default:continue
  }
  return r,nil
 }
 return Resolver{},errors.New("no verified tunnel DNS resolver")
}
