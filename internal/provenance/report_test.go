package provenance

import (
 "reflect"
 "strings"
 "testing"
)

func TestUnifiedReport(t *testing.T) {
 good:=Evidence{strings.Repeat("a",40),strings.Repeat("a",40),strings.Repeat("b",64),strings.Repeat("b",64),"linux/arm/v7"}
 required:=[]string{"sample"}
 records:=[]Dependency{{"sample","git",strings.Repeat("c",40)}}
 mismatch:=good
 mismatch.ExpectedCommit=strings.Repeat("d",40)
 cases:=[]struct{
  name string
  evidence Evidence
  required []string
  records []Dependency
  artifactCount,dependencyCount int
 }{
  {"both consistent",good,required,records,0,0},
  {"artifact missing",Evidence{},required,records,5,0},
  {"dependency missing",good,required,nil,0,1},
  {"both missing",Evidence{},nil,nil,5,1},
  {"mismatch and missing",mismatch,required,nil,1,1},
  {"mismatch only",mismatch,required,records,1,0},
  {"duplicate dependency",good,required,append(append([]Dependency{},records...),records...),0,1},
  {"missing inventory",good,nil,records,0,2},
 }
 for _,tc:=range cases {t.Run(tc.name,func(t *testing.T){
  r:=Inspect(tc.evidence,tc.required,tc.records)
  if r.ArtifactFindings==nil||r.DependencyFindings==nil {t.Fatal("unevaluated section")}
  if len(r.ArtifactFindings)!=tc.artifactCount||len(r.DependencyFindings)!=tc.dependencyCount {t.Fatal(r)}
  if r.StructurallyConsistent()!=(tc.artifactCount==0&&tc.dependencyCount==0) {t.Fatal("incorrect structural status")}
  if !reflect.DeepEqual(r,Inspect(tc.evidence,tc.required,tc.records)) {t.Fatal("unstable report")}
 })}
}

func TestUnevaluatedReport(t *testing.T) {
 for _,r:=range []Report{{},{ArtifactFindings:[]Finding{}},{DependencyFindings:[]Finding{}}} {
  if r.StructurallyConsistent() {t.Fatal("unevaluated report accepted")}
 }
}
