package main

import (
 "encoding/json"
 "net/http/httptest"
 "path/filepath"
 "reflect"
 "strings"
 "testing"

 "github.com/OWNER/mikrotik-proxy-helper/internal/manualprofile"
)

func TestManualProfileNotesAPI(t *testing.T) {
 path:=filepath.Join(t.TempDir(),"notes.json")
 app:= &App{cfg:Config{AuthUser:"test",AuthPassword:"synthetic-password"},manualProfiles:manualprofile.New(path)}
 handler:=app.auth(app.handleManualProfileNotes)
 call:=func(method,body,media,header string,auth bool)*httptest.ResponseRecorder{
  r:=httptest.NewRequest(method,"/api/manual-profile-notes",strings.NewReader(body))
  if auth {r.SetBasicAuth("test","synthetic-password")}
  r.Header.Set("Content-Type",media)
  r.Header.Set("X-Helper-Metadata",header)
  w:=httptest.NewRecorder()
  handler(w,r)
  return w
 }
 assertRecords:=func(want []manualprofile.Record){
  t.Helper()
  w:=call("GET","","","",true)
  if w.Code!=200||w.Header().Get("Cache-Control")!="no-store"{t.Fatal("notes unavailable or cache header missing",w.Code)}
  var data struct{OK bool;Records []manualprofile.Record}
  if err:=json.Unmarshal(w.Body.Bytes(),&data);err!=nil||!data.OK||!reflect.DeepEqual(data.Records,want){t.Fatal("unexpected records",err)}
 }
 assertRecords([]manualprofile.Record{})
 original:=[]manualprofile.Record{{Name:"Sample",Description:"یادداشت آزمایشی"}}
 payload,err:=json.Marshal(original)
 if err!=nil{t.Fatal(err)}
 w:=call("PUT",string(payload),"application/json","1",true)
 if w.Code!=200{t.Fatal("save failed",w.Code)}
 var saved struct{OK bool;Count int}
 if err:=json.Unmarshal(w.Body.Bytes(),&saved);err!=nil||!saved.OK||saved.Count!=1{t.Fatal("unexpected save response",err)}
 assertRecords(original)
 cases:=[]struct{name,method,body,media,header string;auth bool;status int}{
  {"anonymous read","GET","","","",false,401},
  {"anonymous write","PUT","[]","application/json","1",false,401},
  {"missing header","PUT","[]","application/json","",true,415},
  {"wrong content type","PUT","[]","text/plain","1",true,415},
  {"unsupported method","DELETE","","","",true,405},
  {"unknown field","PUT",`[{"name":"Other","unexpected":true}]`,"application/json","1",true,400},
  {"null","PUT","null","application/json","1",true,400},
  {"trailing content","PUT","[] {}","application/json","1",true,400},
  {"duplicate","PUT",`[{"name":"A"},{"name":"a"}]`,"application/json","1",true,400},
  {"blank name","PUT",`[{"name":" "}]`,"application/json","1",true,400},
  {"oversize","PUT",strings.Repeat(" ",manualprofile.MaxBytes+1)+"[]","application/json","1",true,400},
 }
 for _,tc:=range cases{
  t.Run(tc.name,func(t *testing.T){
   w:=call(tc.method,tc.body,tc.media,tc.header,tc.auth)
   if w.Code!=tc.status{t.Fatalf("status=%d want=%d",w.Code,tc.status)}
  })
 }
 assertRecords(original)
 app.manualProfiles=manualprofile.New(path)
 assertRecords(original)
 if w:=call("PUT","[]","application/json","1",true);w.Code!=200{t.Fatal("clear failed",w.Code)}
 assertRecords([]manualprofile.Record{})
 app.cfg.AuthPassword=""
 if w:=call("GET","","","",false);w.Code!=403{t.Fatal("unconfigured authentication accepted",w.Code)}
}
