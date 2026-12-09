package main

import (
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "strings"
 "testing"

 "github.com/OWNER/mikrotik-proxy-helper/internal/manualprofile"
 "github.com/OWNER/mikrotik-proxy-helper/internal/subscriptionstore"
)

// This test does not start the application, a listener, or a subprocess.
// It uses only synthetic records, an in-memory HTTP recorder and a temporary directory.
func TestLocalPreviewAcceptance(t *testing.T) {
 dir:=t.TempDir()
 if os.Getenv("RND_REQUIRE_NONROOT")=="1" && os.Geteuid()==0 {
  t.Fatal("non-root acceptance requires an unprivileged process")
 }
 t.Logf("test process effective UID: %d",os.Geteuid())
 if err:=os.Chmod(dir,0700);err!=nil {t.Fatal(err)}
 app:=&App{
  cfg:Config{AuthUser:"test",AuthPassword:"synthetic-password",DataDir:dir},
  subscriptions:subscriptionstore.New(filepath.Join(dir,"subscriptions.json")),
  manualProfiles:manualprofile.New(filepath.Join(dir,"notes.json")),
 }
 mux:=http.NewServeMux()
 app.registerLocalRoutes(mux)
 call:=func(method,path,body,media string,authorized bool,want int){
  t.Helper()
  req:=httptest.NewRequest(method,path,strings.NewReader(body))
  if authorized {req.SetBasicAuth("test","synthetic-password")}
  req.Header.Set("Content-Type",media)
  req.Header.Set("X-Helper-Metadata","1")
  rec:=httptest.NewRecorder()
  mux.ServeHTTP(rec,req)
  if rec.Code!=want {t.Fatalf("%s %s: status=%d want=%d",method,path,rec.Code,want)}
 }
 call("GET","/","","",false,401)
 call("GET","/","","",true,200)
 call("PUT","/api/subscription-metadata",`[{"name":"Sample","url":"https://example.invalid/sample"}]`,"application/json",true,200)
 call("PUT","/api/manual-profile-notes",`[{"name":"Sample","description":"Local note"}]`,"application/json",true,200)
 call("POST","/api/subscription-report","invalid sample","text/plain",true,200)
 call("GET","/api/subscription-metadata","","",true,200)
 call("GET","/api/manual-profile-notes","","",true,200)
 entries,err:=os.ReadDir(dir)
 if err!=nil {t.Fatal(err)}
 if len(entries)!=2 {t.Fatalf("unexpected local file count: %d",len(entries))}
 for _,entry:=range entries {
  if entry.Name()!="subscriptions.json" && entry.Name()!="notes.json" {t.Fatal("unexpected file",entry.Name())}
  info,err:=entry.Info()
  if err!=nil {t.Fatal(err)}
  if !info.Mode().IsRegular()||info.Mode().Perm()!=0600 {t.Fatal("unexpected file mode",info.Mode())}
 }
 info,err:=os.Stat(dir)
 if err!=nil {t.Fatal(err)}
 if info.Mode().Perm()!=0700 {t.Fatal("unexpected directory permissions")}
 t.Log("Local acceptance: in-memory HTTP and private temporary storage checks passed")
}
