// Package healthmonitor tracks independently measured health dimensions.
package healthmonitor

import (
 "errors"
 "sync"
 "time"

 cp "github.com/OWNER/mikrotik-proxy-helper/internal/controlplane"
)

type Kind string
const (
 Underlay Kind = "underlay-endpoint"
 CoreReady Kind = "core-ready"
 TunnelTCP Kind = "tunnel-tcp"
 TunnelUDP Kind = "tunnel-udp"
 DNS Kind = "dns-integrity"
 LANPath Kind = "lan-path"
 General Kind = "general-service"
 Mining Kind = "mining-service"
)

var kinds=[]Kind{Underlay,CoreReady,TunnelTCP,TunnelUDP,DNS,LANPath,General,Mining}

func known(k Kind)bool{
 for _,v:=range kinds{if k==v{return true}}
 return false
}

type Config struct{
 MaxAge time.Duration
 MinimumInterval time.Duration
 FailureThreshold int
 FailureDuration time.Duration
}
type Observation struct{
 Target cp.Target
 Generation uint64
 Kind Kind
 State cp.CheckState
 ObservedAt time.Time
 Latency time.Duration
}
type Track struct{
 Latest Observation
 ConsecutiveFailures int
 FirstFailure time.Time
}
type Monitor struct{
 mu sync.Mutex
 cfg Config
 target cp.Target
 generation uint64
 tracks map[Kind]Track
}
func New(c Config)(*Monitor,error){
 if c.MaxAge<=0||c.MinimumInterval<=0||c.MinimumInterval>c.MaxAge||c.FailureThreshold<1||c.FailureThreshold>100||c.FailureDuration<0{return nil,errors.New("invalid health monitor policy")}
 return &Monitor{cfg:c,tracks:make(map[Kind]Track)},nil
}
func(m *Monitor) Reset(t cp.Target,generation uint64)error{
 m.mu.Lock();defer m.mu.Unlock()
 if generation<=m.generation||t.Core==""||t.ProfileID==""||t.WAN==""{return errors.New("invalid health generation")}
 m.target=t;m.generation=generation;clear(m.tracks)
 return nil
}
// Record accepts only one new measurement per dimension and interval.
// No unknown observation counts as failure. A missing measurement cannot
// establish uninterrupted failure duration.
func(m *Monitor) Record(o Observation,now time.Time)error{
 m.mu.Lock();defer m.mu.Unlock()
 if m.generation==0||o.Target!=m.target||o.Generation!=m.generation||!known(o.Kind)||o.ObservedAt.IsZero()||o.ObservedAt.After(now)||now.Sub(o.ObservedAt)>m.cfg.MaxAge||o.Latency<0{return errors.New("invalid or stale health observation")}
 if o.State!=cp.Pass&&o.State!=cp.Fail&&o.State!=cp.Unknown{return errors.New("invalid health state")}
 t:=m.tracks[o.Kind]
 if !t.Latest.ObservedAt.IsZero()&&o.ObservedAt.Sub(t.Latest.ObservedAt)<m.cfg.MinimumInterval{return errors.New("duplicate or out-of-order observation")}
 if o.State==cp.Fail{
  if t.Latest.State!=cp.Fail||o.ObservedAt.Sub(t.Latest.ObservedAt)>m.cfg.MaxAge{t.ConsecutiveFailures=0;t.FirstFailure=o.ObservedAt}
  if t.ConsecutiveFailures<100{t.ConsecutiveFailures++}
 }else{t.ConsecutiveFailures=0;t.FirstFailure=time.Time{}}
 t.Latest=o;m.tracks[o.Kind]=t
 return nil
}

type Snapshot struct{
 Target cp.Target
 Generation uint64
 States map[Kind]cp.CheckState
 Sustained map[Kind]bool
}

// Snapshot expires each dimension independently; polling does not increment
// failure counts. The duration is measured from real observations, not now.
func(m *Monitor) Snapshot(now time.Time)Snapshot{
 m.mu.Lock();defer m.mu.Unlock()
 s:=Snapshot{m.target,m.generation,make(map[Kind]cp.CheckState),make(map[Kind]bool)}
 for _,k:=range kinds{
  s.States[k]=cp.Unknown
  t:=m.tracks[k]
  at:=t.Latest.ObservedAt
  if at.IsZero()||at.After(now)||now.Sub(at)>m.cfg.MaxAge{continue}
  s.States[k]=t.Latest.State
  s.Sustained[k]=t.Latest.State==cp.Fail&&t.ConsecutiveFailures>=m.cfg.FailureThreshold&&!t.FirstFailure.IsZero()&&at.Sub(t.FirstFailure)>=m.cfg.FailureDuration
 }
 return s
}

// ServiceDecision keeps general and mining requirements independent. An
// unknown required service cannot independently trigger profile replacement.
// This is a recommendation, not authorization to change core or WAN.
func(s Snapshot) ServiceDecision(settings cp.FailoverSettings,generalRequired,miningRequired bool)cp.FailoverDecision{
 h:=cp.ServiceHealth{General:s.States[General],Mining:s.States[Mining]}
 sustained:=(generalRequired&&h.General==cp.Fail&&s.Sustained[General])||(miningRequired&&h.Mining==cp.Fail&&s.Sustained[Mining])
 return cp.DecideFailover(settings,h,generalRequired,miningRequired,sustained)
}
