package manualprofile

import (
 "os"
 "path/filepath"
 "reflect"
 "strings"
 "sync"
 "testing"
)

func TestStoreRoundTrip(t *testing.T) {
 path:=filepath.Join(t.TempDir(),"manual.json")
 s:=New(path)
 got,err:=s.Load()
 if err!=nil||got==nil||len(got)!=0 {t.Fatal("missing file must return empty list",err)}
 want:=[]Record{{Name:"First",Description:"Synthetic note"},{Name:"Second",Description:"یادداشت آزمایشی"}}
 if err:=s.Save(want);err!=nil{t.Fatal(err)}
 got,err=New(path).Load()
 if err!=nil||!reflect.DeepEqual(got,want){t.Fatal("round trip failed",err)}
 info,err:=os.Stat(path)
 if err!=nil{t.Fatal(err)}
 if info.Mode().Perm()&0077!=0{t.Fatal("file accessible to other users")}
 if err:=s.Save(nil);err!=nil{t.Fatal(err)}
 got,err=New(path).Load()
 if err!=nil||got==nil||len(got)!=0{t.Fatal("clear failed",err)}
}

func TestRejectedSavePreservesRecords(t *testing.T) {
 s:=New(filepath.Join(t.TempDir(),"manual.json"))
 original:=[]Record{{Name:"Existing",Description:"Synthetic note"}}
 if err:=s.Save(original);err!=nil{t.Fatal(err)}
 cases:=map[string][]Record{
  "blank name":{{Name:" "}},
  "long name":{{Name:strings.Repeat("a",129)}},
  "long description":{{Name:"A",Description:strings.Repeat("a",1025)}},
  "duplicate name":{{Name:"A"},{Name:" a "}},
  "invalid UTF8":{{Name:"A",Description:string([]byte{255})}},
  "too many records":make([]Record,MaxRecords+1),
 }
 for name,records:=range cases{
  t.Run(name,func(t *testing.T){
   if err:=s.Save(records);err==nil{t.Fatal("accepted invalid records")}
   got,err:=s.Load()
   if err!=nil||!reflect.DeepEqual(got,original){t.Fatal("previous records changed",err)}
  })
 }
}

func TestInvalidStoredFile(t *testing.T){
 path:=filepath.Join(t.TempDir(),"manual.json")
 s:=New(path)
 for _,body:=range []string{"{","null",`[{"name":""}]`,`[{"name":"A"},{"name":"a"}]`,strings.Repeat("x",MaxBytes+1)}{
  if err:=os.WriteFile(path,[]byte(body),0600);err!=nil{t.Fatal(err)}
  if _,err:=s.Load();err==nil{t.Fatal("accepted invalid file")}
 }
}

func TestConcurrentSnapshots(t *testing.T){
 s:=New(filepath.Join(t.TempDir(),"manual.json"))
 a:=[]Record{{Name:"A",Description:"first"}}
 b:=[]Record{{Name:"B",Description:"second"}}
 if err:=s.Save(a);err!=nil{t.Fatal(err)}
 var wg sync.WaitGroup
 for i:=0;i<8;i++{
  wg.Add(1)
  go func(i int){
   defer wg.Done()
   for j:=0;j<10;j++{
    want:=a
    if (i+j)%2==0{want=b}
    if err:=s.Save(want);err!=nil{t.Error(err);return}
    got,err:=s.Load()
    if err!=nil||(!reflect.DeepEqual(got,a)&&!reflect.DeepEqual(got,b)){t.Error("invalid snapshot",err);return}
   }
  }(i)
 }
 wg.Wait()
}
