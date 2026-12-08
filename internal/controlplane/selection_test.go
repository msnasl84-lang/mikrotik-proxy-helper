package controlplane

import (
 "context"
 "errors"
 "testing"
 "time"
)

type compatibleFake struct { fakeAdapter }
func (f compatibleFake) Compatible(_ context.Context,p Profile) error {
 if p.Security!="none" || p.Transport!="raw" {return errors.New("unsupported combination")}
 return nil
}

func TestCandidatesRequireFullCompatibility(t *testing.T) {
 r:=NewRegistry()
 if err:=r.Register(compatibleFake{fakeAdapter{Xray}});err!=nil {t.Fatal(err)}
 if err:=r.Register(fakeAdapter{SingBox});err!=nil {t.Fatal(err)}
 profiles:=[]Profile{{ID:"a",Protocol:VLESS,Transport:"raw",Security:"none"},{ID:"b",Protocol:VLESS,Transport:"grpc",Security:"reality"}}
 c:=r.Candidates(context.Background(),profiles,"X28")
 if len(c)!=1 || c[0].Target.Core!=Xray || c[0].Target.ProfileID!="a" {t.Fatalf("unexpected candidates: %d",len(c))}
}

func TestRecommendReliabilityBeforeLatency(t *testing.T) {
 now:=time.Now()
 a,b:=Target{Core:Xray,ProfileID:"a",WAN:"X28"},Target{Core:SingBox,ProfileID:"b",WAN:"X28"}
 candidates:=[]Candidate{{Target:a,Profile:Profile{ID:"a"}},{Target:b,Profile:Profile{ID:"b"}}}
 h:=Health{Endpoint:Pass,TCP:Pass,UDP:Pass,DNSIntegrity:Pass,LANPath:Pass,ObservedAt:now}
 p:=SelectionPolicy{Health:Policy{RequireUDP:true,RequireDNSIntegrity:true,RequireLANPath:true,MaxProbeAge:time.Minute},MinimumAttempts:5,MinimumSuccessPercent:80}
 evidence:=[]Evidence{{Target:a,Health:h,Attempts:5,Successes:5,MedianLatency:100*time.Millisecond},{Target:b,Health:h,Attempts:5,Successes:4,MedianLatency:10*time.Millisecond}}
 got,err:=Recommend(candidates,evidence,p,now)
 if err!=nil || got!=a {t.Fatal("reliability must outrank latency",err)}
 evidence[0].Health.UDP=Fail
 got,err=Recommend(candidates,evidence,p,now)
 if err!=nil || got!=b {t.Fatal("failed UDP must exclude candidate",err)}
 evidence[1].Target.WAN="Mobin"
 if _,err=Recommend(candidates,evidence,p,now);err==nil {t.Fatal("wrong WAN accepted")}
 evidence[1].Target=b
 evidence[1].Health.ObservedAt=now.Add(-2*time.Minute)
 if _,err=Recommend(candidates,evidence,p,now);err==nil {t.Fatal("stale evidence accepted")}
}
