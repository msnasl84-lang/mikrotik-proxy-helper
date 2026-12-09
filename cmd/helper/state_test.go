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
