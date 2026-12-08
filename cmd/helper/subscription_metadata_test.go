package main

import (
 "net/http"
 "net/http/httptest"
 "path/filepath"
 "strings"
 "testing"

 "github.com/OWNER/mikrotik-proxy-helper/internal/subscriptionstore"
)

func TestSubscriptionMetadataAPI(t *testing.T) {
 app := &App{cfg:Config{AuthUser:"test",AuthPassword:"synthetic-password"},subscriptions:subscriptionstore.New(filepath.Join(t.TempDir(),"subscriptions.json"))}
 handler := app.auth(app.handleSubscriptionMetadata)
 call := func(method,body string, auth, headers bool) *httptest.ResponseRecorder {
  r := httptest.NewRequest(method,"/api/subscription-metadata",strings.NewReader(body))
  if auth { r.SetBasicAuth("test","synthetic-password") }
  if headers { r.Header.Set("Content-Type","application/json");r.Header.Set("X-Helper-Metadata","1") }
  w := httptest.NewRecorder()
  handler(w,r)
  return w
 }
 valid := `[{"name":"Sample","url":"https://example.invalid/private-synthetic"}]`
 cases := []struct{name,method,body string; auth,headers bool; want int}{
  {"anonymous","GET","",false,false,401},
  {"empty list","GET","",true,false,200},
  {"save","PUT",valid,true,true,200},
  {"missing header","PUT",valid,true,false,415},
  {"unknown field","PUT",`[{"name":"A","url":"x","extra":true}]`,true,true,400},
  {"trailing content","PUT",valid+" {}",true,true,400},
  {"null","PUT","null",true,true,400},
  {"duplicate","PUT",`[{"name":"A","url":"x"},{"name":"a","url":"y"}]`,true,true,400},
  {"oversize","PUT",strings.Repeat(" ",262145)+valid,true,true,400},
  {"unsupported method","DELETE","",true,true,405},
 }
 for _,tc:=range cases {
  t.Run(tc.name,func(t *testing.T){
   w:=call(tc.method,tc.body,tc.auth,tc.headers)
   if w.Code!=tc.want { t.Fatalf("status=%d want=%d",w.Code,tc.want) }
  })
 }
 w:=call("GET","",true,false)
 if w.Code!=200 || !strings.Contains(w.Body.String(),"Sample") || strings.Contains(w.Body.String(),"private-synthetic") { t.Fatal("metadata listing failed or leaked URL") }
 if w.Header().Get("Cache-Control")!="no-store" { t.Fatal("missing no-store") }
 entries,err:=app.subscriptions.Load()
 if err!=nil || len(entries)!=1 || entries[0].URL!="https://example.invalid/private-synthetic" { t.Fatal("stored record changed",err) }
 if w=call("PUT","[]",true,true);w.Code!=200 { t.Fatal("clear failed",w.Code) }
 if entries,err=app.subscriptions.Load();err!=nil||len(entries)!=0 { t.Fatal("clear not persisted",err) }
 app.cfg.AuthPassword=""
 if w=call("GET","",false,false);w.Code!=403 { t.Fatal("unconfigured auth must deny metadata access",w.Code) }
}
