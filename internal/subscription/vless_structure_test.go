package subscription

import (
 "encoding/json"
 "strings"
 "testing"
)

// These fixtures exercise the existing inventory parser, not protocol
// compatibility, network connectivity or configuration generation.
func TestVLESSStructureClassification(t *testing.T) {
 cases:=[]struct{name,raw,status string; reject bool}{
  {"synthetic metadata","vless://fixture@example.invalid:443","unvalidated",false},
  {"missing credential","vless://example.invalid:443","",true},
  {"empty credential","vless://@example.invalid:443","",true},
  {"missing port","vless://fixture@example.invalid","endpoint-validation-required",false},
  {"zero port","vless://fixture@example.invalid:0","endpoint-validation-required",false},
  {"out of range port","vless://fixture@example.invalid:65536","endpoint-validation-required",false},
  {"missing host","vless://fixture@:443","endpoint-validation-required",false},
  {"invalid port syntax","vless://fixture@example.invalid:abc","",true},
  {"malformed escape","vless://fixture@example.invalid:443?type=%zz","",true},
  {"ambiguous type","vless://fixture@example.invalid:443?type=a&type=b","",true},
  {"ambiguous encryption","vless://fixture@example.invalid:443?encryption=a&encryption=b","",true},
  {"ambiguous flow","vless://fixture@example.invalid:443?flow=a&flow=b","",true},
 }
 for _,tc:=range cases {
  t.Run(tc.name,func(t *testing.T){
   profiles,err:=Parse([]byte(tc.raw))
   if tc.reject {
    if err==nil||len(profiles)!=0 {t.Fatal("expected rejection")}
    if strings.Contains(err.Error(),"fixture") {t.Fatal("credential leaked in error")}
    return
   }
   if err!=nil||len(profiles)!=1 {t.Fatal("unexpected inventory result")}
   if profiles[0].Protocol!="vless"||profiles[0].Status!=tc.status {t.Fatal("unexpected classification")}
   encoded,err:=json.Marshal(profiles)
   if err!=nil||strings.Contains(string(encoded),"fixture")||strings.Contains(string(encoded),tc.raw) {t.Fatal("credential or raw input serialized")}
  })
 }
}
