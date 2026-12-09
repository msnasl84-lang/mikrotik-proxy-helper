package main

import (
 "context"
 "net/http"
 "net/http/httptest"
 "os"
 "os/exec"
 "path/filepath"
 "testing"
 "time"

 "github.com/OWNER/mikrotik-proxy-helper/internal/manualprofile"
 "github.com/OWNER/mikrotik-proxy-helper/internal/subscriptionstore"
)

// This harness serves only local metadata handlers, not the application's
// operational startup, health loop, or connection management routes.
func TestLocalMetadataBrowser(t *testing.T) {
 if os.Getenv("RND_LOCAL_BROWSER_TEST") != "1" {
  t.Skip("opt-in browser test requires Node and Playwright Chromium")
 }
 dir := t.TempDir()
 app := &App{
  cfg: Config{AuthUser:"test", AuthPassword:"synthetic-password"},
  subscriptions: subscriptionstore.New(filepath.Join(dir,"subscriptions.json")),
  manualProfiles: manualprofile.New(filepath.Join(dir,"notes.json")),
 }
 mux := http.NewServeMux()
 app.registerLocalRoutes(mux)
 server := httptest.NewServer(mux)
 defer server.Close()
 ctx,cancel := context.WithTimeout(context.Background(),90*time.Second)
 defer cancel()
 cmd := exec.CommandContext(ctx,"node","-e",localBrowserScript,server.URL)
 output,err := cmd.CombinedOutput()
 if err != nil { t.Fatalf("browser test failed: %v\n%s",err,output) }
 t.Log(string(output))
}

