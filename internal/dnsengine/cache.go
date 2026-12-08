package dnsengine

import (
 "encoding/binary"
 "errors"
 "sync"
 "time"

 cp "github.com/OWNER/mikrotik-proxy-helper/internal/controlplane"
)

// CacheScope binds answers to one verified resolver and runtime generation.
type CacheScope struct{
 Target cp.Target
 Generation uint64
 ResolverID string
}

type cacheKey struct{
 scope CacheScope
 // Preserve exact query options, including question case; omit ID only.
 query string
}

type cacheEntry struct{
 response []byte
 inserted,expires time.Time
 ttlOffsets []int
}

type Cache struct{
 mu sync.Mutex
 entries map[cacheKey]cacheEntry
 limit int
 maxTTL time.Duration
}

func NewCache(limit int,maxTTL time.Duration)(*Cache,error){
 if limit<1||limit>4096||maxTTL<=0{return nil,errors.New("invalid DNS cache limits")}
 return &Cache{entries:make(map[cacheKey]cacheEntry),limit:limit,maxTTL:maxTTL},nil
}

func makeKey(s CacheScope,q []byte)(cacheKey,error){
 if s.Generation==0||s.ResolverID==""||s.Target.Core==""||s.Target.ProfileID==""||s.Target.WAN==""{return cacheKey{},errors.New("invalid cache scope")}
 parsed,err:=inspect(q)
 if err!=nil||q[2]&128!=0||q[2]&120!=0||parsed.class!=1||(parsed.typ!=1&&parsed.typ!=28){return cacheKey{},errors.New("unsupported cache query")}
 // No EDNS, TSIG, unusual options or query records in this initial cache.
 if q[2]!=1||q[3]!=0||binary.BigEndian.Uint16(q[6:8])!=0||binary.BigEndian.Uint16(q[8:10])!=0||binary.BigEndian.Uint16(q[10:12])!=0{return cacheKey{},errors.New("unsupported cache query flags")}
 return cacheKey{s,string(q[2:])},nil
}

// cacheable accepts only simple positive, exact-owner A/AAAA answers.
// CNAME chains, negative responses, DNSSEC, and additional records bypass it.
func cacheable(q,r []byte)([]int,time.Duration,error){
 if err:=ValidateResponse(q,r);err!=nil{return nil,0,err}
 parsed,_:=inspect(q)
 n:=int(binary.BigEndian.Uint16(r[6:8]))
 if r[3]&15!=0||r[3]&32!=0||n==0||binary.BigEndian.Uint16(r[8:10])!=0||binary.BigEndian.Uint16(r[10:12])!=0{return nil,0,errors.New("response not cacheable")}
 _,pos,_:=readName(r,12)
 pos+=4
 ttl:=time.Duration(1<<63-1)
 offsets:=make([]int,0,n)
 for i:=0;i<n;i++{
  owner,p,err:=readName(r,pos)
  if err!=nil||owner!=parsed.name||binary.BigEndian.Uint16(r[p:p+2])!=parsed.typ||binary.BigEndian.Uint16(r[p+2:p+4])!=1{return nil,0,errors.New("unsupported cached record")}
  seconds:=binary.BigEndian.Uint32(r[p+4:p+8])
  if seconds==0{return nil,0,errors.New("zero TTL")}
  d:=time.Duration(seconds)*time.Second
  if d<ttl{ttl=d}
  offsets=append(offsets,p+4)
  pos=p+10+int(binary.BigEndian.Uint16(r[p+8:p+10]))
 }
 return offsets,ttl,nil
}

// Store requires independently verified transport and integrity evidence.
// A caller must not treat structural validation alone as that evidence.
func(c *Cache) Store(s CacheScope,q,r []byte,verified bool,now time.Time)error{
 if !verified||now.IsZero(){return errors.New("unverified DNS answer")}
 key,err:=makeKey(s,q)
 if err!=nil{return err}
 offsets,ttl,err:=cacheable(q,r)
 if err!=nil{return err}
 if ttl>c.maxTTL{ttl=c.maxTTL}
 if ttl<time.Second{return errors.New("cache TTL too short")}
 c.mu.Lock()
 defer c.mu.Unlock()
 for k,e:=range c.entries{if !now.Before(e.expires){delete(c.entries,k)}}
 if _,exists:=c.entries[key];!exists&&len(c.entries)>=c.limit{
  var victim cacheKey
  var earliest time.Time
  for k,e:=range c.entries{if earliest.IsZero()||e.expires.Before(earliest){victim=k;earliest=e.expires}}
  delete(c.entries,victim)
 }
 c.entries[key]=cacheEntry{append([]byte(nil),r...),now,now.Add(ttl),offsets}
 return nil
}

func(c *Cache) Get(s CacheScope,q []byte,now time.Time)([]byte,bool){
 key,err:=makeKey(s,q)
 if err!=nil{return nil,false}
 c.mu.Lock()
 defer c.mu.Unlock()
 e,ok:=c.entries[key]
 if !ok{return nil,false}
 if now.Before(e.inserted)||!now.Before(e.expires){delete(c.entries,key);return nil,false}
 remaining:=uint32(e.expires.Sub(now)/time.Second)
 if remaining==0{return nil,false}
 out:=append([]byte(nil),e.response...)
 copy(out[:2],q[:2])
 // Bound every served TTL to the remaining cache lifetime.
 for _,p:=range e.ttlOffsets{binary.BigEndian.PutUint32(out[p:p+4],remaining)}
 return out,true
}

func(c *Cache) Invalidate(){
 c.mu.Lock()
 defer c.mu.Unlock()
 clear(c.entries)
}
