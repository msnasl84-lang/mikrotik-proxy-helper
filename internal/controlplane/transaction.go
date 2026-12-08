package controlplane

import (
 "context"
 "errors"
 "sync"
 "time"
)

// Runtime owns the stable gateway and all cross-core mutations. A restore must
// remove partial candidate state as well as restore the previous target.
type Runtime interface {
 Stage(context.Context, Candidate) error
 Activate(context.Context, Target) error
 Probe(context.Context, Target) (Health, ServiceHealth, error)
 Restore(context.Context, Target) error
}

type TransactionPolicy struct {
 Health Policy
 GeneralRequired bool
 MiningRequired bool
 Timeout time.Duration
 RecoveryTimeout time.Duration
}

type Snapshot struct {
 Active Target
 Generation uint64
 RecoveryRequired bool
}

type TransactionManager struct {
 mu sync.Mutex
 state Snapshot
 settings FailoverSettings
 runtime Runtime
 policy TransactionPolicy
}

var (
 ErrBusy = errors.New("transaction busy")
 ErrManualMode = errors.New("automatic activation disabled")
 ErrStaleGeneration = errors.New("runtime generation changed")
 ErrRecoveryRequired = errors.New("runtime recovery required")
)

func NewTransactionManager(runtime Runtime, initial Snapshot, settings FailoverSettings, policy TransactionPolicy) *TransactionManager {
 return &TransactionManager{runtime:runtime,state:initial,settings:settings,policy:policy}
}

func (m *TransactionManager) Snapshot() Snapshot {
 m.mu.Lock()
 defer m.mu.Unlock()
 return m.state
}

// A successful mode change acknowledges that no transaction is in flight.
// The caller must retry ErrBusy; it must not display OFF before acknowledgment.
func (m *TransactionManager) SetSettings(s FailoverSettings) error {
 if !m.mu.TryLock() {return ErrBusy}
 defer m.mu.Unlock()
 if s.Mode!=FailoverOn && s.Mode!=FailoverOff {return errors.New("invalid failover mode")}
 m.settings=s
 return nil
}

type SwitchRequest struct {
 Candidate Candidate
 ExpectedGeneration uint64
 Automatic bool
}

func (m *TransactionManager) Switch(parent context.Context, req SwitchRequest) error {
 if !m.mu.TryLock() {return ErrBusy}
 defer m.mu.Unlock()
 if m.state.RecoveryRequired {return ErrRecoveryRequired}
 if req.Automatic && !m.settings.AutomaticAllowed() {return ErrManualMode}
 if req.ExpectedGeneration!=m.state.Generation {return ErrStaleGeneration}
 if m.runtime==nil || m.policy.Timeout<=0 || m.policy.RecoveryTimeout<=0 {return errors.New("invalid transaction configuration")}
 target:=req.Candidate.Target
 previous:=m.state.Active
 if previous.Core=="" || previous.ProfileID=="" || previous.WAN=="" {return errors.New("previous target not known")}
 if target.Core=="" || target.ProfileID=="" || target.WAN=="" || target.ProfileID!=req.Candidate.Profile.ID {return errors.New("invalid candidate")}
 // WAN changes are owned by RouterOS; a separate coordinated transaction is required.
 if target.WAN!=previous.WAN {return errors.New("WAN change not permitted in profile transaction")}
 if target==previous {return nil}
 ctx,cancel:=context.WithTimeout(parent,m.policy.Timeout)
 defer cancel()
 if err:=ctx.Err();err!=nil {return err}
 // Stage must not mutate the active gateway and must clean up on error.
 if err:=m.runtime.Stage(ctx,req.Candidate);err!=nil {return errors.New("stage failed")}
 // Invalidate queued requests and old evidence before any live mutation.
 m.state.Generation++
 if err:=ctx.Err();err!=nil {return m.rollback(previous,err)}
 if err:=m.runtime.Activate(ctx,target);err!=nil {return m.rollback(previous,errors.New("activation failed"))}
 if err:=m.verify(ctx,target);err!=nil {return m.rollback(previous,err)}
 m.state.Active=target
 return nil
}

func (m *TransactionManager) verify(ctx context.Context,target Target) error {
 started:=time.Now()
 h,s,err:=m.runtime.Probe(ctx,target)
 if err!=nil || ctx.Err()!=nil {return errors.New("runtime probe failed")}
 if h.ObservedAt.Before(started) {return errors.New("probe predates transaction verification")}
 if err:=m.policy.Health.Validate(h,time.Now());err!=nil {return err}
 if m.policy.GeneralRequired && s.General!=Pass {return errors.New("general service not verified")}
 if m.policy.MiningRequired && s.Mining!=Pass {return errors.New("mining service not verified")}
 return nil
}

func (m *TransactionManager) rollback(previous Target,cause error) error {
 // Cancellation of the original request must not cancel recovery.
 ctx,cancel:=context.WithTimeout(context.Background(),m.policy.RecoveryTimeout)
 defer cancel()
 if err:=m.runtime.Restore(ctx,previous);err!=nil {
  m.state.Active=Target{}
  m.state.RecoveryRequired=true
  return errors.Join(cause,ErrRecoveryRequired)
 }
 if err:=m.verify(ctx,previous);err!=nil {
  m.state.Active=Target{}
  m.state.RecoveryRequired=true
  return errors.Join(cause,ErrRecoveryRequired)
 }
 m.state.Active=previous
 return cause
}
