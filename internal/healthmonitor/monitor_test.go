package healthmonitor

import (
 "testing"
 "time"
 cp "github.com/OWNER/mikrotik-proxy-helper/internal/controlplane"
)

func TestMonitorIndependentEvidence(t *testing.T){
 m,err:=New(Config{10*time.Second,time.Second,3,2*time.Second})
 if err!=nil{t.Fatal(err)}
 target:=cp.Target{Core:cp.Xray,ProfileID:"a",WAN:"wan"}
 if err=m.Reset(target,1);err!=nil{t.Fatal(err)}
 now:=time.Now()
 record:=func(k Kind,state cp.CheckState,offset time.Duration){
  t.Helper();at:=now.Add(offset)
  if err:=m.Record(Observation{target,1,k,state,at,0},at);err!=nil{t.Fatal(err)}
 }
 on:=cp.FailoverSettings{Mode:cp.FailoverOn}
 off:=cp.FailoverSettings{Mode:cp.FailoverOff}
 record(General,cp.Pass,0);record(Mining,cp.Fail,0)
 s:=m.Snapshot(now)
 if s.States[Underlay]!=cp.Unknown||s.ServiceDecision(on,true,true)!=cp.Hold||s.ServiceDecision(off,true,true)!=cp.ReportFailure{t.Fatal("incorrect initial state")}
 if err=m.Record(Observation{target,1,Mining,cp.Fail,now,0},now);err==nil{t.Fatal("duplicate accepted")}
 record(Mining,cp.Fail,time.Second)
 if m.Snapshot(now.Add(time.Second)).ServiceDecision(on,true,true)!=cp.Hold{t.Fatal("early replacement")}
 record(Mining,cp.Fail,2*time.Second)
 s=m.Snapshot(now.Add(2*time.Second))
 if s.ServiceDecision(on,true,true)!=cp.SeekReplacement||s.ServiceDecision(on,true,false)!=cp.Hold{t.Fatal("service requirements mixed")}
 record(Mining,cp.Unknown,3*time.Second)
 if m.Snapshot(now.Add(3*time.Second)).ServiceDecision(on,true,true)!=cp.AwaitEvidence{t.Fatal("unknown treated as failure")}
 record(Mining,cp.Fail,4*time.Second)
 if m.Snapshot(now.Add(4*time.Second)).Sustained[Mining]{t.Fatal("failure not reset")}
 if s=m.Snapshot(now.Add(15*time.Second));s.States[General]!=cp.Unknown||s.States[Mining]!=cp.Unknown{t.Fatal("stale observation used")}
 if err=m.Reset(target,2);err!=nil{t.Fatal(err)}
 if err=m.Record(Observation{target,1,General,cp.Pass,now,0},now);err==nil{t.Fatal("old generation accepted")}
 if m.Snapshot(now).States[General]!=cp.Unknown{t.Fatal("generation not cleared")}
}

func TestMonitorGapAndRecovery(t *testing.T){
 m,_:=New(Config{5*time.Second,time.Second,2,time.Second})
 target:=cp.Target{Core:cp.Xray,ProfileID:"a",WAN:"wan"}
 m.Reset(target,1)
 now:=time.Now()
 for _,o:=range []struct{d time.Duration;s cp.CheckState}{{0,cp.Fail},{6*time.Second,cp.Fail},{7*time.Second,cp.Fail},{8*time.Second,cp.Pass}}{
  at:=now.Add(o.d)
  if err:=m.Record(Observation{target,1,General,o.s,at,0},at);err!=nil{t.Fatal(err)}
  want:=o.d==7*time.Second
  if m.Snapshot(at).Sustained[General]!=want{t.Fatal("failure gap or recovery mishandled")}
 }
}
