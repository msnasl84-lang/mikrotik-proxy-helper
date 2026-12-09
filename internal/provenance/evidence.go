// Package provenance checks the structure of offline evidence records.
// It does not authenticate claims, inspect archives, or certify releases.
package provenance

import (
 "encoding/hex"
 "strings"
)

type Evidence struct {
 SourceCommit string
 ExpectedCommit string
 DeclaredSHA256 string
 IndependentlyMeasuredSHA256 string
 Platform string
}

type Finding struct {
 Field string
 Reason string
}

// Check returns all structural gaps in a deterministic order.
// The caller supplies the expected commit and measured digest independently.
func Check(e Evidence) []Finding {
 var out []Finding
 check := func(field,value string,n int) bool {
  if value=="" {out=append(out,Finding{field,"missing"});return false}
  if !validHex(value,n) {out=append(out,Finding{field,"invalid"});return false}
  return true
 }
 a:=check("source_commit",e.SourceCommit,40)
 b:=check("expected_commit",e.ExpectedCommit,40)
 if a&&b&&e.SourceCommit!=e.ExpectedCommit {out=append(out,Finding{"source_commit","mismatch"})}
 c:=check("declared_sha256",e.DeclaredSHA256,64)
 d:=check("measured_sha256",e.IndependentlyMeasuredSHA256,64)
 if c&&d&&e.DeclaredSHA256!=e.IndependentlyMeasuredSHA256 {out=append(out,Finding{"measured_sha256","mismatch"})}
 if e.Platform=="" {out=append(out,Finding{"platform","missing"})} else if e.Platform!="linux/arm/v7" {out=append(out,Finding{"platform","unexpected"})}
 return out
}

func validHex(s string,n int) bool {
 if len(s)!=n || s!=strings.ToLower(s) {return false}
 _,err:=hex.DecodeString(s)
 return err==nil
}
