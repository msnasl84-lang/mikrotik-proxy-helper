// Package subscriptionstore stores user-entered subscription metadata locally.
// It does not fetch URLs, initiate connections or change network settings.
package subscriptionstore

import (
 "encoding/json"
 "errors"
 "io"
 "os"
 "path/filepath"
 "strings"
 "sync"
 "unicode/utf8"
)

const MaxRecords = 64
const MaxBytes = 262144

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
 f,err:=os.Open(s.path)
 if errors.Is(err,os.ErrNotExist) { return []Entry{},nil }
 if err!=nil { return nil,err }
 defer f.Close()
 b,err:=io.ReadAll(io.LimitReader(f,MaxBytes+1))
 if err!=nil { return nil,err }
 if len(b)>MaxBytes { return nil,errors.New("metadata exceeds size limit") }
 if !utf8.Valid(b) { return nil,errors.New("invalid stored metadata") }
 var entries []Entry
 if err=json.Unmarshal(b,&entries);err!=nil||entries==nil { return nil,errors.New("invalid stored metadata") }
 if err:=validateEntries(entries);err!=nil { return nil,err }
 return entries,nil
}

func validateEntries(entries []Entry) error {
 if len(entries)>MaxRecords { return errors.New("too many entries") }
 names:=make(map[string]bool)
 for _,e:=range entries {
  name:=strings.TrimSpace(e.Name)
  if name==""||len(e.Name)>128||!utf8.ValidString(e.Name)||!utf8.ValidString(e.URL)||len(e.URL)>4096||strings.TrimSpace(e.URL)=="" { return errors.New("invalid metadata") }
  if err:=ValidateURL(e.URL);err!=nil { return err }
  key:=strings.ToLower(name)
  if names[key] { return errors.New("duplicate name") }
  names[key]=true
 }
 return nil
}

func (s *Store) Save(entries []Entry) error {
 s.mu.Lock()
 defer s.mu.Unlock()
 return s.saveLocked(entries)
}

func (s *Store) saveLocked(entries []Entry) error {
 if entries==nil { entries=[]Entry{} }
 if err:=validateEntries(entries);err!=nil { return err }
 b,err:=json.Marshal(entries)
 if err!=nil { return err }
 if len(b)>MaxBytes { return errors.New("metadata exceeds size limit") }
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
