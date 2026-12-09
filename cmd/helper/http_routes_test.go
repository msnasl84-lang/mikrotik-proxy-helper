package main

import (
 "net/http"
 "net/http/httptest"
 "testing"
)

func TestHTTPRoutesDenyUnauthorizedRequests(t *testing.T) {
 routes := []struct{ method, path string }{
  {"GET","/"},
  {"GET","/api/status"},
  {"POST","/api/refresh"},
  {"POST","/api/select"},
  {"POST","/api/activate"},
  {"POST","/api/mode"},
  {"GET","/api/health"},
  {"POST","/api/tests/profile"},
  {"POST","/api/tests/all"},
  {"POST","/api/tests/cancel"},
  {"GET","/api/tests"},
  {"GET","/api/events"},
  {"GET","/api/subscription-metadata"},
  {"POST","/api/subscription-metadata"},
  {"PUT","/api/subscription-metadata"},
  {"POST","/api/subscription-report"},
  {"GET","/api/manual-profile-notes"},
  {"PUT","/api/manual-profile-notes"},
 }
 cases := []struct{
  name, user, password, requestUser, requestPassword string
  sendCredentials bool
  want int
 }{
  {"no configuration","","","","",false,403},
  {"missing password","test","","test","",true,403},
  {"missing user","","synthetic-password","","synthetic-password",true,403},
  {"anonymous","test","synthetic-password","","",false,401},
  {"wrong user","test","synthetic-password","wrong","synthetic-password",true,401},
  {"wrong password","test","synthetic-password","test","wrong",true,401},
 }
 for _,tc := range cases {
  t.Run(tc.name,func(t *testing.T){
   app := &App{cfg:Config{AuthUser:tc.user,AuthPassword:tc.password}}
   mux := app.newHTTPMux()
   for _,route := range routes {
    t.Run(route.method+" "+route.path,func(t *testing.T){
     req := httptest.NewRequest(route.method,route.path,nil)
     if tc.sendCredentials {req.SetBasicAuth(tc.requestUser,tc.requestPassword)}
     rec := httptest.NewRecorder()
     mux.ServeHTTP(rec,req)
     if rec.Code != tc.want {t.Fatalf("status=%d want=%d",rec.Code,tc.want)}
     if tc.want==401 && rec.Header().Get("WWW-Authenticate")=="" {t.Fatal("missing authentication challenge")}
    })
   }
  })
 }
}

func TestAuthenticationDelegatesAuthorizedRequest(t *testing.T) {
 app := &App{cfg:Config{AuthUser:"test",AuthPassword:"synthetic-password"}}
 called := 0
 handler := app.auth(func(w http.ResponseWriter,r *http.Request){
  called++
  w.WriteHeader(http.StatusNoContent)
 })
 req := httptest.NewRequest("GET","/",nil)
 req.SetBasicAuth("test","synthetic-password")
 rec := httptest.NewRecorder()
 handler(rec,req)
 if rec.Code!=204 || called!=1 {t.Fatalf("status=%d handler calls=%d",rec.Code,called)}
}
