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
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(data, &a.state)
}

func (a *App) saveStateLocked() error {
	a.state.UpdatedAt = time.Now().UTC()
	return writeJSONAtomic(filepath.Join(a.cfg.DataDir, "state.json"), a.state, 0o600)
}

func writeJSONAtomic(path string, value any, mode os.FileMode) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), mode); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
