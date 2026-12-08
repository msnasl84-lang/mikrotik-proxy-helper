package dnsengine

import (
 "encoding/json"
 "errors"
 "io"
 "sync"
 "time"

 cp "github.com/OWNER/mikrotik-proxy-helper/internal/controlplane"
)

type LAN string
const (
 LAN1 LAN = "lan1"
 LAN2 LAN = "lan2"
 LAN3 LAN = "lan3"
)
type DNSPath string
const (
 Denied DNSPath = "blocked"
 Tunneled DNSPath = "tunnel"
 Direct DNSPath = "direct"
 Unmanaged DNSPath = "unmanaged"
)

// RouterSnapshot is a NEW versioned contract, not the existing legacy
// router-status.json. A trusted RouterOS coordinator must produce it.
type RouterSnapshot struct {
 Version int `json:"version"`
 Generation uint64 `json:"generation"`
 Sequence uint64 `json:"sequence"`
 ObservedAt time.Time `json:"observed_at"`
 Mode string `json:"mode"`
 MiningMode string `json:"mining_mode"`
 Target cp.Target `json:"target"`
 Transition bool `json:"transition"`
 TunnelReady cp.CheckState `json:"tunnel_ready"`
 KillSwitchVerified cp.CheckState `json:"kill_switch_verified"`
 LAN1Path cp.CheckState `json:"lan1_path"`
 LAN2Path cp.CheckState `json:"lan2_path"`
 DirectLAN1Authorized bool `json:"direct_lan1_authorized"`
}

func DecodeRouterSnapshot(r io.Reader)(RouterSnapshot,error){
 var s RouterSnapshot
 // Limit the complete input before parsing; never accept a truncated prefix.
 b,err:=io.ReadAll(io.LimitReader(r,8193))
 if err!=nil||len(b)>8192{return s,errors.New("invalid router snapshot size")}
 if err=json.Unmarshal(b,&s);err!=nil{return RouterSnapshot{},errors.New("invalid router snapshot JSON")}
 if s.Version!=1||s.Generation==0||s.Sequence==0||s.ObservedAt.IsZero(){return RouterSnapshot{},errors.New("unsupported router snapshot")}
 return s,nil
}

type RouterGate struct{
 mu sync.Mutex
 maxAge time.Duration
 snapshot RouterSnapshot
 valid bool
}
func NewRouterGate(maxAge time.Duration)(*RouterGate,error){
 if maxAge<=0{return nil,errors.New("invalid router status freshness limit")}
 return &RouterGate{maxAge:maxAge},nil
}

// Update rejects replays and inconsistent targets. An invalid update revokes
// authorization. The coordinator must persist monotonically increasing
// generations across restart; process restart requires fresh reconciliation.
func(g *RouterGate) Update(s RouterSnapshot,now time.Time)error{
 g.mu.Lock();defer g.mu.Unlock()
 old:=g.snapshot
 g.valid=false
 if s.Version!=1||s.Generation==0||s.Sequence==0||s.ObservedAt.IsZero()||s.ObservedAt.After(now)||now.Sub(s.ObservedAt)>g.maxAge{return errors.New("stale or invalid router status")}
 if s.Generation<old.Generation||s.Generation==old.Generation&&(s.Sequence<=old.Sequence||s.Target!=old.Target||s.ObservedAt.Before(old.ObservedAt)){return errors.New("router status replay or inconsistent generation")}
 switch s.Mode{case "vless","vpn","blocked","direct":default:return errors.New("unknown router mode")}
 switch s.MiningMode{case "direct","vpn","blocked":default:return errors.New("unknown mining mode")}
 if (s.Mode=="vpn"||s.Mode=="vless"||s.MiningMode=="vpn")&&(s.Target.Core==""||s.Target.ProfileID==""||s.Target.WAN==""){return errors.New("missing tunnel target")}
 g.snapshot=s;g.valid=true
 return nil
}

func(g *RouterGate) Path(lan LAN,target cp.Target,generation uint64,now time.Time)DNSPath{
 g.mu.Lock();defer g.mu.Unlock()
 if lan==LAN3{return Unmanaged}
 s:=g.snapshot
 if !g.valid||s.Transition||s.Generation!=generation||s.Target!=target||s.ObservedAt.After(now)||now.Sub(s.ObservedAt)>g.maxAge{return Denied}
 switch lan{
 case LAN1:
  if s.LAN1Path!=cp.Pass{return Denied}
  switch s.Mode{
  case "direct":if s.DirectLAN1Authorized{return Direct}
  case "vpn","vless":if s.TunnelReady==cp.Pass&&s.KillSwitchVerified==cp.Pass{return Tunneled}
  }
 case LAN2:
  if s.LAN2Path!=cp.Pass{return Denied}
  switch s.MiningMode{
  case "direct":return Direct
  case "vpn":if s.TunnelReady==cp.Pass&&s.KillSwitchVerified==cp.Pass{return Tunneled}
  }
 }
 return Denied
}

func(g *RouterGate) Block(){
 g.mu.Lock();defer g.mu.Unlock()
 g.valid=false
}
