package provenance

import "strings"

// Dependency records a claimed immutable identity, not a verified resolution.
type Dependency struct {
 Name string
 Kind string
 Identity string
}

// CheckDependencies checks required names and identity syntax only.
// Required names are supplied by the caller's independent inventory.
func CheckDependencies(required []string, records []Dependency) []Finding {
 var out []Finding
 expected:=map[string]bool{}
 seen:=map[string]bool{}
 for _,name:=range required {
  if name=="" || strings.TrimSpace(name)!=name || expected[name] {
   out=append(out,Finding{"inventory","invalid"})
   continue
  }
  expected[name]=true
 }
 if len(expected)==0 {out=append(out,Finding{"inventory","missing"})}
 for _,r:=range records {
  if r.Name=="" || strings.TrimSpace(r.Name)!=r.Name {
   out=append(out,Finding{"dependency_name","invalid"});continue
  }
  if seen[r.Name] {out=append(out,Finding{r.Name,"duplicate"});continue}
  seen[r.Name]=true
  if !expected[r.Name] {out=append(out,Finding{r.Name,"unexpected"})}
  if r.Identity=="" {out=append(out,Finding{r.Name,"missing"});continue}
  switch r.Kind {
  case "git":
   if !validHex(r.Identity,40) {out=append(out,Finding{r.Name,"invalid"})}
  case "sha256":
   if !strings.HasPrefix(r.Identity,"sha256:") || !validHex(strings.TrimPrefix(r.Identity,"sha256:"),64) {
    out=append(out,Finding{r.Name,"invalid"})
   }
  default:
   out=append(out,Finding{r.Name,"unsupported_kind"})
  }
 }
 for _,name:=range required {
  if expected[name] && !seen[name] {
   out=append(out,Finding{name,"missing"})
   seen[name]=true
  }
 }
 return out
}
