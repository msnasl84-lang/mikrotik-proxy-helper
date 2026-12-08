package coreadapter

import (
 "os"
 "path/filepath"
 "testing"

 cp "github.com/OWNER/mikrotik-proxy-helper/internal/controlplane"
)

func TestLeaseDurableReservation(t *testing.T){
 dir:=t.TempDir()
 if err:=os.Chmod(dir,0700);err!=nil{t.Fatal(err)}
 a,err:=OpenLease(dir);if err!=nil{t.Fatal(err)}
 defer a.Close()
 if b,err:=OpenLease(dir);err==nil{b.Close();t.Fatal("second owner accepted")}
 x:=cp.Target{Core:cp.Xray,ProfileID:"a",WAN:"wan"}
 if a.ReserveStart(x)==nil{t.Fatal("missing journal accepted")}
 // Test fixture simulates successful external reconciliation.
 if err=a.Write(Intent{Phase:"idle"});err!=nil{t.Fatal(err)}
 if err=a.ReserveStart(x);err!=nil{t.Fatal(err)}
 if err=a.Close();err!=nil{t.Fatal(err)}
 b,err:=OpenLease(dir);if err!=nil{t.Fatal(err)}
 defer b.Close()
 if b.ReserveStart(x)==nil{t.Fatal("uncertain session lost on reopen")}
 if b.ConfirmStopped(x,false)==nil{t.Fatal("unverified release")}
 wrong:=x;wrong.ProfileID="other"
 if b.ConfirmStopped(wrong,true)==nil{t.Fatal("wrong target released")}
 if err=b.ConfirmStopped(x,true);err!=nil{t.Fatal(err)}
 if err=b.ReserveStart(x);err!=nil{t.Fatal(err)}
 if err=os.WriteFile(filepath.Join(dir,"intent.json"),[]byte("corrupt"),0600);err!=nil{t.Fatal(err)}
 if b.ReserveStart(x)==nil{t.Fatal("corrupt journal accepted")}
}
