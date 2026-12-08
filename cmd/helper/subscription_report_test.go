package main

import (
 "encoding/json"
 "net/http/httptest"
 "strings"
 "testing"

 "github.com/OWNER/mikrotik-proxy-helper/internal/subscription"
)

func TestSubscriptionReportAPI(t *testing.T) {
 app:= &App{cfg:Config{AuthUser:"test",AuthPassword:"synthetic-password"}}
 handler:=app.auth(app.handleSubscriptionReport)
 call:=func(method,body,contentType,header string,auth bool)*httptest.ResponseRecorder{
  r:=httptest.NewRequest(method,"/api/subscription-report",strings.NewReader(body))
  if auth {r.SetBasicAuth("test","synthetic-password")}
  r.Header.Set("Content-Type",contentType)
  r.Header.Set("X-Helper-Metadata",header)
  w:=httptest.NewRecorder()
  handler(w,r)
  return w
 }
 sample:="future://synthetic-private-placeholder"
 cases:=[]struct{name,method,body,contentType,header string;auth bool;status int}{
  {"anonymous","POST",sample,"text/plain","1",false,401},
  {"wrong method","GET","","text/plain","1",true,405},
  {"missing custom header","POST",sample,"text/plain","",true,415},
  {"wrong media type","POST",sample,"application/json","1",true,415},
  {"oversized","POST",strings.Repeat("x",subscription.MaxBytes+1),"text/plain","1",true,413},
  {"valid inventory","POST",sample,"text/plain","1",true,200},
  {"invalid document","POST","not a link","text/plain","1",true,200},
  {"empty document","POST","","text/plain","1",true,200},
 }
 for _,tc:=range cases {
  t.Run(tc.name,func(t *testing.T){
   w:=call(tc.method,tc.body,tc.contentType,tc.header,tc.auth)
   if w.Code!=tc.status {t.Fatalf("status=%d want=%d",w.Code,tc.status)}
   if strings.Contains(w.Body.String(),"synthetic-private-placeholder"){t.Fatal("input leaked")}
   if w.Code==200 {
    if w.Header().Get("Cache-Control")!="no-store"{t.Fatal("missing no-store")}
    var report subscription.ContentReport
    if err:=json.Unmarshal(w.Body.Bytes(),&report);err!=nil{t.Fatal("invalid report JSON")}
    want:=subscription.ContentReport{Invalid:1}
    if tc.name=="valid inventory"{want=subscription.ContentReport{UnknownProtocol:1}}
    if report!=want{t.Fatalf("unexpected report: %+v",report)}
   }
  })
 }
 app.cfg.AuthPassword=""
 if w:=call("POST",sample,"text/plain","1",false);w.Code!=403{t.Fatal("unconfigured authentication must deny report access",w.Code)}
}
