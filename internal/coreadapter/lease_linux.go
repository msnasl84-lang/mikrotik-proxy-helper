package coreadapter

import (
 "encoding/json"
 "errors"
 "io"
 "os"
 "path/filepath"
 "syscall"

 cp "github.com/OWNER/mikrotik-proxy-helper/internal/controlplane"
)

// Lease is an exclusive local Linux filesystem lock with a durable intent
// record. Every cooperating process must use the same protected mount and
// lock inode. Never unlink or replace the lock file.
type Lease struct {
 lock *os.File
 dir string
}

type Intent struct {
 Target cp.Target
 Phase string
}

func OpenLease(dir string)(*Lease,error){
 if !filepath.IsAbs(dir){return nil,errors.New("absolute lease directory required")}
 st,err:=os.Stat(dir)
 if err!=nil||!st.IsDir()||st.Mode().Perm()&0077!=0{return nil,errors.New("private lease directory required")}
 f,err:=os.OpenFile(filepath.Join(dir,"session.lock"),os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW,0600)
 if err!=nil{return nil,err}
 if err=syscall.Flock(int(f.Fd()),syscall.LOCK_EX|syscall.LOCK_NB);err!=nil{f.Close();return nil,errors.New("session lease unavailable")}
 return &Lease{lock:f,dir:dir},nil
}

func (l *Lease) Close()error{
 if l.lock==nil{return nil}
 err:=l.lock.Close()
 l.lock=nil
 return err
}

func (l *Lease) Read()(Intent,error){
 if l.lock==nil{return Intent{},errors.New("lease closed")}
 f,err:=os.OpenFile(filepath.Join(l.dir,"intent.json"),os.O_RDONLY|syscall.O_NOFOLLOW,0)
 if err!=nil{return Intent{},err}
 defer f.Close()
 b,err:=io.ReadAll(io.LimitReader(f,8193))
 if err!=nil||len(b)>8192{return Intent{},errors.New("invalid intent size")}
 var v Intent
 if json.Unmarshal(b,&v)!=nil||!validIntent(v){return Intent{},errors.New("invalid intent")}
 return v,nil
}

func validIntent(v Intent)bool{
 if v.Phase=="idle"{return v.Target==(cp.Target{})}
 return (v.Phase=="starting"||v.Phase=="active"||v.Phase=="stopping")&&v.Target.Core!=""&&v.Target.ProfileID!=""&&v.Target.WAN!=""
}

// Write must succeed before a caller makes the corresponding live mutation.
// A missing or corrupt record is not proof of an idle provider session.
func (l *Lease) Write(v Intent)error{
 if l.lock==nil||!validIntent(v){return errors.New("invalid intent or closed lease")}
 f,err:=os.CreateTemp(l.dir,".intent-")
 if err!=nil{return err}
 defer os.Remove(f.Name())
 err=json.NewEncoder(f).Encode(v)
 if err==nil{err=f.Sync()}
 closeErr:=f.Close()
 if err==nil{err=closeErr}
 if err!=nil{return err}
 if err=os.Rename(f.Name(),filepath.Join(l.dir,"intent.json"));err!=nil{return err}
 d,err:=os.Open(l.dir)
 if err!=nil{return err}
 defer d.Close()
 return d.Sync()
}

// ReserveStart records a possible session before starting a core.
// Only a durably recorded idle state permits a new start.
func (l *Lease) ReserveStart(t cp.Target)error{
 v,err:=l.Read()
 if err!=nil||v.Phase!="idle"{return errors.New("session not reconciled as idle")}
 return l.Write(Intent{Target:t,Phase:"starting"})
}

// ConfirmStopped requires external evidence; local process exit alone may
// not establish remote release. Only the recorded target may be cleared.
func (l *Lease) ConfirmStopped(t cp.Target,confirmed bool)error{
 v,err:=l.Read()
 if err!=nil||!confirmed||v.Phase=="idle"||v.Target!=t{return errors.New("closure not confirmed")}
 return l.Write(Intent{Phase:"idle"})
}
