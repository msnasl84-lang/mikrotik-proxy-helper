package coreadapter

import "testing"

func TestSessionGate(t *testing.T){
 var g SessionGate
 a,err:=g.Acquire();if err!=nil{t.Fatal(err)}
 if _,err=g.Acquire();err==nil{t.Fatal("parallel session")}
 if g.Release(a,false)==nil{t.Fatal("unverified release")}
 if _,err=g.Acquire();err==nil{t.Fatal("released without closure")}
 if err=g.Release(a,true);err!=nil{t.Fatal(err)}
 b,err:=g.Acquire();if err!=nil||a==b{t.Fatal("invalid new token")}
 if g.Release(a,true)==nil{t.Fatal("stale token released new session")}
 if err=g.Release(b,true);err!=nil{t.Fatal(err)}
}
