package main

import (
 "path/filepath"
 "testing"
 "time"
)

func TestLoadConfigLocalSettings(t *testing.T) {
 t.Setenv("DATA_DIR",t.TempDir())
 t.Setenv("LISTEN_ADDR"," 127.0.0.1:8080 ")
 t.Setenv("HELPER_USER","sample")
 t.Setenv("HELPER_PASSWORD","synthetic-password")
 cfg:=loadConfig()
 if cfg.ListenAddr!="127.0.0.1:8080" || cfg.AuthUser!="sample" || cfg.AuthPassword!="synthetic-password" {
  t.Fatal("local configuration values not preserved")
 }
 if cfg.RuntimeDir!=filepath.Join(cfg.DataDir,"runtime") {t.Fatal("runtime directory mismatch")}
}

func TestLoadConfigLocalDefaults(t *testing.T) {
 t.Setenv("LISTEN_ADDR"," ")
 t.Setenv("DATA_DIR","")
 t.Setenv("HELPER_USER","")
 t.Setenv("HELPER_PASSWORD","")
 cfg:=loadConfig()
 if cfg.ListenAddr!=":8080" || cfg.DataDir!="/data" || cfg.AuthUser!="admin" || cfg.AuthPassword!="" {
  t.Fatal("local defaults changed")
 }
}

func TestPositiveEnvironmentInteger(t *testing.T) {
 for _,tc:=range []struct{value string; want int}{{"",7},{"0",7},{"-2",7},{"invalid",7},{" 9 ",9}} {
  t.Setenv("RND_CONFIG_TEST_INTEGER",tc.value)
  if got:=envInt("RND_CONFIG_TEST_INTEGER",7);got!=tc.want {t.Fatalf("value %q: got %d want %d",tc.value,got,tc.want)}
 }
 t.Setenv("HEALTH_INTERVAL_SECONDS","0")
 t.Setenv("HEALTH_TIMEOUT_SECONDS","invalid")
 cfg:=loadConfig()
 if cfg.HealthInterval!=60*time.Second || cfg.HealthTimeout!=10*time.Second {t.Fatal("duration defaults changed")}
}
