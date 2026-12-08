// Run with: node --test tests/subscription-ui.test.cjs
// Minimal DOM fixture; no external requests or real credentials.
const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const source = fs.readFileSync(path.join(__dirname,'../cmd/helper/main.go'),'utf8');
const start = source.indexOf('const metadataRows=');
const end = source.indexOf('const logEntries',start);
assert.ok(start >= 0 && end > start);
const script = source.slice(start,end);

function fixture() {
 const ids = new Map();
 class Element {
  constructor(tag='div'){this.tag=tag;this.children=[];this.style={};this.value='';this.hidden=false;this.disabled=false;this.textContent='';}
  append(...children){for(const child of children){child.parent=this;this.children.push(child)}}
  appendChild(child){this.append(child);return child}
  replaceChildren(){this.children=[]}
  remove(){this.parent.children=this.parent.children.filter(c=>c!==this)}
  setAttribute(){}
  focus(){}
  reset(){ids.get('subscriptionEditName').value='';ids.get('subscriptionEditURL').value=''}
  reportValidity(){return !this.required||!!this.value}
  querySelectorAll(tag){return this.children.flatMap(c=>[...(c.tag===tag?[c]:[]),...c.querySelectorAll(tag)])}
 }
 const document={
  getElementById(id){if(!ids.has(id))ids.set(id,new Element());return ids.get(id)},
  createElement(tag){return new Element(tag)},
  querySelectorAll(){return []}
 };
 const calls=[];
 const records=new Map([['Existing','https://example.invalid/old']]);
 let confirmed=true,fail=false;
 const fetch=async (url,options)=>{
  assert.equal(url,'/api/subscription-metadata');
  const method=options.method;
  const body=options.body?JSON.parse(options.body):undefined;
  calls.push({method,body});
  if(fail)return {ok:false,status:400};
  if(method==='POST'||method==='PUT'){
   assert.equal(options.headers['X-Helper-Metadata'],'1');
   assert.equal(options.headers['Content-Type'],'application/json');
  }
  if(method==='POST'){
   if(body.action==='add')records.set(body.name,body.url);
   if(body.action==='edit'){const old=records.get(body.previous_name);records.delete(body.previous_name);records.set(body.name,body.url||old)}
   if(body.action==='delete')records.delete(body.previous_name);
  }
  if(method==='PUT'){records.clear();for(const item of body)records.set(item.name,item.url)}
  return {ok:true,json:async()=>({ok:true,names:[...records.keys()]})};
 };
 const context=vm.createContext({document,fetch,confirm:()=>confirmed});
 vm.runInContext(script,context);
 const get=id=>document.getElementById(id);
 const settle=()=>new Promise(resolve=>setImmediate(resolve));
 return {get,calls,records,settle,setConfirm:v=>confirmed=v,setFail:v=>fail=v};
}

test('single add, edit without revealing URL, delete confirmation and persistence requests',async()=>{
 const f=fixture();await f.settle();
 const list=f.get('subscriptionNames');
 assert.equal(list.children[0].textContent,'Existing');
 const draft=f.get('subscriptionDraftRows').children[0];
 assert.equal(draft.children[1].type,'password');
 draft.children[0].value='Second';draft.children[1].value='https://example.invalid/new';
 f.get('subscriptionAddSingle').onclick();await f.settle();
 assert.equal(f.records.size,2);
 assert.equal(f.get('subscriptionDraftRows').children[0].children[1].value,'');
 list.children[0].children[0].onclick();
 assert.equal(f.get('subscriptionEditURL').value,'');
 f.get('subscriptionEditName').value='Renamed';
 f.get('subscriptionEditForm').onsubmit({preventDefault(){}});await f.settle();
 assert.equal(f.records.get('Renamed'),'https://example.invalid/old');
 const row=list.children.find(x=>x.textContent==='Renamed');
 f.setConfirm(false);row.children[1].onclick();await f.settle();
 assert.ok(f.records.has('Renamed'));
 f.setConfirm(true);row.children[1].onclick();await f.settle();
 assert.equal(f.records.has('Renamed'),false);
 assert.equal(f.records.size,1);
});

test('failed save retains draft and displays error',async()=>{
 const f=fixture();await f.settle();
 const draft=f.get('subscriptionDraftRows').children[0];
 draft.children[0].value='Rejected';draft.children[1].value='https://example.invalid/rejected';
 f.setFail(true);f.get('subscriptionAddSingle').onclick();await f.settle();
 assert.match(f.get('subscriptionMetadataStatus').textContent,/HTTP 400/);
 assert.equal(draft.children[0].value,'Rejected');
 assert.equal(f.records.size,1);
});


