package dnsengine

import "testing"

func testQuestion()[]byte{
 return []byte{1,2,1,0,0,1,0,0,0,0,0,0,3,'w','w','w',7,'e','x','a','m','p','l','e',0,0,1,0,1}
}

func TestResponseIntegrity(t *testing.T){
 q:=testQuestion()
 good:=append([]byte(nil),q...)
 good[2]=129
 good[3]=128
 good[7]=1
 good=append(good,192,12,0,1,0,1,0,0,0,60,0,4,192,0,2,1)
 if err:=ValidateResponse(q,good);err!=nil{t.Fatal(err)}
 for _,tc:=range []struct{name string; change func([]byte)[]byte}{
 {"wrong id",func(b []byte)[]byte{b[0]++;return b}},
 {"wrong name",func(b []byte)[]byte{b[13]='x';return b}},
 {"wrong type",func(b []byte)[]byte{b[len(q)-3]=28;return b}},
 {"wrong class",func(b []byte)[]byte{b[len(q)-1]=2;return b}},
 {"pointer loop",func(b []byte)[]byte{b[len(q)+1]=byte(len(q));return b}},
 {"bad length",func(b []byte)[]byte{b[len(q)+11]=3;return b}},
 {"truncated",func(b []byte)[]byte{return b[:len(b)-1]}},
 {"trailing",func(b []byte)[]byte{return append(b,0)}},
 {"TC flag",func(b []byte)[]byte{b[2]|=2;return b}},
 }{t.Run(tc.name,func(t *testing.T){if ValidateResponse(q,tc.change(append([]byte(nil),good...)))==nil{t.Fatal("invalid response accepted")}})}
 negative:=append([]byte(nil),q...)
 negative[2]=129;negative[3]=131
 if err:=ValidateResponse(q,negative);err!=nil{t.Fatal("valid negative response rejected",err)}
 upper:=append([]byte(nil),good...);upper[13]='W'
 if err:=ValidateResponse(q,upper);err!=nil{t.Fatal("case variation rejected",err)}
}

func FuzzResponseIntegrity(f *testing.F){
 q:=testQuestion()
 f.Add(q)
 f.Add([]byte{0,1})
 f.Fuzz(func(t *testing.T,b []byte){_ = ValidateResponse(q,b)})
}
