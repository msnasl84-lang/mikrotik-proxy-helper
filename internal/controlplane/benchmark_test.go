package controlplane

import (
 "fmt"
 "testing"
 "time"
)

func BenchmarkRecommend(b *testing.B){
 for _,n:=range []int{10,100,1000,4096}{b.Run(fmt.Sprint(n),func(b *testing.B){
  now:=time.Now()
  candidates:=make([]Candidate,n)
  evidence:=make([]Evidence,n)
  for i:=0;i<n;i++{
   id:=fmt.Sprint(i)
   target:=Target{Core:Xray,ProfileID:id,WAN:"wan"}
   candidates[i]=Candidate{Target:target,Profile:Profile{ID:id}}
   evidence[i]=Evidence{Target:target,Health:Health{Endpoint:Pass,TCP:Pass,ObservedAt:now},Attempts:10,Successes:9,MedianLatency:time.Duration(i+1)*time.Millisecond}
  }
  policy:=SelectionPolicy{Health:Policy{MaxProbeAge:time.Minute},MinimumAttempts:5,MinimumSuccessPercent:80}
  b.ReportAllocs()
  b.ResetTimer()
  for i:=0;i<b.N;i++{if _,err:=Recommend(candidates,evidence,policy,now);err!=nil{b.Fatal(err)}}
 })}
}
