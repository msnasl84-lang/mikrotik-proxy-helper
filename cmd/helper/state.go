package main

import (
 "encoding/json"
 "errors"
 "os"
 "path/filepath"
 "time"
)

func (a *App) loadState() error {
 data, err := os.ReadFile(filepath.Join(a.cfg.DataDir, "state.json"))
 if errors.Is(err, os.ErrNotExist) { return nil }
 if err != nil { return err }
 // Decode a copy so a rejected document cannot partially modify live state.
 next := a.state
 if err := json.Unmarshal(data, &next); err != nil { return err }
 a.state = next
 return nil
}

func (a *App) saveStateLocked() error {
 next := a.state
 next.UpdatedAt = time.Now().UTC()
 if err := writeJSONAtomic(filepath.Join(a.cfg.DataDir, "state.json"), next, 0o600); err != nil { return err }
 a.state.UpdatedAt = next.UpdatedAt
 return nil
}

func writeJSONAtomic(path string, value any, mode os.FileMode) error {
 data, err := json.MarshalIndent(value, "", "  ")
 if err != nil { return err }
 f, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp-*")
 if err != nil { return err }
 defer os.Remove(f.Name())
 defer f.Close()
 if err := f.Chmod(mode); err != nil { return err }
 if _, err := f.Write(append(data, '\n')); err != nil { return err }
 if err := f.Sync(); err != nil { return err }
 if err := f.Close(); err != nil { return err }
 return os.Rename(f.Name(), path)
}
