package subscriptionstore

import (
 "os"
 "path/filepath"
 "testing"
)

func TestReplacementPermissions(t *testing.T) {
 dir:=t.TempDir()
 path:=filepath.Join(dir,"records.json")
 s:=New(path)
 if err:=os.WriteFile(path,[]byte("[]"),0600);err!=nil {t.Fatal(err)}
 if err:=os.Chmod(path,0644);err!=nil {t.Fatal(err)}
 if err:=s.Save([]Entry{{Name:"Sample",URL:"https://example.invalid/sample"}});err!=nil {t.Fatal(err)}
 info,err:=os.Stat(path)
 if err!=nil {t.Fatal(err)}
 if info.Mode().Perm()!=0600 {t.Fatalf("mode=%o want 0600",info.Mode().Perm())}
 entries,err:=os.ReadDir(dir)
 if err!=nil {t.Fatal(err)}
 if len(entries)!=1 || entries[0].Name()!="records.json" {t.Fatal("unexpected temporary files")}
}

func TestRenameFailureCleanup(t *testing.T) {
 dir:=t.TempDir()
 path:=filepath.Join(dir,"records.json")
 if err:=os.Mkdir(path,0700);err!=nil {t.Fatal(err)}
 s:=New(path)
 if err:=s.Save([]Entry{{Name:"Sample",URL:"https://example.invalid/sample"}});err==nil {t.Fatal("unexpected save success")}
 entries,err:=os.ReadDir(dir)
 if err!=nil {t.Fatal(err)}
 if len(entries)!=1 || entries[0].Name()!="records.json" || !entries[0].IsDir() {t.Fatal("failed save left temporary files or changed destination")}
}
