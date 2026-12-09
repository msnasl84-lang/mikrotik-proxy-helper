package subscriptionstore

import (
 "encoding/json"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func TestStoredMetadataIntegrity(t *testing.T) {
 path:=filepath.Join(t.TempDir(),"records.json")
 s:=New(path)
 cases:=map[string][]byte{
  "null":[]byte("null"),
  "blank name":[]byte(`[{"name":"","url":"https://example.invalid"}]`),
  "invalid URL":[]byte(`[{"name":"Sample","url":"invalid"}]`),
  "duplicate":[]byte(`[{"name":"Sample","url":"https://example.invalid"},{"name":"sample","url":"https://example.invalid"}]`),
  "invalid UTF8":append([]byte(`[{"name":"`),append([]byte{255},[]byte(`","url":"https://example.invalid"}]`)... )...),
 }
 records:=make([]Entry,MaxRecords+1)
 for i:=range records {records[i]=Entry{Name:"Sample",URL:"https://example.invalid"}}
 cases["too many"],_=json.Marshal(records)
 for name,body:=range cases {t.Run(name,func(t *testing.T){
  if err:=os.WriteFile(path,body,0600);err!=nil {t.Fatal(err)}
  if _,err:=s.Load();err==nil {t.Fatal("invalid file accepted")}
  if err:=s.Add(Entry{Name:"New",URL:"https://example.invalid"});err==nil {t.Fatal("invalid file silently replaced")}
  got,err:=os.ReadFile(path)
  if err!=nil||string(got)!=string(body){t.Fatal("invalid source changed")}
 })}
}

func TestStoredMetadataSizeBoundary(t *testing.T) {
 path:=filepath.Join(t.TempDir(),"records.json")
 s:=New(path)
 for _,n:=range []int{MaxBytes,MaxBytes+1} {
  if err:=os.WriteFile(path,[]byte("[]"+strings.Repeat(" ",n-2)),0600);err!=nil {t.Fatal(err)}
  _,err:=s.Load()
  if (err==nil)!=(n==MaxBytes) {t.Fatalf("unexpected result for %d bytes",n)}
 }
 if err:=s.Save(nil);err!=nil {t.Fatal(err)}
 got,err:=s.Load()
 if err!=nil||got==nil||len(got)!=0 {t.Fatal("nil save must create empty list")}
}
