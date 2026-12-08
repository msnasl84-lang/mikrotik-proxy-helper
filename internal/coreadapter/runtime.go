package coreadapter

import (
 "context"
 "errors"
 "sync"

 cp "github.com/OWNER/mikrotik-proxy-helper/internal/controlplane"
)

// Driver is the contract for a version-validated core. Prepare is offline.
// StopAndConfirm must establish local termination and provider release policy.
// Start must not silently fall back to direct routing. Drivers must honor ctx.
type Driver interface {
 Prepare(context.Context, cp.Candidate) error
 StopAndConfirm(context.Context, cp.Target) error
 Start(context.Context, cp.Target) error
 Probe(context.Context, cp.Target) (cp.Health, cp.ServiceHealth, error)
}

// Runtime is a process-local, single-session coordinator. It is not a
// cross-container lease or crash-recovery implementation.
type Runtime struct {
 mu sync.Mutex
 drivers map[cp.CoreID]Driver
 active cp.Target
 uncertain bool
 staged cp.Target
}

func NewRuntime(drivers map[cp.CoreID]Driver, initial cp.Target) (*Runtime,error) {
 if initial.Core=="" || initial.ProfileID=="" || initial.WAN=="" || drivers[initial.Core]==nil {
  return nil,errors.New("initial runtime must be reconciled")
 }
 copied:=make(map[cp.CoreID]Driver,len(drivers))
 for id,d:=range drivers {if id==""||d==nil{return nil,errors.New("invalid driver")};copied[id]=d}
 return &Runtime{drivers:copied,active:initial},nil
}

func (r *Runtime) Stage(ctx context.Context,c cp.Candidate) error {
 r.mu.Lock();defer r.mu.Unlock()
 r.staged=cp.Target{}
 if r.uncertain || c.Target.ProfileID=="" || c.Profile.ID!=c.Target.ProfileID || c.Target.WAN!=r.active.WAN {return errors.New("invalid stage")}
 d:=r.drivers[c.Target.Core]
 if d==nil{return errors.New("core unavailable")}
 if err:=ctx.Err();err!=nil{return err}
 if err:=d.Prepare(ctx,c);err!=nil{return errors.New("offline preparation failed")}
 if err:=ctx.Err();err!=nil{return err}
 r.staged=c.Target
 return nil
}

func (r *Runtime) Activate(ctx context.Context,t cp.Target) error {
 r.mu.Lock();defer r.mu.Unlock()
 if r.uncertain || t!=r.staged || t.Core=="" {return errors.New("target not staged")}
 r.staged=cp.Target{}
 return r.switchLocked(ctx,t)
}

func (r *Runtime) switchLocked(ctx context.Context,t cp.Target) error {
 if err:=ctx.Err();err!=nil{return err}
 next:=r.drivers[t.Core]
 if next==nil{return errors.New("core unavailable")}
 if r.active.Core!="" {
  // Retain identity on failure, but do not allow any start.
  if err:=r.drivers[r.active.Core].StopAndConfirm(ctx,r.active);err!=nil {
   r.uncertain=true
   return errors.New("previous session closure unconfirmed")
  }
 }
 r.active=cp.Target{}
 if err:=ctx.Err();err!=nil{return err}
 // Record candidate before Start, which may partially succeed.
 r.active=t
 if err:=next.Start(ctx,t);err!=nil {
  r.uncertain=true
  return errors.New("candidate start uncertain")
 }
 r.uncertain=false
 return nil
}

func (r *Runtime) Restore(ctx context.Context,t cp.Target) error {
 r.mu.Lock();defer r.mu.Unlock()
 r.staged=cp.Target{}
 if t.Core=="" || t.ProfileID=="" || t.WAN=="" {return errors.New("invalid restore target")}
 // Retry confirmed closure of whichever session might still exist.
 // Drivers must retain the previous known-good config for this operation.
 return r.switchLocked(ctx,t)
}

func (r *Runtime) Probe(ctx context.Context,t cp.Target)(cp.Health,cp.ServiceHealth,error){
 r.mu.Lock();defer r.mu.Unlock()
 if r.uncertain || r.active!=t || r.drivers[t.Core]==nil{return cp.Health{},cp.ServiceHealth{},errors.New("active runtime unverified")}
 return r.drivers[t.Core].Probe(ctx,t)
}

var _ cp.Runtime = (*Runtime)(nil)
