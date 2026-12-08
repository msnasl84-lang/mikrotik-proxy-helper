package subscriptionstore

import (
 "path/filepath"
 "reflect"
 "testing"
)

func TestURLValidationPersistence(t *testing.T) {
 s:=New(filepath.Join(t.TempDir(),"subscriptions.json"))
 original:=[]Entry{{Name:"Sample",URL:"https://example.invalid/list"}}
 if err:=s.Save(original);err!=nil { t.Fatal(err) }
 for _,tc:=range []struct{name string; run func()error}{
  {"invalid add",func()error{return s.Add(Entry{Name:"Other",URL:"not-a-url"})}},
  {"invalid edit",func()error{return s.Edit("Sample","Renamed","https:///list")}},
  {"invalid replacement",func()error{return s.Save([]Entry{{Name:"Other",URL:"ftp://example.invalid/list"}})}},
 } {
  t.Run(tc.name,func(t *testing.T){
   if err:=tc.run();err==nil {t.Fatal("invalid URL accepted")}
   got,err:=s.Load()
   if err!=nil||!reflect.DeepEqual(got,original){t.Fatal("original metadata changed",err)}
  })
 }
 if err:=s.Edit("Sample","Renamed","");err!=nil {t.Fatal(err)}
 got,err:=s.Load()
 if err!=nil||len(got)!=1||got[0].Name!="Renamed"||got[0].URL!=original[0].URL {t.Fatal("rename failed",err)}
}
