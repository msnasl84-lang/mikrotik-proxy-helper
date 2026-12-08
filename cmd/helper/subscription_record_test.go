package main

import (
 "net/http/httptest"
 "path/filepath"
 "strings"
 "testing"
 "github.com/OWNER/mikrotik-proxy-helper/internal/subscriptionstore"
)

func TestSubscriptionRecordOperations(t *testing.T) {
 app:= &App{cfg:Config{AuthUser:"test",AuthPassword:"synthetic-password"},subscriptions:subscriptionstore.New(filepath.Join(t.TempDir(),"subscriptions.json"))}
 handler:=app.auth(app.handleSubscriptionMetadata)
 call:=func(body string,auth,headers bool) int {
  r:=httptest.NewRequest("POST","/api/subscription-metadata",strings.NewReader(body))
  if auth { r.SetBasicAuth("test","synthetic-password") }
  if headers { r.Header.Set("Content-Type","application/json"); r.Header.Set("X-Helper-Metadata","1") }
  w:=httptest.NewRecorder()
  handler(w,r)
  return w.Code
 }
 cases:=[]struct{body string;auth,headers bool;status int}{
  {`{"action":"add","name":"First","url":"https://example.invalid/a"}`,false,true,401},
  {`{"action":"add","name":"First","url":"https://example.invalid/a"}`,true,false,415},
  {`{"action":"add","name":"First","url":"https://example.invalid/a"}`,true,true,200},
  {`{"action":"add","name":"Second","url":"https://example.invalid/b"}`,true,true,200},
  {`{"action":"add","name":"first","url":"https://example.invalid/c"}`,true,true,400},
  {`{"action":"edit","previous_name":"First","name":"Second"}`,true,true,400},
  {`{"action":"edit","previous_name":"First","name":"Renamed"}`,true,true,200},
  {`{"action":"delete","previous_name":"Missing"}`,true,true,400},
  {`{"action":"delete","previous_name":"Second"}`,true,true,200},
 }
 for i,tc:=range cases { if got:=call(tc.body,tc.auth,tc.headers);got!=tc.status { t.Fatalf("case %d: status %d, want %d",i,got,tc.status) } }
 entries,err:=app.subscriptions.Load()
 if err!=nil||len(entries)!=1||entries[0].Name!="Renamed"||entries[0].URL!="https://example.invalid/a" { t.Fatal("unexpected persisted record") }
 if got:=call(`{"action":"edit","previous_name":"Renamed","name":"Renamed","url":"https://example.invalid/new"}`,true,true);got!=200 { t.Fatal("replacement failed",got) }
 entries,err=app.subscriptions.Load()
 if err!=nil||len(entries)!=1||entries[0].URL!="https://example.invalid/new" { t.Fatal("replacement not saved") }
}
