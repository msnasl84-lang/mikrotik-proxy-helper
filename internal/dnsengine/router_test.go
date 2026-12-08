package dnsengine

import (
 "strings"
 "testing"
 "time"
 cp "github.com/OWNER/mikrotik-proxy-helper/internal/controlplane"
)

func TestRouterGate(t *testing.T){
 now:=time.Now()
 target:=cp.Target{Core:cp.Xray,ProfileID:"a",WAN:"wan"}
 g,err:=NewRouterGate(time.Minute);if err!=nil{t.Fatal(err)}
 s:=RouterSnapshot{Version:1,Generation:1,Sequence:1,ObservedAt:now,Mode:"vless",MiningMode:"direct",Target:target,TunnelReady:cp.Pass,KillSwitchVerified:cp.Pass,LAN1Path:cp.Pass,LAN2Path:cp.Pass}
 if g.Path(LAN1,target,1,now)!=Denied{t.Fatal("initial path open")}
 if err=g.Update(s,now);err!=nil{t.Fatal(err)}
 if g.Path(LAN1,target,1,now)!=Tunneled||g.Path(LAN2,target,1,now)!=Direct||g.Path(LAN3,target,1,now)!=Unmanaged{t.Fatal("wrong initial routing")}
 if g.Path(LAN1,target,2,now)!=Denied||g.Path(LAN1,target,1,now.Add(2*time.Minute))!=Denied{t.Fatal("stale authorization")}
 s.Sequence++;s.Transition=true
 if err=g.Update(s,now);err!=nil{t.Fatal(err)}
 if g.Path(LAN1,target,1,now)!=Denied{t.Fatal("transition open")}
 s.Sequence++;s.Transition=false;s.MiningMode="vpn"
 if err=g.Update(s,now);err!=nil{t.Fatal(err)}
 if g.Path(LAN2,target,1,now)!=Tunneled{t.Fatal("mining fallback not tunneled")}
 s.Sequence++;s.KillSwitchVerified=cp.Unknown
 if err=g.Update(s,now);err!=nil{t.Fatal(err)}
 if g.Path(LAN2,target,1,now)!=Denied{t.Fatal("unverified kill switch")}
 s.Sequence++;s.Mode="direct";s.MiningMode="direct"
 if err=g.Update(s,now);err!=nil{t.Fatal(err)}
 if g.Path(LAN1,target,1,now)!=Denied{t.Fatal("implicit direct")}
 s.Sequence++;s.DirectLAN1Authorized=true
 if err=g.Update(s,now);err!=nil{t.Fatal(err)}
 if g.Path(LAN1,target,1,now)!=Direct{t.Fatal("explicit direct blocked")}
 if err=g.Update(s,now);err==nil||g.Path(LAN1,target,1,now)!=Denied{t.Fatal("replay accepted")}
}
func TestRouterSnapshotRejectLegacy(t *testing.T){
 for _,v:=range []string{`{"mode":"vless","active_profile":"a"}`,strings.Repeat(" ",8193),`{"version":1,"generation":1,"sequence":1,"observed_at":"2026-12-08T00:00:00Z"} trailing`}{
  if _,err:=DecodeRouterSnapshot(strings.NewReader(v));err==nil{t.Fatal("invalid snapshot accepted")}
 }
}
