package controlplane

import (
 "context"
 "errors"
 "testing"
 "time"
)

type fakeRuntime struct {
 active Target
 activationFails bool
 restoreFails bool
 miningFails bool
 stageFails bool
 restores int
}
func (f *fakeRuntime) Stage(context.Context,Candidate) error {if f.stageFails{return errors.New("stage")};return nil}
func (f *fakeRuntime) Activate(_ context.Context,t Target) error {f.active=t;if f.activationFails{return errors.New("activate")};return nil}
func (f *fakeRuntime) Restore(_ context.Context,t Target) error {f.restores++;if f.restoreFails{return errors.New("restore")};f.active=t;return nil}
func (f *fakeRuntime) Probe(_ context.Context,t Target)(Health,ServiceHealth,error){
 if f.active!=t{return Health{},ServiceHealth{},errors.New("wrong target")}
 s:=ServiceHealth{Pass,Pass}
 if f.miningFails && t.ProfileID=="new"{s.Mining=Fail}
 return Health{Endpoint:Pass,TCP:Pass,UDP:Pass,DNSIntegrity:Pass,LANPath:Pass,ObservedAt:time.Now()},s,nil
}
func TestTransaction(t *testing.T){
 old:=Target{Xray,"old","X28"}
 next:=Target{SingBox,"new","X28"}
 cases:=[]struct{name string; mode FailoverMode; automatic,stage,activate,mining,restore bool; generation uint64; wantErr,wantRecovery bool; wantRestores int}{
 {"success",FailoverOn,true,false,false,false,false,1,false,false,0},
 {"manual allowed",FailoverOff,false,false,false,false,false,1,false,false,0},
 {"auto disabled",FailoverOff,true,false,false,false,false,1,true,false,0},
 {"stale generation",FailoverOn,true,false,false,false,false,0,true,false,0},
 {"stage failure",FailoverOn,true,true,false,false,false,1,true,false,0},
 {"partial activation",FailoverOn,true,false,true,false,false,1,true,false,1},
 {"mining failure",FailoverOn,true,false,false,true,false,1,true,false,1},
 {"rollback failure",FailoverOn,true,false,true,false,true,1,true,true,1},
 }
 for _,tc:=range cases{t.Run(tc.name,func(t *testing.T){
  r:=&fakeRuntime{active:old,stageFails:tc.stage,activationFails:tc.activate,miningFails:tc.mining,restoreFails:tc.restore}
  m:=NewTransactionManager(r,Snapshot{Active:old,Generation:1},FailoverSettings{Mode:tc.mode},TransactionPolicy{Health:Policy{RequireUDP:true,RequireDNSIntegrity:true,RequireLANPath:true,MaxProbeAge:time.Minute},GeneralRequired:true,MiningRequired:true,Timeout:time.Second,RecoveryTimeout:time.Second})
  err:=m.Switch(context.Background(),SwitchRequest{Candidate:Candidate{Target:next,Profile:Profile{ID:"new"}},ExpectedGeneration:tc.generation,Automatic:tc.automatic})
  if (err!=nil)!=tc.wantErr {t.Fatalf("unexpected error %v",err)}
  s:=m.Snapshot()
  if s.RecoveryRequired!=tc.wantRecovery || r.restores!=tc.wantRestores {t.Fatal("unexpected recovery state")}
  if tc.wantRecovery {if s.Active!=(Target{}){t.Fatal("unverified active target")}} else if tc.wantErr {if s.Active!=old{t.Fatal("old target lost")}} else if s.Active!=next{t.Fatal("new target not committed")}
 })}
}
func TestTransactionBusy(t *testing.T){
 m:=&TransactionManager{}
 m.mu.Lock()
 defer m.mu.Unlock()
 if !errors.Is(m.SetSettings(FailoverSettings{Mode:FailoverOff}),ErrBusy){t.Fatal("mode mutation allowed")}
 if !errors.Is(m.Switch(context.Background(),SwitchRequest{}),ErrBusy){t.Fatal("parallel transaction allowed")}
}
