package controlplane

import (
 "context"
 "testing"
 "time"
)

type fakeAdapter struct { id CoreID }
func (f fakeAdapter) ID() CoreID { return f.id }
func (f fakeAdapter) Capabilities() Capabilities { return Capabilities{Protocols: []Protocol{VLESS}} }
func (f fakeAdapter) Stage(context.Context, Profile, Target) error { return nil }
func (f fakeAdapter) Activate(context.Context, Target) error { return nil }
func (f fakeAdapter) Restore(context.Context, Target) error { return nil }
func (f fakeAdapter) Probe(context.Context, Target) (Health,error) { return Health{},nil }

func TestRegistry(t *testing.T) {
 r:=NewRegistry()
 if _,err:=r.Resolve(Xray,VLESS); err==nil { t.Fatal("unregistered core accepted") }
 if err:=r.Register(fakeAdapter{Xray}); err!=nil { t.Fatal(err) }
 if err:=r.Register(fakeAdapter{Xray}); err==nil { t.Fatal("duplicate accepted") }
 if _,err:=r.Resolve(Xray,VLESS); err!=nil { t.Fatal(err) }
 if _,err:=r.Resolve(Xray,Trojan); err==nil { t.Fatal("unsupported protocol accepted") }
}
func TestHealthPolicy(t *testing.T) {
 now:=time.Now()
 p:=Policy{RequireUDP:true,RequireDNSIntegrity:true,RequireLANPath:true,MaxProbeAge:time.Minute}
 good:=Health{Endpoint:Pass,TCP:Pass,UDP:Pass,DNSIntegrity:Pass,LANPath:Pass,ObservedAt:now}
 if err:=p.Validate(good,now); err!=nil { t.Fatal(err) }
 cases:=[]struct{name string; change func(*Health)}{
 {"UDP failed",func(h *Health){h.UDP=Fail}},
 {"DNS unknown",func(h *Health){h.DNSIntegrity=Unknown}},
 {"LAN unknown",func(h *Health){h.LANPath=Unknown}},
 {"TCP failed",func(h *Health){h.TCP=Fail}},
 {"endpoint unknown",func(h *Health){h.Endpoint=Unknown}},
 {"stale",func(h *Health){h.ObservedAt=now.Add(-2*time.Minute)}},
 {"future",func(h *Health){h.ObservedAt=now.Add(time.Second)}},
 {"missing timestamp",func(h *Health){h.ObservedAt=time.Time{}}},
 }
 for _,tc:=range cases { t.Run(tc.name,func(t *testing.T){ h:=good; tc.change(&h); if p.Validate(h,now)==nil {t.Fatal("invalid evidence accepted")} }) }
}
