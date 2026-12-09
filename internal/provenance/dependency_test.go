package provenance

import (
 "strings"
 "testing"
)

func TestDependencyIdentity(t *testing.T) {
 git:=Dependency{"source","git",strings.Repeat("a",40)}
 image:=Dependency{"image","sha256","sha256:"+strings.Repeat("b",64)}
 cases:=[]struct{
  name string
  required []string
  records []Dependency
  want []Finding
 }{
  {"complete",[]string{"source","image"},[]Dependency{git,image},nil},
  {"missing record",[]string{"source","image"},[]Dependency{git},[]Finding{{"image","missing"}}},
  {"empty inventory",nil,nil,[]Finding{{"inventory","missing"}}},
  {"duplicate inventory",[]string{"source","source"},[]Dependency{git},[]Finding{{"inventory","invalid"}}},
  {"invalid inventory",[]string{" "},nil,[]Finding{{"inventory","invalid"},{"inventory","missing"}}},
  {"duplicate record",[]string{"source"},[]Dependency{git,git},[]Finding{{"source","duplicate"}}},
  {"unexpected record",[]string{"source"},[]Dependency{git,image},[]Finding{{"image","unexpected"}}},
  {"empty name",[]string{"source"},[]Dependency{{"","git",git.Identity}},[]Finding{{"dependency_name","invalid"},{"source","missing"}}},
  {"empty identity",[]string{"source"},[]Dependency{{"source","git",""}},[]Finding{{"source","missing"}}},
  {"mutable tag",[]string{"source"},[]Dependency{{"source","git","v1.0"}},[]Finding{{"source","invalid"}}},
  {"invalid hex",[]string{"source"},[]Dependency{{"source","git",strings.Repeat("z",40)}},[]Finding{{"source","invalid"}}},
  {"missing digest prefix",[]string{"image"},[]Dependency{{"image","sha256",strings.Repeat("b",64)}},[]Finding{{"image","invalid"}}},
  {"short digest",[]string{"image"},[]Dependency{{"image","sha256","sha256:ab"}},[]Finding{{"image","invalid"}}},
  {"unknown kind",[]string{"image"},[]Dependency{{"image","tag","latest"}},[]Finding{{"image","unsupported_kind"}}},
  {"uppercase digest",[]string{"image"},[]Dependency{{"image","sha256","sha256:"+strings.Repeat("B",64)}},[]Finding{{"image","invalid"}}},
 }
 for _,tc:=range cases {t.Run(tc.name,func(t *testing.T){
  got:=CheckDependencies(tc.required,tc.records)
  if len(got)!=len(tc.want) {t.Fatalf("got %v want %v",got,tc.want)}
  for i:=range got {if got[i]!=tc.want[i] {t.Fatalf("got %v want %v",got,tc.want)}}
 })}
}