// Exercise the report panel's actual JavaScript against a synthetic API.
function reportFixture(response) {
 const start=source.indexOf("const offlineReportForm=");
 const end=source.indexOf("</script></body></html>",start);
 assert.ok(start>=0 && end>start);
 const ids=new Map(),calls=[];
 const document={getElementById(id){
  if(!ids.has(id))ids.set(id,{value:'',textContent:'',hidden:true,disabled:false});
  return ids.get(id);
 }};
 const get=id=>document.getElementById(id);
 vm.runInContext(source.slice(start,end),vm.createContext({
  document,TextEncoder,
  fetch:async(url,options)=>{calls.push({url,options});return response}
 }));
 return {get,calls,submit:()=>get('offlineReportForm').onsubmit({preventDefault(){}})};
}

test('offline report renders counts and clears synthetic input',async()=>{
 const f=reportFixture({ok:true,json:async()=>({invalid:0,basic_structure:2,needs_review:1,unknown_protocol:3})});
 f.get('offlineReportInput').value='synthetic sample';
 await f.submit();
 assert.equal(f.calls.length,1);
 const {url,options}=f.calls[0];
 assert.equal(url,'/api/subscription-report');
 assert.equal(options.method,'POST');
 assert.equal(options.cache,'no-store');
 assert.equal(options.headers['Content-Type'],'text/plain');
 assert.equal(options.headers['X-Helper-Metadata'],'1');
 assert.equal(options.body,'synthetic sample');
 for(const [id,value] of [['Invalid','0'],['Basic','2'],['Review','1'],['Unknown','3']]){
  assert.equal(f.get('offlineReport'+id).textContent,value);
 }
 assert.equal(f.get('offlineReportInput').value,'');
 assert.equal(f.get('offlineReportResult').hidden,false);
 assert.equal(f.get('offlineReportRun').disabled,false);
 f.get('offlineReportClear').onclick();
 assert.equal(f.get('offlineReportResult').hidden,true);
 assert.equal(f.get('offlineReportStatus').textContent,'');
});

test('offline report displays document rejection separately',async()=>{
 const f=reportFixture({ok:true,json:async()=>({invalid:1,basic_structure:0,needs_review:0,unknown_protocol:0})});
 f.get('offlineReportInput').value='invalid synthetic text';
 await f.submit();
 assert.match(f.get('offlineReportStatus').textContent,/Document rejected/);
 assert.equal(f.get('offlineReportInvalid').textContent,'1');
});

test('offline report handles HTTP failure and malformed report',async()=>{
 for(const response of [{ok:false,status:403},{ok:true,json:async()=>({invalid:-1})}]){
  const f=reportFixture(response);
  f.get('offlineReportInput').value='synthetic input';
  await f.submit();
  assert.equal(f.get('offlineReportInput').value,'synthetic input');
  assert.equal(f.get('offlineReportResult').hidden,true);
  assert.match(f.get('offlineReportStatus').textContent,/HTTP 403|Invalid report response/);
  assert.equal(f.get('offlineReportRun').disabled,false);
  assert.equal(f.get('offlineReportInput').disabled,false);
 }
});

test('offline report rejects oversized UTF-8 input before request',async()=>{
 const f=reportFixture(null);
 f.get('offlineReportInput').value='é'.repeat(1048577);
 await f.submit();
 assert.equal(f.calls.length,0);
 assert.match(f.get('offlineReportStatus').textContent,/2 MiB/);
 assert.equal(f.get('offlineReportResult').hidden,true);
});


