package subscription

import (
 "encoding/base64"
 "strings"
 "testing"
)

func TestContentValidationBoundaries(t *testing.T) {
 const sample = "future://synthetic-placeholder"
 tests := []struct {
  name string
  body string
  count int
  invalid bool
 }{
  {"plain text",sample,1,false},
  {"CRLF and blank lines","\r\n"+sample+"\r\n\r\n",1,false},
  {"standard base64",base64.StdEncoding.EncodeToString([]byte(sample)),1,false},
  {"raw base64",base64.RawStdEncoding.EncodeToString([]byte(sample)),1,false},
  {"URL-safe base64",base64.URLEncoding.EncodeToString([]byte(sample)),1,false},
  {"duplicate lines",sample+"\n"+sample,1,false},
  {"empty","",0,true},
  {"whitespace"," \r\n\t ",0,true},
  {"malformed text","not a URI",0,true},
  {"empty scheme payload","future://",0,true},
  {"JSON object","{}",0,true},
  {"JSON array","[]",0,true},
  {"oversized input",strings.Repeat("x",MaxBytes+1),0,true},
  {"mixed valid and malformed",sample+"\ninvalid",0,true},
 }
 for _,tc:=range tests {
  t.Run(tc.name,func(t *testing.T){
   result,err:=Parse([]byte(tc.body))
   if tc.invalid {
    if err==nil||len(result)!=0 {t.Fatal("invalid content accepted")}
    return
   }
   if err!=nil||len(result)!=tc.count {t.Fatal("unexpected result",err)}
   if result[0].Status!="unknown-protocol" {t.Fatal("unexpected classification")}
  })
 }
}
