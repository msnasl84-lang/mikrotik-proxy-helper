package main

import (
	"io"
	"net/http"
)

const page = `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>MikroTik Proxy Helper</title><style>
:root{color-scheme:dark;--bg:#0b1016;--panel:#121a23;--line:#293443;--text:#edf3f8;--muted:#98a8b8;--cyan:#67e8f9;--green:#4ade80;--yellow:#facc15;--red:#fb7185}*{box-sizing:border-box}body{font-family:system-ui,-apple-system,Segoe UI,sans-serif;max-width:1120px;margin:0 auto;padding:28px 18px 50px;background:var(--bg);color:var(--text)}h1{margin:0 0 18px}.cards{display:grid;grid-template-columns:repeat(3,1fr);gap:12px;margin-bottom:18px}.card,.panel{background:var(--panel);border:1px solid var(--line);border-radius:12px;padding:16px}.label{font-size:.78rem;color:var(--muted);text-transform:uppercase}.value{margin-top:6px;font-weight:700;color:var(--cyan)}.toolbar{display:flex;gap:10px;flex-wrap:wrap;margin:18px 0}button{border:1px solid #42536a;border-radius:8px;background:#1c2a3a;color:var(--text);padding:9px 14px;cursor:pointer;font-weight:650}button:hover{background:#26384d}button:disabled{opacity:.5;cursor:not-allowed}button.busy{cursor:progress}table{width:100%;border-collapse:collapse}th,td{padding:11px 9px;border-bottom:1px solid var(--line);text-align:left}th{color:var(--muted);font-size:.85rem}.selected{background:#102a25}.ok{color:var(--green)}.warn{color:var(--yellow)}.bad{color:var(--red)}#log{height:235px;overflow:auto;white-space:pre-wrap;margin:0;background:#080c11;border:1px solid var(--line);border-radius:8px;padding:12px;color:#cbd5e1;font:13px/1.55 ui-monospace,SFMono-Regular,Consolas,monospace}.panel-head{display:flex;align-items:center;justify-content:space-between;margin-bottom:12px}.panel-head h2{margin:0;font-size:1.15rem}.small{font-size:.84rem;color:var(--muted)}@media(max-width:720px){.cards{grid-template-columns:1fr}table{display:block;overflow-x:auto}}
</style></head><body><h1>MikroTik Proxy Helper</h1><p id="previewScope" class="small">R&amp;D preview: local metadata and offline reporting are separate from existing operational controls. New R&amp;D runtime modules are not integrated.</p><p class="small">Helper version: <span id="helperVersion">Unknown</span> · <span id="statusUpdated">Status not loaded</span> · <span id="statusFreshness" class="warn" role="status">Waiting for API</span></p><section class="cards"><div class="card"><div class="label">Router mode</div><div class="value" id="mode">Loading…</div></div><div class="card"><div class="label">Health</div><div class="value" id="health">Loading…</div></div><div class="card"><div class="label">Latency</div><div class="value" id="latency">—</div></div></section><div class="toolbar"><button data-mode="vless">Enable VLESS</button><button data-mode="blocked">Disable VLESS</button><button data-mode="direct">Direct WAN</button></div><div class="toolbar"><button id="refresh">Refresh subscription</button><button id="test">Test active tunnel</button><button id="testAll">Test all tunnels</button><button id="cancelTest">Cancel current test</button></div><section class="panel"><div class="panel-head"><h2>Service state</h2><span class="small" id="services">Waiting for RouterOS status…</span></div></section><section class="panel" style="margin-top:18px"><div class="panel-head"><h2>Local Subscription Records</h2></div><p class="small">Local records only. These records do not supply the existing operational subscription refresh or profile list. Saving does not download or activate subscriptions. URLs are stored locally, not encrypted at rest; use synthetic samples in this preview. Saved URLs are not displayed. Edit or delete individual saved records. Use the draft below to add records or explicitly replace the entire list.</p><ul id="subscriptionNames"></ul><form id="subscriptionEditForm" autocomplete="off" hidden><p class="small" id="subscriptionEditing"></p><div class="toolbar"><input id="subscriptionEditName" aria-label="New subscription name" required maxlength="128"><input id="subscriptionEditURL" type="password" aria-label="Replacement URL" placeholder="Leave blank to keep saved URL" maxlength="4096" autocomplete="off"><button type="submit">Save changes</button><button id="subscriptionCancelEdit" type="button">Cancel</button></div></form><form id="subscriptionMetadataForm" autocomplete="off"><div id="subscriptionDraftRows"></div><div class="toolbar"><button type="button" id="subscriptionAddRow">Add subscription</button><button type="button" id="subscriptionAddSingle">Save single record</button><button type="submit" id="subscriptionSave">Save / replace list</button><button type="button" id="subscriptionReload">Reload names</button><button type="button" id="subscriptionClear">Delete all saved records</button></div></form><p class="small" id="subscriptionMetadataStatus" role="status"></p></section><section class="panel" style="margin-top:18px"><div class="panel-head"><h2>Offline Parser Report</h2></div><p class="small">Inspect synthetic sample content only. This reports parser classifications, not connectivity or compatibility. Input is sent to the local Helper for analysis and is not saved by this endpoint.</p><form id="offlineReportForm" autocomplete="off"><label for="offlineReportInput">Sample content</label><textarea id="offlineReportInput" rows="4" maxlength="2097152" autocomplete="off" spellcheck="false" style="display:block;width:100%;box-sizing:border-box" placeholder="Paste synthetic sample text"></textarea><div class="toolbar"><button type="submit" id="offlineReportRun">Analyze sample</button><button type="button" id="offlineReportClear">Clear</button></div></form><p class="small" id="offlineReportStatus" role="status"></p><div id="offlineReportResult" hidden><dl><dt>Invalid documents</dt><dd id="offlineReportInvalid">0</dd><dt>Basic Structure (not validated)</dt><dd id="offlineReportBasic">0</dd><dt>Needs Review</dt><dd id="offlineReportReview">0</dd><dt>Unknown Protocol</dt><dd id="offlineReportUnknown">0</dd></dl></div></section><section class="panel" style="margin-top:18px"><div class="panel-head"><h2>Manual Profile Notes (descriptive only)</h2></div><p class="small">Local descriptive records only. Notes do not create executable profiles or modify the existing profile list. Do not enter credentials or connection configurations. Save replaces the entire notes list.</p><form id="manualNotesForm" autocomplete="off"><div id="manualNotesRows"></div><div class="toolbar"><button type="button" id="manualNotesAdd" disabled>Add note</button><button type="submit" id="manualNotesSave" disabled>Save notes</button><button type="button" id="manualNotesReload">Reload notes</button></div></form><p class="small" id="manualNotesStatus" role="status"></p></section><section class="panel" style="margin-top:18px"><div class="panel-head"><h2>Existing Operational Profiles</h2><span class="small" id="count"></span></div><p class="small">This list belongs to the existing operational workflow, not Local Subscription Records or Manual Profile Notes. Status and latency show the last isolated profile test, not the active tunnel. Results may predate a WAN change.</p><p class="small" dir="rtl">اطلاعات IP با Test یا Test all tunnels بررسی می‌شود. IP سرور حاصل DNS است؛ IP خروجی و کشور از مسیر همان کانفیگ دریافت می‌شوند. کشور موقعیت تقریبی IP است، نه محل فیزیکی قطعی سرور.</p><p class="small bad" id="subscriptionError"></p><div class="toolbar"><label for="profileSearch">Search</label><input id="profileSearch" type="search" placeholder="Name, host, port, protocol" maxlength="256"><label for="profileSupport">Support</label><select id="profileSupport"><option value="all">All</option><option value="supported">Supported</option><option value="unsupported">Unsupported</option></select><label for="profileHealth">Last test</label><select id="profileHealth"><option value="all">All</option><option value="healthy">Healthy</option><option value="unhealthy">Unhealthy</option><option value="untested">Untested</option><option value="other">Other result</option></select><label for="profileSort">Sort by</label><select id="profileSort"><option value="original">Original order</option><option value="name">Name</option><option value="latency">Latency (TTFB)</option><option value="health">Last test status</option><option value="protocol">Protocol</option><option value="country">Exit country</option></select><label for="profileSortDirection">Direction</label><select id="profileSortDirection"><option value="asc">Ascending</option><option value="desc">Descending</option></select><button id="resetProfileFilters" type="button">Reset filters and sorting</button><label><input type="checkbox" id="rememberTableView"> Remember table view on this browser</label><span id="tablePreferenceStatus" class="small" role="status"></span></div><table><thead><tr><th>Name</th><th>Endpoint</th><th>Protocol</th><th dir="rtl">IP سرور</th><th dir="rtl">IP خروجی</th><th dir="rtl">کشور خروجی</th><th>Supported</th><th>Last isolated test</th><th>Latency (TTFB)</th><th>Action</th></tr></thead><tbody id="profiles"></tbody></table></section><section class="panel" style="margin-top:18px"><div class="panel-head"><h2>Operation log</h2><button id="clear">Clear log</button></div><div class="toolbar"><label for="logFilter">Filter: </label><select id="logFilter"><option value="all">All</option><option value="info">Info</option><option value="ok">Success</option><option value="bad">Errors</option></select><span class="small" id="logCount">0 entries</span></div><pre id="log" aria-live="polite"></pre></section><script>
const logBox=document.getElementById('log');
const metadataRows=document.getElementById('subscriptionDraftRows');
const metadataStatus=document.getElementById('subscriptionMetadataStatus');
let metadataBusy=false;
function addMetadataRow(){
 if(metadataRows.children.length>=64)return;
 const row=document.createElement('div');row.className='toolbar';
 const name=document.createElement('input');name.type='text';name.placeholder='Subscription name';name.setAttribute('aria-label','Subscription name');name.required=true;name.maxLength=128;
 const url=document.createElement('input');url.type='password';url.placeholder='Subscription URL';url.setAttribute('aria-label','Subscription URL');url.autocomplete='off';url.required=true;url.maxLength=4096;
 const remove=document.createElement('button');remove.type='button';remove.textContent='Remove draft';remove.onclick=()=>row.remove();
 row.append(name,url,remove);metadataRows.appendChild(row);
}
async function metadataRequest(method,entries){
 const options={method,cache:'no-store'};
 if(method==='PUT'||method==='POST'){options.headers={'Content-Type':'application/json','X-Helper-Metadata':'1'};options.body=JSON.stringify(entries)}
 const response=await fetch('/api/subscription-metadata',options);
 if(!response.ok)throw new Error('Metadata request failed (HTTP '+response.status+')');
 return response.json();
}
async function loadMetadataNames(){
 const data=await metadataRequest('GET');
 const list=document.getElementById('subscriptionNames');list.replaceChildren();
 for(const name of data.names){const li=document.createElement('li');li.textContent=name;const edit=document.createElement('button');edit.type='button';edit.textContent='Edit';edit.style.marginLeft='8px';edit.onclick=()=>beginMetadataEdit(name);const remove=document.createElement('button');remove.type='button';remove.textContent='Delete';remove.style.marginLeft='6px';remove.onclick=()=>{if(metadataBusy||!confirm('Delete this saved record?'))return;metadataAction(async()=>{await metadataRequest('POST',{action:'delete',previous_name:name});cancelMetadataEdit();await loadMetadataNames()})};li.append(edit,remove);list.appendChild(li)}
 metadataStatus.textContent=data.names.length+' saved record(s)';
}
async function metadataAction(work){
 if(metadataBusy)return;metadataBusy=true;
 for(const button of document.querySelectorAll('#subscriptionMetadataForm button, #subscriptionEditForm button, #subscriptionNames button'))button.disabled=true;
 try{await work()}catch(e){metadataStatus.textContent=e.message}
 finally{metadataBusy=false;for(const button of document.querySelectorAll('#subscriptionMetadataForm button, #subscriptionEditForm button, #subscriptionNames button'))button.disabled=false}
}
document.getElementById('subscriptionAddRow').onclick=addMetadataRow;
document.getElementById('subscriptionReload').onclick=()=>metadataAction(loadMetadataNames);
document.getElementById('subscriptionMetadataForm').onsubmit=e=>{
 e.preventDefault();
 const entries=Array.from(metadataRows.children,row=>{const inputs=row.querySelectorAll('input');return {name:inputs[0].value.trim(),url:inputs[1].value.trim()}});
 if(!entries.length){metadataStatus.textContent='Add at least one record or use Delete all.';return}
 if(!confirm('Replace all saved subscription records with these drafts?'))return;
 metadataAction(async()=>{await metadataRequest('PUT',entries);metadataRows.replaceChildren();addMetadataRow();await loadMetadataNames()});
};
document.getElementById('subscriptionClear').onclick=()=>{
 if(!confirm('Delete all locally saved subscription records?'))return;
 metadataAction(async()=>{await metadataRequest('PUT',[]);metadataRows.replaceChildren();addMetadataRow();await loadMetadataNames()});
};
let metadataEditingName=null;
const metadataEditForm=document.getElementById('subscriptionEditForm');
function cancelMetadataEdit(){metadataEditingName=null;metadataEditForm.reset();metadataEditForm.hidden=true}
function beginMetadataEdit(name){if(metadataBusy)return;metadataEditingName=name;document.getElementById('subscriptionEditing').textContent='Editing: '+name;document.getElementById('subscriptionEditName').value=name;document.getElementById('subscriptionEditURL').value='';metadataEditForm.hidden=false;document.getElementById('subscriptionEditName').focus()}
document.getElementById('subscriptionCancelEdit').onclick=cancelMetadataEdit;
metadataEditForm.onsubmit=e=>{
 e.preventDefault();if(metadataBusy||metadataEditingName===null)return;
 const input={action:'edit',previous_name:metadataEditingName,name:document.getElementById('subscriptionEditName').value.trim(),url:document.getElementById('subscriptionEditURL').value.trim()};
 if(!input.name){metadataStatus.textContent='Name is required';return}
 metadataAction(async()=>{await metadataRequest('POST',input);cancelMetadataEdit();await loadMetadataNames()});
};
document.getElementById('subscriptionAddSingle').onclick=()=>{
 if(metadataBusy)return;
 if(metadataRows.children.length!==1){metadataStatus.textContent='Keep exactly one draft to add a single record.';return}
 const inputs=metadataRows.children[0].querySelectorAll('input');
 if(!inputs[0].reportValidity()||!inputs[1].reportValidity())return;
 const input={action:'add',name:inputs[0].value.trim(),url:inputs[1].value.trim()};
 if(!input.name||!input.url){metadataStatus.textContent='Name and URL are required';return}
 metadataAction(async()=>{await metadataRequest('POST',input);metadataRows.replaceChildren();addMetadataRow();await loadMetadataNames()});
};
addMetadataRow();metadataAction(loadMetadataNames);

const logEntries=[];const maxLogEntries=500;const maxLogMessageLength=2048;
function renderLog(){const filter=document.getElementById('logFilter').value;const visible=logEntries.filter(e=>filter==='all'||filter===e.kind);logBox.textContent=visible.map(e=>e.text).join('\n');logBox.scrollTop=logBox.scrollHeight;text('logCount',visible.length+' / '+logEntries.length+' entries')}
let logRenderPending=false;
function scheduleLogRender(){if(logRenderPending)return;logRenderPending=true;requestAnimationFrame(()=>{logRenderPending=false;renderLog()})}
document.getElementById('logFilter').onchange=renderLog;
function line(message,kind='info'){const t=new Date().toLocaleTimeString();kind=kind==='ok'||kind==='bad'?kind:'info';const mark=kind==='ok'?'OK':kind==='bad'?'ERROR':'INFO';const value=String(message);logEntries.push({kind,text:'['+t+'] ['+mark+'] '+value.slice(0,maxLogMessageLength)+(value.length>maxLogMessageLength?'…':'')});if(logEntries.length>maxLogEntries)logEntries.shift();scheduleLogRender()}
function text(id,value){document.getElementById(id).textContent=value}
function healthClass(status){return status==='healthy'?'ok':status==='unhealthy'?'bad':'warn'}
function failureDetails(details){if(!details)return '';const code=details.error_code||'';const message=details.error_message||details.error||'';if(code&&message)return code+': '+message;return message||code}
async function request(path,options={}){const response=await fetch(path,options);let data;try{data=await response.json()}catch{throw new Error('HTTP '+response.status)}if(!response.ok||data.ok===false){const detail=failureDetails(data.details);throw new Error(data.message+(detail?': '+detail:''))}return data}
let lastStatusReceipt=0;let statusRequestFailed=false;
function updateStatusFreshness(){const el=document.getElementById('statusFreshness');const age=lastStatusReceipt?Math.max(0,Math.floor((Date.now()-lastStatusReceipt)/1000)):0;const message=statusRequestFailed?'API unavailable — displayed data may be outdated':!lastStatusReceipt?'Waiting for API':age>=15?'Status outdated ('+age+' s since receipt)':'API status received ('+age+' s ago)';el.textContent=message;el.className=statusRequestFailed||!lastStatusReceipt||age>=15?'warn':'ok'}
async function loadStatus(){try{const data=await request('/api/status');const state=data.state;const router=data.router||{};text('helperVersion',data.version||'Unknown');text('mode',router.mode||'unknown');text('services','Xray: '+(router.xray||'unknown')+' · tun2socks: '+(router.tun2socks||'unknown')+' · route: '+(router.route||'unknown'));const h=document.getElementById('health');h.textContent=state.health.status;h.className='value '+healthClass(state.health.status);text('latency',state.health.latency_ms?state.health.latency_ms+' ms':'—');text('subscriptionError',data.subscription_error?'Subscription refresh failed: '+data.subscription_error:'');renderProfiles(Array.isArray(data.profiles)?data.profiles:[],state.selected_profile,router.active_profile||state.active_profile,data.last_tests||{});lastStatusReceipt=Date.now();statusRequestFailed=false;text('statusUpdated','Status received: '+new Date(lastStatusReceipt).toLocaleTimeString());updateStatusFreshness();return data}catch(e){statusRequestFailed=true;updateStatusFreshness();throw e}}
const sleep=ms=>new Promise(resolve=>setTimeout(resolve,ms));
let statusRefreshRunning=false;
async function refreshStatusSilently(){if(statusRefreshRunning)return;statusRefreshRunning=true;try{await loadStatus()}catch{}finally{statusRefreshRunning=false}}
async function waitForMode(mode,timeoutMS=45000){const deadline=Date.now()+timeoutMS;let lastError;while(Date.now()<deadline){try{const data=await loadStatus();if((data.router||{}).mode===mode)return data}catch(e){lastError=e}await sleep(1500)}throw lastError||new Error('Timed out waiting for RouterOS mode '+mode)}
function countryName(code){try{return new Intl.DisplayNames(['fa'],{type:'region'}).of(code)+' ('+code+')'}catch(e){return code}}
let profileView=null;
const tablePreferenceKey='helper.ui.table.v1';const tablePreferenceFields={profileSupport:['all','supported','unsupported'],profileHealth:['all','healthy','unhealthy','untested','other'],profileSort:['original','name','latency','health','protocol','country'],profileSortDirection:['asc','desc']};
function saveTablePreferences(){const status=document.getElementById('tablePreferenceStatus');try{if(!document.getElementById('rememberTableView').checked){localStorage.removeItem(tablePreferenceKey);status.textContent='Not saved';return}const prefs={};for(const id of Object.keys(tablePreferenceFields))prefs[id]=document.getElementById(id).value;localStorage.setItem(tablePreferenceKey,JSON.stringify(prefs));status.textContent='Saved on this browser'}catch{status.textContent='Browser storage unavailable'}}
function restoreTablePreferences(){try{const raw=localStorage.getItem(tablePreferenceKey);if(!raw)return;const prefs=JSON.parse(raw);if(!prefs||typeof prefs!=='object'||Array.isArray(prefs))return;for(const [id,allowed] of Object.entries(tablePreferenceFields)){if(allowed.includes(prefs[id]))document.getElementById(id).value=prefs[id]}document.getElementById('rememberTableView').checked=true;text('tablePreferenceStatus','Saved on this browser')}catch{text('tablePreferenceStatus','Saved preferences unavailable')}}
restoreTablePreferences();document.getElementById('rememberTableView').addEventListener('change',saveTablePreferences);
function refreshProfileView(){if(profileView)renderProfiles(...profileView)}
let profileSearchTimer;
document.getElementById('profileSearch').addEventListener('input',()=>{clearTimeout(profileSearchTimer);profileSearchTimer=setTimeout(refreshProfileView,150)});
for(const id of Object.keys(tablePreferenceFields))document.getElementById(id).addEventListener('change',()=>{saveTablePreferences();refreshProfileView()});
document.getElementById('resetProfileFilters').onclick=()=>{document.getElementById('profileSearch').value='';document.getElementById('profileSupport').value='all';document.getElementById('profileHealth').value='all';document.getElementById('profileSort').value='original';document.getElementById('profileSortDirection').value='asc';saveTablePreferences();refreshProfileView()};
function sortProfileRows(rows,lastTests,key,direction){if(key==='original')return rows;const sign=direction==='desc'?-1:1;const value=p=>{const r=lastTests[p.id];switch(key){case 'name':return p.name||null;case 'protocol':return p.scheme?p.scheme+'/'+(p.type||'raw'):null;case 'country':return r&&r.exit_country?countryName(r.exit_country):null;case 'health':return r&&r.status?r.status:null;case 'latency':return r&&r.status==='healthy'&&Number.isFinite(r.ttfb_ms)&&r.ttfb_ms>0?r.ttfb_ms:null;default:return null}};return rows.map(p=>({p,v:value(p)})).sort((a,b)=>{if(a.v===null||b.v===null)return a.v===b.v?0:a.v===null?1:-1;return sign*(typeof a.v==='number'?a.v-b.v:String(a.v).localeCompare(String(b.v),undefined,{numeric:true,sensitivity:'base'}))}).map(x=>x.p)}
function renderProfiles(profiles,selected,active,lastTests){profileView=[profiles,selected,active,lastTests];const q=document.getElementById('profileSearch').value.trim().toLowerCase();const support=document.getElementById('profileSupport').value;const health=document.getElementById('profileHealth').value;const visible=profiles.filter(p=>{const match=[p.name,p.host,p.port,p.scheme,p.type||'raw',p.host+':'+p.port].some(v=>String(v??'').toLowerCase().includes(q));const supportMatch=support==='all'||(support==='supported'?!!p.supported:!p.supported);const result=lastTests[p.id];const status=!result?'untested':result.status==='healthy'||result.status==='unhealthy'?result.status:'other';return match&&supportMatch&&(health==='all'||health===status)});const body=document.getElementById('profiles');body.replaceChildren();text('count',visible.length+' / '+profiles.length+' profile(s)');if(!visible.length){const row=document.createElement('tr');const cell=document.createElement('td');cell.colSpan=10;cell.textContent=profiles.length?'No profiles match the current filters.':'No profiles available. Check subscription and refresh it.';row.appendChild(cell);body.appendChild(row)}const healthy=Object.values(lastTests).filter(r=>r.status==='healthy'&&r.ttfb_ms>0);const bestLatency=healthy.length?Math.min(...healthy.map(r=>r.ttfb_ms)):0;for(const p of sortProfileRows(visible,lastTests,document.getElementById('profileSort').value,document.getElementById('profileSortDirection').value)){const tr=document.createElement('tr');if(p.id===active)tr.className='selected';for(const value of [p.name,p.host+':'+p.port,p.scheme+'/'+(p.type||'raw')]){const td=document.createElement('td');td.textContent=value;tr.appendChild(td)}const result=lastTests[p.id];const server=document.createElement('td');server.dir='ltr';server.textContent=result&&result.server_ips&&result.server_ips.length?result.server_ips.join(', '):'—';server.title=result?(result.server_ip_error||'Resolved addresses at test time; the connected address may differ'):'بررسی نشده';tr.appendChild(server);const exit=document.createElement('td');exit.dir='ltr';exit.textContent=result&&result.exit_ip?result.exit_ip:'—';exit.title=result?(result.identity_error||'Observed through this profile at test time'):'بررسی نشده';tr.appendChild(exit);const country=document.createElement('td');country.dir='rtl';country.textContent=result&&result.exit_country?countryName(result.exit_country):'—';country.title=result?(result.identity_error||result.exit_country||'بررسی نشده'):'بررسی نشده';tr.appendChild(country);const supported=document.createElement('td');supported.textContent=p.supported?'Yes':'No — '+(p.reason||'unsupported');supported.className=p.supported?'ok':'bad';tr.appendChild(supported);const last=document.createElement('td');last.textContent=result?result.status+' · '+(result.tested_at?new Date(result.tested_at).toLocaleString():'time unknown'):'—';last.className=result?(result.status==='healthy'?'ok':result.status==='unsupported'?'warn':'bad'):'';tr.appendChild(last);const latency=document.createElement('td');if(result&&result.status==='healthy'&&result.ttfb_ms>0){const isBest=result.ttfb_ms===bestLatency;latency.textContent=result.ttfb_ms+' ms'+(isBest?' · Best':'');latency.className=isBest?'ok':''}else{latency.textContent='—'}tr.appendChild(latency);const action=document.createElement('td');const prepareButton=document.createElement('button');prepareButton.textContent=p.id===selected?'Prepared':'Prepare';prepareButton.disabled=!p.supported;prepareButton.onclick=()=>prepare(p,prepareButton);action.appendChild(prepareButton);const activateButton=document.createElement('button');activateButton.textContent=p.id===active?'Active':'Activate';activateButton.style.marginLeft='6px';activateButton.disabled=!p.supported||p.id!==selected||p.id===active;activateButton.onclick=()=>activate(p,activateButton);action.appendChild(activateButton);const testButton=document.createElement('button');testButton.textContent='Test';testButton.style.marginLeft='6px';testButton.disabled=!p.supported;testButton.onclick=()=>testProfile(p,testButton);action.appendChild(testButton);tr.appendChild(action);body.appendChild(tr)}}
async function busy(button,work){button.disabled=true;button.classList.add('busy');const old=button.textContent;button.textContent='Working…';try{await work()}finally{button.disabled=false;button.classList.remove('busy');button.textContent=old}}
async function prepare(profile,button){line('Preparing profile: '+profile.name);await busy(button,async()=>{try{const form=new URLSearchParams({id:profile.id});const r=await request('/api/select',{method:'POST',body:form});line(r.message+' — '+r.details.name+' — '+r.details.endpoint,'ok');await loadStatus()}catch(e){line(e.message,'bad')}})}
async function activate(profile,button){line('Requesting activation: '+profile.name);await busy(button,async()=>{try{const form=new URLSearchParams({id:profile.id});const r=await request('/api/activate',{method:'POST',body:form});line(r.message+' — waiting for RouterOS','ok')}catch(e){line(e.message,'bad')}finally{setTimeout(loadStatus,2500)}})}
async function testProfile(profile,button){line('Testing profile in an isolated Xray: '+profile.name);await busy(button,async()=>{try{const form=new URLSearchParams({id:profile.id});const r=await request('/api/tests/profile',{method:'POST',body:form});line(r.message+' — '+r.details.status+' — TTFB '+r.details.ttfb_ms+' ms','ok')}catch(e){line(e.message,'bad')}finally{await loadStatus()}})}
document.getElementById('refresh').onclick=e=>busy(e.currentTarget,async()=>{line('Downloading subscription…');try{const r=await request('/api/refresh',{method:'POST'});line(r.message+' — profiles found: '+r.details.profiles,'ok');await loadStatus()}catch(e){line(e.message,'bad')}});
document.getElementById('test').onclick=e=>busy(e.currentTarget,async()=>{line('Testing active tunnel…');try{const r=await request('/api/health',{method:'POST'});line(r.message+' — latency: '+r.details.latency_ms+' ms','ok');await loadStatus()}catch(e){line(e.message,'bad');await loadStatus()}});
document.getElementById('testAll').onclick=e=>busy(e.currentTarget,async()=>{line('Starting sequential Test All…');try{const r=await request('/api/tests/all',{method:'POST'});line(r.message+' — '+r.details.profiles+' profiles','ok')}catch(e){line(e.message,'bad')}});
document.getElementById('cancelTest').onclick=e=>busy(e.currentTarget,async()=>{try{const r=await request('/api/tests/cancel',{method:'POST'});line(r.message+' — '+r.details.run_id)}catch(e){line(e.message,'bad')}});
document.getElementById('clear').onclick=()=>{logEntries.length=0;renderLog()};
for(const button of document.querySelectorAll('[data-mode]'))button.onclick=e=>busy(e.currentTarget,async()=>{const mode=e.currentTarget.dataset.mode;if(mode==='direct'&&!confirm('Direct mode bypasses the VPN kill switch. Continue?'))return;try{const form=new URLSearchParams({mode});const r=await request('/api/mode',{method:'POST',body:form});line(r.message+' — '+mode+' — waiting for RouterOS','ok');await waitForMode(mode);line('Router mode applied — '+mode,'ok')}catch(err){line(err.message,'bad');await refreshStatusSilently()}});
const eventStream=new EventSource('/api/events');eventStream.onmessage=async event=>{try{const message=JSON.parse(event.data);if(message.type==='profile-result'){const r=message.data.result;const detail=r.status==='healthy'?' — TTFB '+r.ttfb_ms+' ms':(failureDetails(r)?' — '+failureDetails(r):'');line('['+(message.data.index+1)+'/'+message.data.total+'] '+r.profile_name+' — '+r.status+detail,r.status==='healthy'?'ok':r.status==='unsupported'?'info':'bad');await loadStatus()}else if(message.type==='run-completed'){line('Test All '+message.data.status+' — '+message.data.results.length+' results',message.data.status==='completed'?'ok':'bad')}}catch(e){line('Invalid live event','bad')}};eventStream.onerror=()=>line('Live event stream reconnecting…');
loadStatus().then(()=>line('Helper interface ready','ok')).catch(e=>line(e.message,'bad'));
setInterval(()=>{if(document.visibilityState==='visible'){updateStatusFreshness();refreshStatusSilently()}},5000);
document.addEventListener('visibilitychange',()=>{if(document.visibilityState==='visible'){updateStatusFreshness();refreshStatusSilently()}});

const manualNotesForm=document.getElementById('manualNotesForm');
const manualNotesRows=document.getElementById('manualNotesRows');
const manualNotesStatus=document.getElementById('manualNotesStatus');
const manualNotesAdd=document.getElementById('manualNotesAdd');
const manualNotesSave=document.getElementById('manualNotesSave');
const manualNotesReload=document.getElementById('manualNotesReload');
let manualNotesBusy=false,manualNotesLoaded=false,manualNotesDirty=false;
function manualNotesRow(record={name:'',description:''}){
 if(manualNotesRows.children.length>=64)return;
 const row=document.createElement('div');row.className='toolbar';
 const name=document.createElement('input');name.type='text';name.required=true;name.maxLength=128;name.placeholder='Profile name';name.setAttribute('aria-label','Profile name');name.value=record.name;
 const description=document.createElement('textarea');description.rows=2;description.maxLength=1024;description.placeholder='Description';description.setAttribute('aria-label','Description');description.value=record.description;
 name.oninput=description.oninput=()=>{manualNotesDirty=true};
 const remove=document.createElement('button');remove.type='button';remove.textContent='Remove note';remove.onclick=()=>{if(!manualNotesBusy){row.remove();manualNotesDirty=true}};
 row.append(name,description,remove);manualNotesRows.appendChild(row);
}
function manualNotesLock(busy){
 manualNotesBusy=busy;manualNotesAdd.disabled=manualNotesSave.disabled=busy||!manualNotesLoaded;manualNotesReload.disabled=busy;
 for(const el of manualNotesRows.querySelectorAll('input, textarea, button'))el.disabled=busy;
}
async function manualNotesRequest(method,records){
 const options={method,cache:'no-store'};
 if(method==='PUT'){options.headers={'Content-Type':'application/json','X-Helper-Metadata':'1'};options.body=JSON.stringify(records)}
 const response=await fetch('/api/manual-profile-notes',options);
 if(!response.ok)throw new Error('Notes request failed (HTTP '+response.status+')');
 const data=await response.json();if(data.ok!==true)throw new Error('Invalid notes response');
 return data;
}
async function loadManualNotes(){
 if(manualNotesBusy)return;
 manualNotesLock(true);
 try{
  const data=await manualNotesRequest('GET');
  if(!Array.isArray(data.records)||data.records.length>64||data.records.some(r=>!r||typeof r.name!=='string'||typeof r.description!=='string'))throw new Error('Invalid notes response');
  manualNotesRows.replaceChildren();
  for(const record of data.records)manualNotesRow(record);
  manualNotesLoaded=true;manualNotesDirty=false;
  manualNotesStatus.textContent=data.records.length+' saved note(s)';
 }catch(err){manualNotesStatus.textContent=err.message}
 finally{manualNotesLock(false)}
}
manualNotesAdd.onclick=()=>{if(!manualNotesBusy&&manualNotesLoaded){manualNotesRow();manualNotesDirty=true}};
manualNotesReload.onclick=()=>{if(!manualNotesDirty||confirm('Discard unsaved changes?'))loadManualNotes()};
manualNotesForm.onsubmit=async e=>{
 e.preventDefault();if(manualNotesBusy||!manualNotesLoaded)return;
 const records=Array.from(manualNotesRows.children,row=>({name:row.querySelector('input').value.trim(),description:row.querySelector('textarea').value}));
 const encoder=new TextEncoder(),names=new Set();
 for(const r of records){
  const key=r.name.toLowerCase();
  if(!r.name||encoder.encode(r.name).length>128||encoder.encode(r.description).length>1024||names.has(key)){manualNotesStatus.textContent='Invalid or duplicate note';return}
  names.add(key);
 }
 if(!confirm('Replace the saved notes list with these records?'))return;
 manualNotesLock(true);
 try{const data=await manualNotesRequest('PUT',records);if(data.count!==records.length)throw new Error('Unexpected save response');manualNotesDirty=false;manualNotesStatus.textContent=data.count+' note(s) saved'}
 catch(err){manualNotesStatus.textContent=err.message}
 finally{manualNotesLock(false)}
};
loadManualNotes();

const offlineReportForm=document.getElementById('offlineReportForm');
const offlineReportInput=document.getElementById('offlineReportInput');
const offlineReportStatus=document.getElementById('offlineReportStatus');
const offlineReportResult=document.getElementById('offlineReportResult');
const offlineReportRun=document.getElementById('offlineReportRun');
const offlineReportClear=document.getElementById('offlineReportClear');
let offlineReportBusy=false;
offlineReportClear.onclick=()=>{
 if(offlineReportBusy)return;
 offlineReportInput.value='';offlineReportStatus.textContent='';offlineReportResult.hidden=true;
};
offlineReportForm.onsubmit=async e=>{
 e.preventDefault();
 if(offlineReportBusy)return;
 offlineReportResult.hidden=true;
 const sample=offlineReportInput.value;
 if(new TextEncoder().encode(sample).length>2097152){offlineReportStatus.textContent='Sample exceeds 2 MiB';return}
 offlineReportBusy=true;offlineReportRun.disabled=true;offlineReportClear.disabled=true;offlineReportInput.disabled=true;
 offlineReportStatus.textContent='Analyzing sample…';
 try{
  const response=await fetch('/api/subscription-report',{method:'POST',cache:'no-store',headers:{'Content-Type':'text/plain','X-Helper-Metadata':'1'},body:sample});
  if(!response.ok)throw new Error('Report request failed (HTTP '+response.status+')');
  const report=await response.json();
  const fields=[['invalid','offlineReportInvalid'],['basic_structure','offlineReportBasic'],['needs_review','offlineReportReview'],['unknown_protocol','offlineReportUnknown']];
  for(const [key] of fields){if(!Number.isSafeInteger(report[key])||report[key]<0)throw new Error('Invalid report response')}
  for(const [key,id] of fields){document.getElementById(id).textContent=String(report[key])}
  offlineReportInput.value='';offlineReportResult.hidden=false;
  offlineReportStatus.textContent=report.invalid?'Document rejected by parser.':'Offline classification completed.';
 }catch(err){offlineReportStatus.textContent=err.message||'Report unavailable'}
 finally{offlineReportBusy=false;offlineReportRun.disabled=false;offlineReportClear.disabled=false;offlineReportInput.disabled=false}
};
</script></body></html>`

func (a *App) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" { http.NotFound(w,r); return }
	w.Header().Set("Content-Type","text/html; charset=utf-8")
	_, _ = io.WriteString(w,page)
}