// Execute the manual notes panel script with a minimal DOM and synthetic API.
function notesFixture(initialFailure=false) {
 const start=source.indexOf('const manualNotesForm=');
 const end=source.indexOf('const offlineReportForm=',start);
 assert.ok(start>=0&&end>start);
 const ids=new Map(),calls=[];
 class Element {
  constructor(tag='div'){this.tag=tag;this.children=[];this.value='';this.textContent='';this.disabled=false}
  setAttribute(){}
  append(...nodes){for(const n of nodes){n.parent=this;this.children.push(n)}}
  appendChild(n){this.append(n)}
  replaceChildren(){this.children=[]}
  remove(){this.parent.children=this.parent.children.filter(n=>n!==this)}
  querySelectorAll(selector){const tags=selector.split(',').map(s=>s.trim());return this.children.flatMap(n=>[...(tags.includes(n.tag)?[n]:[]),...n.querySelectorAll(selector)])}
  querySelector(selector){return this.querySelectorAll(selector)[0]}
 }
 const document={getElementById(id){if(!ids.has(id))ids.set(id,new Element());return ids.get(id)},createElement:tag=>new Element(tag)};
 let records=[{name:'Original',description:'Synthetic note'}],fail=initialFailure,confirmed=true;
 const fetch=async(url,options)=>{
  assert.equal(url,'/api/manual-profile-notes');
  assert.equal(options.cache,'no-store');
  calls.push({url,options});
  if(fail)return {ok:false,status:400};
  if(options.method==='PUT'){
   assert.equal(options.headers['Content-Type'],'application/json');
   assert.equal(options.headers['X-Helper-Metadata'],'1');
   records=JSON.parse(options.body);
   return {ok:true,json:async()=>({ok:true,count:records.length})};
  }
  return {ok:true,json:async()=>({ok:true,records:JSON.parse(JSON.stringify(records))})};
 };
 vm.runInContext(source.slice(start,end),vm.createContext({document,fetch,TextEncoder,confirm:()=>confirmed}));
 const get=id=>document.getElementById(id);
 return {get,calls,records:()=>records,settle:()=>new Promise(resolve=>setImmediate(resolve)),submit:()=>get('manualNotesForm').onsubmit({preventDefault(){}}),setFail:v=>fail=v,setConfirm:v=>confirmed=v};
}

test('manual notes load, add, edit, remove and save local descriptions',async()=>{
 const f=notesFixture();await f.settle();
 const rows=f.get('manualNotesRows');
 assert.equal(rows.children[0].children[0].value,'Original');
 assert.equal(f.get('manualNotesSave').disabled,false);
 f.get('manualNotesAdd').onclick();
 const draft=rows.children[1];
 draft.children[0].value='Second';draft.children[1].value='یادداشت آزمایشی';
 draft.children[1].oninput();
 rows.children[0].children[0].value='Edited';
 rows.children[0].children[0].oninput();
 await f.submit();
 assert.deepEqual(f.records(),[{name:'Edited',description:'Synthetic note'},{name:'Second',description:'یادداشت آزمایشی'}]);
 rows.children[0].children[2].onclick();await f.submit();
 assert.deepEqual(f.records(),[{name:'Second',description:'یادداشت آزمایشی'}]);
 f.get('manualNotesReload').onclick();await f.settle();
 assert.equal(rows.children.length,1);
 assert.equal(rows.children[0].children[0].value,'Second');
});

test('manual notes rejects duplicate names and oversized UTF-8 descriptions',async()=>{
 const f=notesFixture();await f.settle();
 const rows=f.get('manualNotesRows');
 f.get('manualNotesAdd').onclick();
 const draft=rows.children[1];
 draft.children[0].value=' original ';
 await f.submit();
 assert.equal(f.calls.length,1);
 assert.match(f.get('manualNotesStatus').textContent,/Invalid or duplicate/);
 draft.children[0].value='Second';draft.children[1].value='é'.repeat(513);
 await f.submit();
 assert.equal(f.calls.length,1);
});

test('manual notes retains unsaved edits on cancellation and request failure',async()=>{
 const f=notesFixture();await f.settle();
 const row=f.get('manualNotesRows').children[0];
 row.children[0].value='Unsaved';row.children[0].oninput();
 f.setConfirm(false);
 f.get('manualNotesReload').onclick();await f.settle();await f.submit();
 assert.equal(f.calls.length,1);
 assert.equal(row.children[0].value,'Unsaved');
 f.setConfirm(true);f.setFail(true);await f.submit();
 assert.match(f.get('manualNotesStatus').textContent,/HTTP 400/);
 assert.equal(row.children[0].value,'Unsaved');
 assert.equal(f.get('manualNotesSave').disabled,false);
 assert.equal(f.records()[0].name,'Original');
});

test('manual notes cannot overwrite records after initial load failure',async()=>{
 const f=notesFixture(true);await f.settle();
 assert.equal(f.get('manualNotesSave').disabled,true);
 assert.equal(f.get('manualNotesAdd').disabled,true);
 await f.submit();assert.equal(f.calls.length,1);
 f.setFail(false);f.get('manualNotesReload').onclick();await f.settle();
 assert.equal(f.get('manualNotesSave').disabled,false);
 assert.equal(f.get('manualNotesRows').children.length,1);
});
