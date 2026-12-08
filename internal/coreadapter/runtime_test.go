package coreadapter

import (
 "context"
 "errors"
 "reflect"
 "testing"

 cp "github.com/OWNER/mikrotik-proxy-helper/internal/controlplane"
)

type mockDriver struct {
 name string
 calls *[]string
 stopFail bool
 startFail bool
}
func (d *mockDriver) Prepare(context.Context,cp.Candidate)error{*d.calls=append(*d.calls,d.name+":prepare");return nil}
func (d *mockDriver) StopAndConfirm(context.Context,cp.Target)error{*d.calls=append(*d.calls,d.name+":stop");if d.stopFail{return errors.New("stop")};return nil}
func (d *mockDriver) Start(context.Context,cp.Target)error{*d.calls=append(*d.calls,d.name+":start");if d.startFail{return errors.New("start")};return nil}
func (d *mockDriver) Probe(context.Context,cp.Target)(cp.Health,cp.ServiceHealth,error){return cp.Health{},cp.ServiceHealth{},nil}

func TestRuntimeSwitchAndRecovery(t *testing.T){
 for _,scenario:=range []string{"success","stop-failure","partial-start"}{t.Run(scenario,func(t *testing.T){
  var calls []string
  a:=&mockDriver{name:"a",calls:&calls,stopFail:scenario=="stop-failure"}
  b:=&mockDriver{name:"b",calls:&calls,startFail:scenario=="partial-start"}
  old:=cp.Target{Core:cp.Xray,ProfileID:"old",WAN:"wan"}
  next:=cp.Target{Core:cp.SingBox,ProfileID:"new",WAN:"wan"}
  r,err:=NewRuntime(map[cp.CoreID]Driver{cp.Xray:a,cp.SingBox:b},old)
  if err!=nil{t.Fatal(err)}
  ctx:=context.Background()
  if err=r.Stage(ctx,cp.Candidate{Target:next,Profile:cp.Profile{ID:"new"}});err!=nil{t.Fatal(err)}
  err=r.Activate(ctx,next)
  want:=[]string{"b:prepare","a:stop"}
  if scenario!="stop-failure"{want=append(want,"b:start")}
  if (err!=nil)!=(scenario!="success")||!reflect.DeepEqual(calls,want){t.Fatalf("unexpected sequence %v / %v",calls,err)}
  if scenario=="partial-start"{
   if err=r.Restore(ctx,old);err!=nil{t.Fatal(err)}
   want=append(want,"b:stop","a:start")
   if !reflect.DeepEqual(calls,want){t.Fatal(calls)}
  }
 })}
}
