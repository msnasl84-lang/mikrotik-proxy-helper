package controlplane

// FailoverMode is an operator policy, independent of router routing mode.
type FailoverMode string
const (
 FailoverOff FailoverMode = "off"
 FailoverOn FailoverMode = "on"
)

type FailoverSettings struct {
 Mode FailoverMode
 DefaultProfileID string
}

// AutomaticAllowed is intentionally fail-closed for unknown or missing modes.
func (s FailoverSettings) AutomaticAllowed() bool {
 return s.Mode == FailoverOn
}

type ServiceHealth struct {
 General CheckState
 Mining CheckState
}

type FailoverDecision string
const (
 Hold FailoverDecision = "hold"
 ReportFailure FailoverDecision = "report-failure"
 SeekReplacement FailoverDecision = "seek-replacement"
 AwaitEvidence FailoverDecision = "await-evidence"
)

// DecideFailover is pure policy, not an activation command. The caller must
// supply fresh, generation-bound evidence and a sustained failure decision.
func DecideFailover(s FailoverSettings, h ServiceHealth, generalRequired, miningRequired, sustainedFailure bool) FailoverDecision {
 failed := (generalRequired && h.General == Fail) || (miningRequired && h.Mining == Fail)
 unknown := (generalRequired && h.General != Pass) || (miningRequired && h.Mining != Pass)
 if !failed {
  if unknown { return AwaitEvidence }
  return Hold
 }
 if !s.AutomaticAllowed() { return ReportFailure }
 if !sustainedFailure { return Hold }
 return SeekReplacement
}