const localBrowserScript = `
const assert = require('node:assert/strict');
const { chromium } = require('playwright');
const origin = process.argv[1];
(async()=>{
 const browser = await chromium.launch({headless:true});
 try {
  // Separate request contexts do not inherit the authenticated page session.
  for (const credentials of [undefined,{username:'test',password:'incorrect-test-password'},{username:'wrong-test-user',password:'synthetic-password'}]) {
   const probe = await browser.newContext({httpCredentials:credentials,serviceWorkers:'block'});
   try {
    for (const route of ['/','/api/subscription-metadata','/api/manual-profile-notes']) {
     const response = await probe.request.get(origin+route,{maxRedirects:0});
     assert.equal(response.status(),401,route);
     assert.match(response.headers()['www-authenticate'],/^Basic /);
    }
    for (const route of ['/api/subscription-metadata','/api/manual-profile-notes']) {
     const response = await probe.request.put(origin+route,{headers:{'Content-Type':'application/json','X-Helper-Metadata':'1'},data:[]});
     assert.equal(response.status(),401,route);
    }
    const report = await probe.request.post(origin+'/api/subscription-report',{headers:{'Content-Type':'text/plain','X-Helper-Metadata':'1'},data:'synthetic invalid sample'});
    assert.equal(report.status(),401);
   } finally { await probe.close(); }
  }
  console.log('Unauthenticated and incorrect credential requests rejected');
  const context = await browser.newContext({
   httpCredentials:{username:'test',password:'synthetic-password'},
   serviceWorkers:'block'
  });
  await context.route('**/*', route => {
   if(new URL(route.request().url()).origin!==origin) return route.abort();
   return route.continue();
  });
  const page = await context.newPage();
  page.on('dialog', d=>d.accept());
  const response = await page.goto(origin);
  assert.equal(response.status(),200);
  assert.match(await page.locator('#previewScope').textContent(),/not integrated/);
  for (const heading of ['Local Subscription Records','Offline Parser Report','Manual Profile Notes (descriptive only)','Existing Operational Profiles']) {
   assert.equal(await page.getByRole('heading',{name:heading,exact:true}).count(),1,heading);
  }
  assert.equal(await page.getByText('Basic Structure (not validated)',{exact:true}).count(),1);
  assert.match(await page.locator('#subscriptionNames').locator('..').textContent(),/not encrypted at rest/);
  console.log('Preview scope and local versus operational labels verified');
  await page.locator('#manualNotesAdd').click();
  const row = page.locator('#manualNotesRows > div').last();
  await row.locator('input').fill('Browser sample');
  await row.locator('textarea').fill('Synthetic description');
  await page.locator('#manualNotesSave').click();
  await page.waitForFunction(()=>document.querySelector('#manualNotesStatus').textContent==='1 note(s) saved');
  await page.reload();
  await page.waitForFunction(()=>document.querySelector('#manualNotesRows input')?.value==='Browser sample');
  assert.equal(await page.locator('#manualNotesRows textarea').inputValue(),'Synthetic description');
  await page.locator('#offlineReportInput').fill('not a link');
  await page.locator('#offlineReportRun').click();
  await page.waitForFunction(()=>document.querySelector('#offlineReportStatus').textContent==='Document rejected by parser.');
  assert.equal(await page.locator('#offlineReportInvalid').textContent(),'1');
  await page.locator('#manualNotesAdd').click();
  const duplicate = page.locator('#manualNotesRows > div').last();
  await duplicate.locator('input').fill('browser sample');
  await duplicate.locator('textarea').fill('Duplicate');
  await page.locator('#manualNotesSave').click();
  await page.waitForFunction(()=>document.querySelector('#manualNotesStatus').textContent==='Invalid or duplicate note');
  const missingHeader = await page.evaluate(async()=> (await fetch('/api/manual-profile-notes',{method:'PUT',headers:{'Content-Type':'application/json'},body:'[]'})).status);
  assert.equal(missingHeader,415);
  const persisted = await page.evaluate(async()=> (await fetch('/api/manual-profile-notes')).json());
  assert.deepEqual(persisted.records,[{name:'Browser sample',description:'Synthetic description'}]);
  await duplicate.locator('input').fill('Other sample');
  await duplicate.locator('textarea').fill('é'.repeat(513));
  await page.locator('#manualNotesSave').click();
  assert.equal(await page.locator('#manualNotesStatus').textContent(),'Invalid or duplicate note');
  assert.equal(await duplicate.locator('textarea').inputValue(),'é'.repeat(513));
  const afterInvalid = await page.evaluate(async()=> (await fetch('/api/manual-profile-notes')).json());
  assert.deepEqual(afterInvalid.records,persisted.records);
  await duplicate.locator('button').click();
  console.log('Manual notes duplicate and UTF-8 rejection checks passed');
  await page.locator('#manualNotesRows button').click();
  await page.locator('#manualNotesSave').click();
  await page.waitForFunction(()=>document.querySelector('#manualNotesStatus').textContent==='0 note(s) saved');
  await page.waitForFunction(()=>document.querySelector('#subscriptionMetadataStatus').textContent==='0 saved record(s)');
  const draft = page.locator('#subscriptionDraftRows > div').first();
  await draft.locator('input').nth(0).fill('Browser metadata');
  await draft.locator('input').nth(1).fill('https://example.invalid/sample');
  await page.locator('#subscriptionAddSingle').click();
  await page.waitForFunction(()=>document.querySelector('#subscriptionMetadataStatus').textContent==='1 saved record(s)');
  const saved = page.locator('#subscriptionNames li');
  assert.match(await saved.textContent(),/Browser metadata/);
  assert.equal((await saved.textContent()).includes('example.invalid'),false);
  await saved.getByRole('button',{name:'Edit',exact:true}).click();
  assert.equal(await page.locator('#subscriptionEditURL').inputValue(),'');
  await page.locator('#subscriptionEditName').fill('Renamed metadata');
  await page.locator('#subscriptionEditForm').evaluate(form=>form.requestSubmit());
  await page.waitForFunction(()=>document.querySelector('#subscriptionNames li')?.textContent.includes('Renamed metadata'));
  await page.reload();
  await page.waitForFunction(()=>document.querySelector('#subscriptionNames li')?.textContent.includes('Renamed metadata'));
  const rejectedDraft = page.locator('#subscriptionDraftRows > div').first();
  await rejectedDraft.locator('input').nth(0).fill('Invalid sample');
  await rejectedDraft.locator('input').nth(1).fill('not-a-url');
  const invalidResponse = page.waitForResponse(r=>r.url()===origin+'/api/subscription-metadata' && r.request().method()==='POST');
  await page.locator('#subscriptionAddSingle').click();
  assert.equal((await invalidResponse).status(),400);
  await page.waitForFunction(()=>document.querySelector('#subscriptionMetadataStatus').textContent.includes('HTTP 400'));
  assert.equal(await rejectedDraft.locator('input').nth(0).inputValue(),'Invalid sample');
  assert.equal(await rejectedDraft.locator('input').nth(1).inputValue(),'not-a-url');
  await rejectedDraft.locator('input').nth(0).fill('Renamed metadata');
  await rejectedDraft.locator('input').nth(1).fill('https://example.invalid/duplicate');
  const duplicateResponse = page.waitForResponse(r=>r.url()===origin+'/api/subscription-metadata' && r.request().method()==='POST');
  await page.locator('#subscriptionAddSingle').click();
  assert.equal((await duplicateResponse).status(),400);
  await page.waitForFunction(()=>document.querySelector('#subscriptionMetadataStatus').textContent.includes('HTTP 400'));
  const rejectedMutation = await page.evaluate(async()=> (await fetch('/api/subscription-metadata',{method:'PUT',headers:{'Content-Type':'application/json'},body:'[]'})).status);
  assert.equal(rejectedMutation,415);
  const namesAfterRejection = await page.evaluate(async()=> (await fetch('/api/subscription-metadata')).json());
  assert.deepEqual(namesAfterRejection.names,['Renamed metadata']);
  await page.reload();
  await page.waitForFunction(()=>document.querySelector('#subscriptionNames li')?.textContent.includes('Renamed metadata'));
  assert.equal(await page.locator('#subscriptionNames li').count(),1);
  console.log('Subscription metadata invalid and duplicate rejection checks passed');
  await page.locator('#subscriptionNames li').getByRole('button',{name:'Delete',exact:true}).click();
  await page.waitForFunction(()=>document.querySelector('#subscriptionMetadataStatus').textContent==='0 saved record(s)');
  await page.reload();
  await page.waitForFunction(()=>document.querySelector('#subscriptionMetadataStatus').textContent==='0 saved record(s)');
  assert.equal(await page.locator('#subscriptionNames li').count(),0);
  console.log('Local subscription metadata add/edit/reload/delete browser checks passed');
  await context.close();
  console.log('Local notes save/reload/delete and offline rejection browser checks passed');
 } finally { await browser.close(); }
})().catch(err=>{console.error(err);process.exitCode=1});
`
