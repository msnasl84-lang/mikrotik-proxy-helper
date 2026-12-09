package main

import (
 "os"
 "path/filepath"
 "testing"
)

func TestLocalStatePersistence(t *testing.T) {
 dir:=t.TempDir()
 app:=&App{cfg:Config{DataDir:dir},state:State{Mode:"manual-health",Health:Health{Status:"unknown"}}}
 if err:=app.loadState();err!=nil {t.Fatal(err)}
 if app.state.Mode!="manual-health" {t.Fatal("missing file changed initial state")}
 app.mu.Lock()
 err:=app.saveStateLocked()
 app.mu.Unlock()
 if err!=nil {t.Fatal(err)}
 restored:=&App{cfg:Config{DataDir:dir}}
 if err:=restored.loadState();err!=nil {t.Fatal(err)}
 if restored.state.Mode!=app.state.Mode || restored.state.Health.Status!="unknown" || restored.state.UpdatedAt.IsZero() || !restored.state.UpdatedAt.Equal(app.state.UpdatedAt) {t.Fatal("state round trip mismatch")}
 if _,err:=os.Stat(filepath.Join(dir,"state.json.tmp"));!os.IsNotExist(err) {t.Fatal("temporary file remains")}
}

func TestLocalStateRejectsMalformedJSON(t *testing.T) {
 dir:=t.TempDir()
 if err:=os.WriteFile(filepath.Join(dir,"state.json"),[]byte("{"),0600);err!=nil {t.Fatal(err)}
 app:=&App{cfg:Config{DataDir:dir}}
 if err:=app.loadState();err==nil {t.Fatal("malformed JSON accepted")}
}

func TestLocalStateRejectsPartialDecode(t *testing.T) {
 dir:=t.TempDir()
 app:=&App{cfg:Config{DataDir:dir},state:State{Mode:"original",Health:Health{Status:"unknown"}}}
 if err:=os.WriteFile(filepath.Join(dir,"state.json"),[]byte(`{"mode":"changed","health":{"failures":"invalid"}}`),0600);err!=nil {t.Fatal(err)}
 if err:=app.loadState();err==nil {t.Fatal("invalid field accepted")}
 if app.state.Mode!="original" || app.state.Health.Status!="unknown" {t.Fatal("rejected input modified state")}
}

func TestLocalStateFailedSavePreservesTimestamp(t *testing.T) {
 dir:=t.TempDir()
 if err:=os.Mkdir(filepath.Join(dir,"state.json"),0700);err!=nil {t.Fatal(err)}
 app:=&App{cfg:Config{DataDir:dir}}
 app.mu.Lock()
 err:=app.saveStateLocked()
 app.mu.Unlock()
 if err==nil || !app.state.UpdatedAt.IsZero() {t.Fatal("failed save changed timestamp or unexpectedly succeeded")}
 entries,err:=os.ReadDir(dir)
 if err!=nil {t.Fatal(err)}
 if len(entries)!=1 || entries[0].Name()!="state.json" || !entries[0].IsDir() {t.Fatal("failed save left temporary files")}
}

func TestAtomicJSONPreservesExistingFileOnMarshalFailure(t *testing.T) {
 path:=filepath.Join(t.TempDir(),"sample.json")
 if err:=writeJSONAtomic(path,map[string]string{"name":"original"},0600);err!=nil {t.Fatal(err)}
 before,err:=os.ReadFile(path)
 if err!=nil {t.Fatal(err)}
 if err:=writeJSONAtomic(path,make(chan int),0600);err==nil {t.Fatal("unsupported value accepted")}
 after,err:=os.ReadFile(path)
 if err!=nil || string(before)!=string(after) {t.Fatal("existing file changed")}
 info,err:=os.Stat(path)
 if err!=nil || info.Mode().Perm()!=0600 {t.Fatal("unexpected permissions")}
}
