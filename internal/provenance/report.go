package provenance

// Report describes structural consistency only. It is not a release decision
// or proof of authenticity, independent measurement or dependency resolution.
type Report struct {
 ArtifactFindings []Finding
 DependencyFindings []Finding
}

// StructurallyConsistent reports whether both checks found no gaps.
// A zero-value Report is deliberately not treated as an evaluated report.
func (r Report) StructurallyConsistent() bool {
 return r.ArtifactFindings!=nil && r.DependencyFindings!=nil &&
  len(r.ArtifactFindings)==0 && len(r.DependencyFindings)==0
}

// Inspect evaluates both sections even when one section is incomplete.
func Inspect(e Evidence, required []string, records []Dependency) Report {
 return Report{
  ArtifactFindings:append([]Finding{},Check(e)...),
  DependencyFindings:append([]Finding{},CheckDependencies(required,records)...),
 }
}
