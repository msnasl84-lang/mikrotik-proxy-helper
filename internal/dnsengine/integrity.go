package dnsengine

import (
 "bytes"
 "encoding/binary"
 "errors"
)

type question struct {
 name string
 typ, class uint16
}

// readName expands bounded backward compression pointers. The canonical
// representation retains label boundaries and folds ASCII case only.
func readName(msg []byte, offset int)(string,int,error){
 var name []byte
 next:=-1
 for steps:=0;steps<256;steps++{
  if offset<12||offset>=len(msg){break}
  n:=int(msg[offset])
  if n&192==192{
   if offset+1>=len(msg){break}
   ptr:=(n&63)<<8|int(msg[offset+1])
   if ptr<12||ptr>=offset{break}
   if next<0{next=offset+2}
   offset=ptr
   continue
  }
  if n>63||offset+1+n>len(msg)||len(name)+1+n>255{break}
  name=append(name,byte(n))
  offset++
  if n==0{
   if next<0{next=offset}
   return string(name),next,nil
  }
  for _,ch:=range msg[offset:offset+n]{
   if ch>='A'&&ch<='Z'{ch+=32}
   name=append(name,ch)
  }
  offset+=n
 }
 return "",0,errors.New("malformed DNS name")
}

func inspect(msg []byte)(question,error){
 if len(msg)<12||len(msg)>65535||binary.BigEndian.Uint16(msg[4:6])!=1{return question{},errors.New("single DNS question required")}
 name,pos,err:=readName(msg,12)
 if err!=nil||pos+4>len(msg){return question{},errors.New("malformed DNS question")}
 q:=question{name,binary.BigEndian.Uint16(msg[pos:pos+2]),binary.BigEndian.Uint16(msg[pos+2:pos+4])}
 if q.typ==0||q.class==0{return question{},errors.New("invalid question type or class")}
 pos+=4
 count:=int(binary.BigEndian.Uint16(msg[6:8]))+int(binary.BigEndian.Uint16(msg[8:10]))+int(binary.BigEndian.Uint16(msg[10:12]))
 for i:=0;i<count;i++{
  _,p,err:=readName(msg,pos)
  if err!=nil||p+10>len(msg){return question{},errors.New("malformed DNS record")}
  typ:=binary.BigEndian.Uint16(msg[p:p+2])
  n:=int(binary.BigEndian.Uint16(msg[p+8:p+10]))
  pos=p+10
  if pos+n>len(msg){return question{},errors.New("truncated DNS record")}
  switch typ{
  case 1:
   if n!=4{return question{},errors.New("invalid A record length")}
  case 28:
   if n!=16{return question{},errors.New("invalid AAAA record length")}
  case 2,5,12,39:
   _,end,err:=readName(msg,pos)
   if err!=nil||end!=pos+n{return question{},errors.New("invalid name record")}
  }
  pos+=n
 }
 if pos!=len(msg){return question{},errors.New("unexpected DNS trailing data")}
 return q,nil
}

// ValidateResponse establishes structural correlation, not DNSSEC authenticity.
// Negative answers and legitimate CDN variation are not classified as attacks.
func ValidateResponse(query,response []byte)error{
 q,err:=inspect(query)
 if err!=nil{return err}
 if query[2]&128!=0||query[2]&120!=0{return errors.New("standard DNS query required")}
 if len(response)<12||!bytes.Equal(query[:2],response[:2])||response[2]&128==0||response[2]&120!=query[2]&120||response[2]&2!=0{return errors.New("DNS response mismatch or truncation")}
 r,err:=inspect(response)
 if err!=nil{return err}
 if q!=r{return errors.New("DNS question mismatch")}
 return nil
}
