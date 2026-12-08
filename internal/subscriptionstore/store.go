// Package subscriptionstore stores user-entered subscription metadata locally.
// It does not fetch URLs, initiate connections or change network settings.
package subscriptionstore

import (
 "encoding/json"
 "errors"
 "os"
 "path/filepath"
 "strings"
 "sync"
)

type Entry struct {
 Name string `json:"name"`
 URL string `json:"url"`
}

type Store struct {
 mu sync.Mutex
 path string
}

func New(path string) *Store { return &Store{path:path} }

func (s *Store) Load() ([]Entry,error) {
 s.mu.Lock()
 defer s.mu.Unlock()
 return s.loadLocked()
}

func (s *Store) loadLocked() ([]Entry,error) {
 b,err:=os.ReadFile(s.path)
 if errors.Is(err,os.ErrNotExist) { return []Entry{},nil }
 if err!=nil { return nil,err }
 if len(b)>262144 { return nil,errors.New("metadata exceeds size limit") }
 var entries []Entry
 if err=json.Unmarshal(b,&entries);err!=nil { return nil,errors.New("invalid stored metadata") }
 return entries,nil
}

func (s *Store) Save(entries []Entry) error {
 s.mu.Lock()
 defer s.mu.Unlock()
 return s.saveLocked(entries)
}

func (s *Store) saveLocked(entries []Entry) error {
 if len(entries)>64 { return errors.New("too many entries") }
 names:=make(map[string]bool)
 for _,e:=range entries {
  name:=strings.TrimSpace(e.Name)
  if name==""||len(name)>128||len(e.URL)>4096||strings.TrimSpace(e.URL)=="" { return errors.New("invalid metadata") }
  if err:=ValidateURL(e.URL);err!=nil { return err }
  key:=strings.ToLower(name)
  if names[key] { return errors.New("duplicate name") }
  names[key]=true
 }
 b,err:=json.Marshal(entries)
 if err!=nil { return err }
 if len(b)>262144 { return errors.New("metadata exceeds size limit") }
 f,err:=os.CreateTemp(filepath.Dir(s.path),".subscriptions-*")
 if err!=nil { return err }
 defer os.Remove(f.Name())
 if _,err=f.Write(b);err!=nil { f.Close();return err }
 if err=f.Sync();err!=nil { f.Close();return err }
 if err=f.Close();err!=nil { return err }
 return os.Rename(f.Name(),s.path)
}


// Add, Edit and Delete update one local record under the same lock as Save.
// Edit retains the stored URL when replacementURL is empty.
func (s *Store) Add(entry Entry) error {
 s.mu.Lock()
 defer s.mu.Unlock()
 entries,err:=s.loadLocked()
 if err!=nil { return err }
 return s.saveLocked(append(entries,entry))
}

func (s *Store) Edit(previousName, name, replacementURL string) error {
 s.mu.Lock()
 defer s.mu.Unlock()
 entries,err:=s.loadLocked()
 if err!=nil { return err }
 for i,e:=range entries {
  if strings.EqualFold(strings.TrimSpace(e.Name),strings.TrimSpace(previousName)) {
   entries[i].Name=name
   if replacementURL!="" { entries[i].URL=replacementURL }
   return s.saveLocked(entries)
  }
 }
 return errors.New("record not found")
}

func (s *Store) Delete(name string) error {
 s.mu.Lock()
 defer s.mu.Unlock()
 entries,err:=s.loadLocked()
 if err!=nil { return err }
 for i,e:=range entries {
  if strings.EqualFold(strings.TrimSpace(e.Name),strings.TrimSpace(name)) {
   return s.saveLocked(append(entries[:i],entries[i+1:]...))
  }
 }
 return errors.New("record not found")
}
