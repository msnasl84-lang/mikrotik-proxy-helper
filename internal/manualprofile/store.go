// Package manualprofile stores descriptive local records only.
// It does not store connection configurations or activate profiles.
package manualprofile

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

type Record struct {
 Name string `json:"name"`
 Description string `json:"description"`
}

type Store struct {
 mu sync.Mutex
 path string
}

func New(path string)*Store {return &Store{path:path}}

func validate(records []Record) error {
 if len(records)>MaxRecords{return errors.New("too many records")}
 names:=make(map[string]bool)
 for _,r:=range records {
  name:=strings.TrimSpace(r.Name)
  if name==""||len(r.Name)>128||len(r.Description)>1024||!utf8.ValidString(r.Name)||!utf8.ValidString(r.Description){return errors.New("invalid record")}
  key:=strings.ToLower(name)
  if names[key]{return errors.New("duplicate record name")}
  names[key]=true
 }
 return nil
}

func (s *Store) Load()([]Record,error){
 s.mu.Lock()
 defer s.mu.Unlock()
 f,err:=os.Open(s.path)
 if errors.Is(err,os.ErrNotExist){return []Record{},nil}
 if err!=nil{return nil,err}
 defer f.Close()
 b,err:=io.ReadAll(io.LimitReader(f,MaxBytes+1))
 if err!=nil{return nil,err}
 if len(b)>MaxBytes{return nil,errors.New("record file too large")}
 if !utf8.Valid(b){return nil,errors.New("invalid record file")}
 var records []Record
 if err:=json.Unmarshal(b,&records);err!=nil||records==nil{return nil,errors.New("invalid record file")}
 if err:=validate(records);err!=nil{return nil,err}
 return records,nil
}

func (s *Store) Save(records []Record)error{
 s.mu.Lock()
 defer s.mu.Unlock()
 if records==nil{records=[]Record{}}
 if err:=validate(records);err!=nil{return err}
 b,err:=json.Marshal(records)
 if err!=nil{return err}
 if len(b)>MaxBytes{return errors.New("record file too large")}
 f,err:=os.CreateTemp(filepath.Dir(s.path),".manual-profile-*")
 if err!=nil{return err}
 defer os.Remove(f.Name())
 if _,err=f.Write(b);err!=nil{f.Close();return err}
 if err=f.Sync();err!=nil{f.Close();return err}
 if err=f.Close();err!=nil{return err}
 return os.Rename(f.Name(),s.path)
}
