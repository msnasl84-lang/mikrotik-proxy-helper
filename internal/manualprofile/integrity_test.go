package manualprofile

import (
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func TestStoredNotesSizeAndEncoding(t *testing.T) {
 path:=filepath.Join(t.TempDir(),"notes.json")
 s:=New(path)
 for _,n:=range []int{MaxBytes,MaxBytes+1} {
  if err:=os.WriteFile(path,[]byte("[]"+strings.Repeat(" ",n-2)),0600);err!=nil {t.Fatal(err)}
  _,err:=s.Load()
  if (err==nil)!=(n==MaxBytes) {t.Fatalf("unexpected result for %d bytes",n)}
 }
 body:=append([]byte(`[{"name":"Sample","description":"`),append([]byte{255},[]byte(`"}]`)... )...)
 if err:=os.WriteFile(path,body,0600);err!=nil {t.Fatal(err)}
 if _,err:=s.Load();err==nil {t.Fatal("invalid UTF8 accepted")}
}
