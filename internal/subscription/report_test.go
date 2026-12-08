package subscription

import (
 "encoding/json"
 "strings"
 "testing"
)

func TestInspectContent(t *testing.T) {
 cases:=[]struct{name,body string;want ContentReport}{
  {"invalid","not a URI",ContentReport{Invalid:1}},
  {"basic structure","vless://fixture@example.invalid:443",ContentReport{BasicStructure:1}},
  {"needs review","vless://fixture@example.invalid",ContentReport{NeedsReview:1}},
  {"unknown","future://opaque",ContentReport{UnknownProtocol:1}},
  {"mixed","vless://fixture@example.invalid:443\nvless://fixture@example.invalid\nfuture://opaque",ContentReport{BasicStructure:1,NeedsReview:1,UnknownProtocol:1}},
  {"duplicate","future://opaque\nfuture://opaque",ContentReport{UnknownProtocol:1}},
  {"document rejected","future://opaque\ninvalid",ContentReport{Invalid:1}},
 }
 for _,tc:=range cases {
  t.Run(tc.name,func(t *testing.T){
   got:=InspectContent([]byte(tc.body))
   if got!=tc.want {t.Fatalf("unexpected summary: %+v",got)}
   b,err:=json.Marshal(got)
   if err!=nil {t.Fatal(err)}
   for _,secret:=range []string{"fixture","example.invalid","opaque","://"} {
    if strings.Contains(string(b),secret) {t.Fatal("input leaked in summary")}
   }
  })
 }
}
