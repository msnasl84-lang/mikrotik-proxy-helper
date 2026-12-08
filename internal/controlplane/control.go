// Package controlplane defines core-neutral contracts. No production adapter is registered by default.
package controlplane

import (
 "context"
 "errors"
 "fmt"
 "sync"
 "time"
)

type CoreID string
type Protocol string
type Capability string

const (
 Xray CoreID = "xray"
 SingBox CoreID = "sing-box"
 Mihomo CoreID = "mihomo"
 Hiddify CoreID = "hiddify"
 VLESS Protocol = "vless"
 VMess Protocol = "vmess"
 Trojan Protocol = "trojan"
 Shadowsocks Protocol = "shadowsocks"
 Hysteria2 Protocol = "hysteria2"
 TUIC Protocol = "tuic"
 WireGuard Protocol = "wireguard"
 HotSwitch Capability = "hot-switch"
 UDP Capability = "udp"
 TUN Capability = "tun"
)

type Profile struct {
 ID string
 Protocol Protocol
 Transport string
 Security string
 Endpoint string
 // SecretRef identifies credentials stored outside public profile metadata.
 SecretRef string
}

type Target struct {
 Core CoreID
 ProfileID string
 WAN string
}

type Capabilities struct {
 Protocols []Protocol
 Features []Capability
}

type CheckState string
const (
 Unknown CheckState = "unknown"
 Pass CheckState = "pass"
 Fail CheckState = "fail"
)
type Health struct {
 Endpoint CheckState
 TCP CheckState
 UDP CheckState
 DNSIntegrity CheckState
 LANPath CheckState
 ObservedAt time.Time
}

// Adapter must stage without changing active traffic. Activate and Restore must
// be bounded by context. Restore must tolerate partially completed activation.
type Adapter interface {
 ID() CoreID
 Capabilities() Capabilities
 Stage(context.Context, Profile, Target) error
 Activate(context.Context, Target) error
 Restore(context.Context, Target) error
 Probe(context.Context, Target) (Health, error)
}

type Policy struct {
 RequireUDP bool
 RequireDNSIntegrity bool
 RequireLANPath bool
 MaxProbeAge time.Duration
}

func (p Policy) Validate(h Health, now time.Time) error {
 if p.MaxProbeAge <= 0 || h.ObservedAt.IsZero() || h.ObservedAt.After(now) || now.Sub(h.ObservedAt) > p.MaxProbeAge {
  return errors.New("missing or stale health evidence")
 }
 if h.Endpoint != Pass || h.TCP != Pass {
  return errors.New("endpoint or TCP not verified")
 }
 if p.RequireUDP && h.UDP != Pass { return errors.New("UDP not verified") }
 if p.RequireDNSIntegrity && h.DNSIntegrity != Pass { return errors.New("DNS integrity not verified") }
 if p.RequireLANPath && h.LANPath != Pass { return errors.New("LAN path not verified") }
 return nil
}

type Registry struct {
 mu sync.RWMutex
 adapters map[CoreID]Adapter
}

func NewRegistry() *Registry { return &Registry{adapters: make(map[CoreID]Adapter)} }

func (r *Registry) Register(a Adapter) error {
 if a == nil || a.ID() == "" { return errors.New("invalid adapter") }
 r.mu.Lock()
 defer r.mu.Unlock()
 if _, exists := r.adapters[a.ID()]; exists { return errors.New("duplicate adapter") }
 r.adapters[a.ID()] = a
 return nil
}

func (r *Registry) Resolve(id CoreID, p Protocol) (Adapter, error) {
 r.mu.RLock()
 a := r.adapters[id]
 r.mu.RUnlock()
 if a == nil { return nil, fmt.Errorf("core %q unavailable", id) }
 for _, supported := range a.Capabilities().Protocols {
  if p == supported { return a, nil }
 }
 return nil, fmt.Errorf("core %q does not support requested protocol", id)
}
