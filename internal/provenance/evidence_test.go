package provenance

import (
 "strings"
 "testing"
)

func TestEvidenceStructure(t *testing.T) {
 good:=Evidence{strings.Repeat("a",40),strings.Repeat("a",40),strings.Repeat("b",64),strings.Repeat("b",64),"linux/arm/v7"}
 cases:=[]struct{name string; change func(*Evidence); field,reason string}{
  {"complete synthetic record",func(*Evidence){},"",""},
  {"missing source",func(e *Evidence){e.SourceCommit=""},"source_commit","missing"},
  {"missing expected",func(e *Evidence){e.ExpectedCommit=""},"expected_commit","missing"},
  {"invalid commit",func(e *Evidence){e.SourceCommit="tag"},"source_commit","invalid"},
  {"commit mismatch",func(e *Evidence){e.ExpectedCommit=strings.Repeat("c",40)},"source_commit","mismatch"},
  {"missing declared digest",func(e *Evidence){e.DeclaredSHA256=""},"declared_sha256","missing"},
  {"missing measured digest",func(e *Evidence){e.IndependentlyMeasuredSHA256=""},"measured_sha256","missing"},
  {"invalid digest",func(e *Evidence){e.DeclaredSHA256=strings.Repeat("z",64)},"declared_sha256","invalid"},
  {"digest mismatch",func(e *Evidence){e.IndependentlyMeasuredSHA256=strings.Repeat("d",64)},"measured_sha256","mismatch"},
  {"missing platform",func(e *Evidence){e.Platform=""},"platform","missing"},
  {"missing variant",func(e *Evidence){e.Platform="linux/arm"},"platform","unexpected"},
 }
 for _,tc:=range cases {t.Run(tc.name,func(t *testing.T){
  e:=good;tc.change(&e);got:=Check(e)
  if tc.field=="" {if len(got)!=0 {t.Fatal(got)};return}
  if len(got)!=1||got[0]!=(Finding{tc.field,tc.reason}) {t.Fatal(got)}
 })}
}

func TestMissingEvidence(t *testing.T) {
 got:=Check(Evidence{})
 if len(got)!=5 {t.Fatal(got)}
 for _,f:=range got {if f.Reason!="missing" {t.Fatal(f)}}
}
