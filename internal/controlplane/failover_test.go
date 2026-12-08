package controlplane

import "testing"

func TestFailoverPolicy(t *testing.T) {
 tests:=[]struct{name string; mode FailoverMode; h ServiceHealth; general,mining,sustained bool; want FailoverDecision}{
  {"manual mining failure",FailoverOff,ServiceHealth{Pass,Fail},true,true,true,ReportFailure},
  {"auto mining failure",FailoverOn,ServiceHealth{Pass,Fail},true,true,true,SeekReplacement},
  {"transient",FailoverOn,ServiceHealth{Pass,Fail},true,true,false,Hold},
  {"healthy sticky",FailoverOn,ServiceHealth{Pass,Pass},true,true,true,Hold},
  {"unused mining",FailoverOn,ServiceHealth{Pass,Fail},true,false,true,Hold},
  {"unknown evidence",FailoverOn,ServiceHealth{Pass,Unknown},true,true,true,AwaitEvidence},
  {"invalid mode",FailoverMode(""),ServiceHealth{Fail,Pass},true,true,true,ReportFailure},
  {"mining only",FailoverOn,ServiceHealth{Fail,Pass},false,true,true,Hold},
 }
 for _,tc:=range tests {t.Run(tc.name,func(t *testing.T){
  got:=DecideFailover(FailoverSettings{Mode:tc.mode},tc.h,tc.general,tc.mining,tc.sustained)
  if got!=tc.want {t.Fatalf("got %s want %s",got,tc.want)}
 })}
}
