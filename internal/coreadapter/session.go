package coreadapter

import (
 "errors"
 "sync"
)

// SessionGate is an in-process exclusive reservation. It is NOT a distributed
// lease. Release is valid only after confirmed teardown of the reserved session.
type SessionGate struct{
 mu sync.Mutex
 held bool
 token uint64
}

func (g *SessionGate) Acquire()(uint64,error){
 g.mu.Lock()
 defer g.mu.Unlock()
 if g.held{return 0,errors.New("provider session reserved")}
 if g.token==^uint64(0){return 0,errors.New("session token exhausted")}
 g.token++
 g.held=true
 return g.token,nil
}

func (g *SessionGate) Release(token uint64,closureConfirmed bool)error{
 g.mu.Lock()
 defer g.mu.Unlock()
 if !g.held||token!=g.token||!closureConfirmed{return errors.New("session release not verified")}
 g.held=false
 return nil
}
