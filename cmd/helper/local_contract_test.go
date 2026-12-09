package main

import (
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "strings"
 "testing"

 "github.com/OWNER/mikrotik-proxy-helper/internal/manualprofile"
 "github.com/OWNER/mikrotik-proxy-helper/internal/subscription"
 "github.com/OWNER/mikrotik-proxy-helper/internal/subscriptionstore"
)

func TestLocalMetadataContracts(t *testing.T) {
 dir:=t.TempDir()
 metadataPath:=filepath.Join(dir,"subscriptions.json")
 notesPath:=filepath.Join(dir,"notes.json")
 newMux:=func()*http.ServeMux{
  app:=&App{cfg:Config{AuthUser:"test",AuthPassword:"synthetic-password"},subscriptions:subscriptionstore.New(metadataPath),manualProfiles:manualprofile.New(notesPath)}
  mux:=http.NewServeMux()
  app.registerLocalRoutes(mux)
  return mux
 }
 mux:=newMux()
 call:=func(method,path,body,media string,want int)*httptest.ResponseRecorder{
  t.Helper()
  req:=httptest.NewRequest(method,path,strings.NewReader(body))
  req.SetBasicAuth("test","synthetic-password")
  req.Header.Set("Content-Type",media)
  req.Header.Set("X-Helper-Metadata","1")
  w:=httptest.NewRecorder()
  mux.ServeHTTP(w,req)
  if w.Code!=want {t.Fatalf("%s %s: status=%d want=%d",method,path,w.Code,want)}
  return w
 }
 const metadata="/api/subscription-metadata"
 const notes="/api/manual-profile-notes"
 const report="/api/subscription-report"
 call("PUT",metadata,`[{"name":"Sample","url":"https://example.invalid/private-sample"}]`,"application/json",200)
 call("PUT",notes,`[{"name":"Sample","description":"Independent description"}]`,"application/json",200)
 snapshot:=func(path string)string{
  t.Helper()
  b,err:=os.ReadFile(path)
  if err!=nil {t.Fatal(err)}
  return string(b)
 }
 beforeMetadata,beforeNotes:=snapshot(metadataPath),snapshot(notesPath)
 for _,input:=range []string{"future://synthetic-private-placeholder","invalid document",""} {
  w:=call("POST",report,input,"text/plain",200)
  var got subscription.ContentReport
  if err:=json.Unmarshal(w.Body.Bytes(),&got);err!=nil {t.Fatal(err)}
  if got!=subscription.InspectContent([]byte(input)){t.Fatal("report contract mismatch")}
  if strings.Contains(w.Body.String(),"synthetic-private-placeholder"){t.Fatal("report disclosed input")}
  if w.Header().Get("Cache-Control")!="no-store"{t.Fatal("missing no-store")}
 }
 if snapshot(metadataPath)!=beforeMetadata || snapshot(notesPath)!=beforeNotes {t.Fatal("report altered stored records")}
 mux=newMux()
 w:=call("GET",metadata,"","",200)
 var names struct{OK bool;Names []string}
 if err:=json.Unmarshal(w.Body.Bytes(),&names);err!=nil || !names.OK || len(names.Names)!=1 || names.Names[0]!="Sample" {t.Fatal("metadata round trip mismatch")}
 if strings.Contains(w.Body.String(),"private-sample"){t.Fatal("metadata URL disclosed")}
 w=call("GET",notes,"","",200)
 var records struct{OK bool;Records []manualprofile.Record}
 if err:=json.Unmarshal(w.Body.Bytes(),&records);err!=nil || !records.OK || len(records.Records)!=1 || records.Records[0].Name!="Sample" || records.Records[0].Description!="Independent description" {t.Fatal("notes round trip mismatch")}
 call("PUT",metadata,`[]`,"application/json",200)
 if snapshot(notesPath)!=beforeNotes {t.Fatal("metadata deletion altered notes")}
 entries,err:=os.ReadDir(dir)
 if err!=nil || len(entries)!=2 {t.Fatal("unexpected files created")}
}
