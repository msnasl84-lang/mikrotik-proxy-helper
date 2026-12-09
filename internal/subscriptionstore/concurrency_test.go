package subscriptionstore

import (
 "fmt"
 "path/filepath"
 "sync"
 "testing"
)

func TestConcurrentRecordLifecycle(t *testing.T) {
 s:=New(filepath.Join(t.TempDir(),"records.json"))
 const workers=16
 var wg sync.WaitGroup
 for i:=0;i<workers;i++ {
  wg.Add(1)
  go func(i int){
   defer wg.Done()
   name:=fmt.Sprintf("Sample-%d",i)
   if err:=s.Add(Entry{Name:name,URL:"https://example.invalid/sample"});err!=nil {t.Error(err);return}
   if err:=s.Edit(name,name+"-edited","");err!=nil {t.Error(err);return}
   if _,err:=s.Load();err!=nil {t.Error(err)}
  }(i)
 }
 wg.Wait()
 records,err:=s.Load()
 if err!=nil || len(records)!=workers {t.Fatalf("records=%d err=%v",len(records),err)}
 names:=map[string]bool{}
 for _,r:=range records {
  names[r.Name]=true
  if r.URL!="https://example.invalid/sample" {t.Fatal("unexpected stored URL")}
 }
 for i:=0;i<workers;i++ {
  name:=fmt.Sprintf("Sample-%d-edited",i)
  if !names[name] {t.Fatal("missing record",name)}
  wg.Add(1)
  go func(name string){defer wg.Done();if err:=s.Delete(name);err!=nil {t.Error(err)}}(name)
 }
 wg.Wait()
 records,err=s.Load()
 if err!=nil || len(records)!=0 {t.Fatalf("remaining=%d err=%v",len(records),err)}
}
