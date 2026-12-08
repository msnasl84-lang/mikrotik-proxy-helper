package controlplane

import (
 "context"
 "errors"
 "sort"
 "time"
)

// Compatibility is deliberately separate from broad protocol advertisement.
// An adapter must validate the full original configuration (including credentials,
// encryption, transport, security and extensions) before declaring compatibility.
type Compatibility interface {
 Compatible(context.Context, Profile) error
}

type Candidate struct {
 Target Target
 Profile Profile
}

func (r *Registry) Candidates(ctx context.Context, profiles []Profile, wan string) []Candidate {
 r.mu.RLock()
 ids := make([]CoreID, 0, len(r.adapters))
 for id := range r.adapters { ids = append(ids,id) }
 r.mu.RUnlock()
 sort.Slice(ids,func(i,j int) bool {return ids[i]<ids[j]})
 var out []Candidate
 for _,p:=range profiles {
  if p.ID=="" || wan=="" {continue}
  for _,id:=range ids {
   if ctx.Err()!=nil {return nil}
   a,err:=r.Resolve(id,p.Protocol)
   if err!=nil {continue}
   validator,ok:=a.(Compatibility)
   if !ok || validator.Compatible(ctx,p)!=nil {continue}
   out=append(out,Candidate{Target:Target{Core:id,ProfileID:p.ID,WAN:wan},Profile:p})
  }
 }
 return out
}

// Evidence is scoped to one profile/core/WAN and one measurement window.
// A recommendation is never an activation command.
type Evidence struct {
 Target Target
 Health Health
 Attempts int
 Successes int
 MedianLatency time.Duration
}

type SelectionPolicy struct {
 Health Policy
 MinimumAttempts int
 MinimumSuccessPercent int
}

func Recommend(candidates []Candidate, evidence []Evidence, p SelectionPolicy, now time.Time) (Target,error) {
 if p.MinimumAttempts<1 || p.MinimumSuccessPercent<1 || p.MinimumSuccessPercent>100 {
  return Target{},errors.New("invalid selection policy")
 }
 allowed:=make(map[Target]bool)
 for _,c:=range candidates {if c.Target.ProfileID==c.Profile.ID {allowed[c.Target]=true}}
 var valid []Evidence
 seen:=make(map[Target]int)
 for _,e:=range evidence {seen[e.Target]++}
 for _,e:=range evidence {
  if !allowed[e.Target] || seen[e.Target]!=1 || e.Attempts<p.MinimumAttempts || e.Successes<1 || e.Successes>e.Attempts || e.MedianLatency<=0 {continue}
  if float64(e.Successes)/float64(e.Attempts)<float64(p.MinimumSuccessPercent)/100 {continue}
  if p.Health.Validate(e.Health,now)!=nil {continue}
  valid=append(valid,e)
 }
 if len(valid)==0 {return Target{},errors.New("no candidate has sufficient verified evidence")}
 sort.Slice(valid,func(i,j int)bool{
  a,b:=valid[i],valid[j]
  x,y:=float64(a.Successes)/float64(a.Attempts),float64(b.Successes)/float64(b.Attempts)
  if x!=y {return x>y}
  if a.MedianLatency!=b.MedianLatency {return a.MedianLatency<b.MedianLatency}
  if a.Target.Core!=b.Target.Core {return a.Target.Core<b.Target.Core}
  if a.Target.ProfileID!=b.Target.ProfileID {return a.Target.ProfileID<b.Target.ProfileID}
  return a.Target.WAN<b.Target.WAN
 })
 return valid[0].Target,nil
}
