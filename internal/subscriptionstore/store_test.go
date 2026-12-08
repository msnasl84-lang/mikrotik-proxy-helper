package subscriptionstore

import (
 "os"
 "path/filepath"
 "reflect"
 "strings"
 "testing"
)

func TestRoundTrip(t *testing.T) {
 path:=filepath.Join(t.TempDir(),"subscriptions.json")
 s:=New(path)
 empty,err:=s.Load()
 if err!=nil||len(empty)!=0 { t.Fatal("missing file must be empty",err) }
 want:=[]Entry{{Name:"Sample",URL:"https://example.invalid/sample"},{Name:"Second",URL:"https://example.invalid/second"}}
 if err=s.Save(want);err!=nil { t.Fatal(err) }
 got,err:=New(path).Load()
 if err!=nil||!reflect.DeepEqual(got,want) { t.Fatal("round trip failed",err) }
 info,err:=os.Stat(path)
 if err!=nil { t.Fatal(err) }
 if info.Mode().Perm()&0077!=0 { t.Fatal("metadata accessible to other users") }
 if err=s.Save([]Entry{});err!=nil { t.Fatal(err) }
 got,err=s.Load()
 if err!=nil||len(got)!=0 { t.Fatal("clear failed",err) }
}

func TestRejectedSavePreservesPrevious(t *testing.T) {
 s:=New(filepath.Join(t.TempDir(),"subscriptions.json"))
 valid:=[]Entry{{Name:"Sample",URL:"https://example.invalid/sample"}}
 if err:=s.Save(valid);err!=nil { t.Fatal(err) }
 cases:=map[string][]Entry{
  "blank name":{{Name:" ",URL:"https://example.invalid"}},
  "blank URL":{{Name:"A",URL:" "}},
  "long name":{{Name:strings.Repeat("a",129),URL:"https://example.invalid"}},
  "long URL":{{Name:"A",URL:strings.Repeat("a",4097)}},
  "duplicate":{{Name:"A",URL:"https://example.invalid"},{Name:" a ",URL:"https://example.invalid/2"}},
  "count":make([]Entry,65),
 }
 for name,entries:=range cases {
  t.Run(name,func(t *testing.T){
   if err:=s.Save(entries);err==nil { t.Fatal("invalid input accepted") }
   got,err:=s.Load()
   if err!=nil||!reflect.DeepEqual(got,valid) { t.Fatal("previous data changed",err) }
  })
 }
}

func TestCorruptAndOversizedFile(t *testing.T) {
 path:=filepath.Join(t.TempDir(),"subscriptions.json")
 s:=New(path)
 for _,body:=range []string{"{",strings.Repeat("x",262145)} {
  if err:=os.WriteFile(path,[]byte(body),0600);err!=nil { t.Fatal(err) }
  if _,err:=s.Load();err==nil { t.Fatal("invalid file accepted") }
 }
}
