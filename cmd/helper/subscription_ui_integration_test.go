package main

import (
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "path/filepath"
 "strings"
 "testing"

 "github.com/OWNER/mikrotik-proxy-helper/internal/subscriptionstore"
)

// Exercises the page and local HTTP API, without external network requests.
// JavaScript execution and browser interaction require a separate browser test.
func TestSubscriptionPageAndMetadataLifecycle(t *testing.T) {
 path := filepath.Join(t.TempDir(), "subscriptions.json")
 newHandler := func() http.Handler {
  app := &App{cfg: Config{AuthUser:"test", AuthPassword:"synthetic-password"}, subscriptions:subscriptionstore.New(path)}
  mux := http.NewServeMux()
  app.registerLocalRoutes(mux)
  return mux
 }
 handler := newHandler()
 call := func(method,route,body string, authenticated bool) *httptest.ResponseRecorder {
  r := httptest.NewRequest(method,route,strings.NewReader(body))
  if authenticated { r.SetBasicAuth("test","synthetic-password") }
  if method=="PUT" { r.Header.Set("Content-Type","application/json"); r.Header.Set("X-Helper-Metadata","1") }
  w := httptest.NewRecorder()
  handler.ServeHTTP(w,r)
  return w
 }
 if w:=call("GET","/","",false);w.Code!=401 { t.Fatal("page must require login",w.Code) }
 // The shared local registrar must not expose operational API handlers.
 for _,route:=range []string{"/api/status","/api/refresh","/api/select","/api/activate","/api/mode","/api/health","/api/tests","/api/events"} {
  if w:=call("GET",route,"",true);w.Code!=404 { t.Fatalf("unexpected local route %s: %d",route,w.Code) }
 }
 w:=call("GET","/","",true)
 if w.Code!=200 { t.Fatal("page unavailable",w.Code) }
 html:=w.Body.String()
 for _,id:=range []string{"subscriptionNames","subscriptionMetadataForm","subscriptionDraftRows","subscriptionAddRow","subscriptionSave","subscriptionReload","subscriptionClear","subscriptionMetadataStatus"} {
  if strings.Count(html,`id="`+id+`"`)!=1 { t.Fatalf("missing or duplicate control %s",id) }
 }
 for _,fragment:=range []string{"url.type='password'","fetch('/api/subscription-metadata',options)","'X-Helper-Metadata':'1'","li.textContent=name","metadataRows.replaceChildren()"} {
  if !strings.Contains(html,fragment) { t.Fatal("missing page behavior marker",fragment) }
 }
 assertNames:=func(want ...string) {
  t.Helper()
  w:=call("GET","/api/subscription-metadata","",true)
  if w.Code!=200 { t.Fatal("metadata unavailable",w.Code) }
  var result struct{ OK bool; Names []string }
  if err:=json.Unmarshal(w.Body.Bytes(),&result);err!=nil||!result.OK||len(result.Names)!=len(want) { t.Fatal("unexpected metadata response",err) }
  for i,n:=range want { if result.Names[i]!=n { t.Fatal("unexpected record name") } }
  if strings.Contains(w.Body.String(),"example.invalid") { t.Fatal("URL disclosed") }
 }
 assertNames()
 payload:=`[{"name":"First","url":"https://example.invalid/a"},{"name":"Second","url":"https://example.invalid/b"}]`
 if w:=call("PUT","/api/subscription-metadata",payload,true);w.Code!=200 { t.Fatal("save failed",w.Code) }
 assertNames("First","Second")
 handler=newHandler()
 assertNames("First","Second")
 if w:=call("PUT","/api/subscription-metadata",`[{"name":"Replacement","url":"https://example.invalid/c"}]`,true);w.Code!=200 { t.Fatal("replace failed",w.Code) }
 assertNames("Replacement")
 if w:=call("PUT","/api/subscription-metadata","[]",false);w.Code!=401 { t.Fatal("anonymous mutation accepted",w.Code) }
 assertNames("Replacement")
 if w:=call("PUT","/api/subscription-metadata","[]",true);w.Code!=200 { t.Fatal("delete failed",w.Code) }
 handler=newHandler()
 assertNames()
}
