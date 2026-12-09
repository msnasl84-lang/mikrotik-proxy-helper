package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/OWNER/mikrotik-proxy-helper/internal/manualprofile"
	"github.com/OWNER/mikrotik-proxy-helper/internal/subscription"
	"github.com/OWNER/mikrotik-proxy-helper/internal/subscriptionstore"
)

// handleSubscriptionMetadata manages local records only. It never fetches a URL
// or modifies the existing runtime subscription or router configuration.
func (a *App) handleSubscriptionMetadata(w http.ResponseWriter, r *http.Request) {
 w.Header().Set("Cache-Control", "no-store")
 w.Header().Set("Content-Type", "application/json; charset=utf-8")
 if a.cfg.AuthPassword == "" || a.subscriptions == nil {
  http.Error(w, "metadata management requires authentication and storage", http.StatusForbidden)
  return
 }
 switch r.Method {
 case http.MethodGet:
  entries, err := a.subscriptions.Load()
  if err != nil { http.Error(w, "metadata unavailable", http.StatusInternalServerError); return }
  names := make([]string, 0, len(entries))
  for _, entry := range entries { names = append(names, entry.Name) }
  _ = json.NewEncoder(w).Encode(map[string]any{"ok":true, "names":names})
 case http.MethodPost:
  if r.Header.Get("X-Helper-Metadata") != "1" || r.Header.Get("Content-Type") != "application/json" {
   http.Error(w,"invalid request headers",http.StatusUnsupportedMediaType); return
  }
  r.Body=http.MaxBytesReader(w,r.Body,16384)
  defer r.Body.Close()
  decoder:=json.NewDecoder(r.Body)
  decoder.DisallowUnknownFields()
  var input struct {
   Action string `json:"action"`
   PreviousName string `json:"previous_name"`
   Name string `json:"name"`
   URL string `json:"url"`
  }
  if err:=decoder.Decode(&input);err!=nil { http.Error(w,"invalid metadata",http.StatusBadRequest);return }
  var extra any
  if decoder.Decode(&extra)!=io.EOF { http.Error(w,"invalid trailing content",http.StatusBadRequest);return }
  var err error
  switch input.Action {
  case "add":
   if input.PreviousName!="" { http.Error(w,"invalid add request",http.StatusBadRequest);return }
   err=a.subscriptions.Add(subscriptionstore.Entry{Name:input.Name,URL:input.URL})
  case "edit":
   if strings.TrimSpace(input.PreviousName)=="" { http.Error(w,"missing record name",http.StatusBadRequest);return }
   err=a.subscriptions.Edit(input.PreviousName,input.Name,input.URL)
  case "delete":
   if strings.TrimSpace(input.PreviousName)=="" || input.Name!="" || input.URL!="" { http.Error(w,"invalid delete request",http.StatusBadRequest);return }
   err=a.subscriptions.Delete(input.PreviousName)
  default:
   http.Error(w,"invalid action",http.StatusBadRequest);return
  }
  if err!=nil { http.Error(w,"metadata could not be changed",http.StatusBadRequest);return }
  _=json.NewEncoder(w).Encode(map[string]any{"ok":true})
 case http.MethodPut:
  // Require a non-simple request header to prevent cross-origin form submissions.
  if r.Header.Get("X-Helper-Metadata") != "1" || r.Header.Get("Content-Type") != "application/json" {
   http.Error(w, "invalid request headers", http.StatusUnsupportedMediaType); return
  }
  r.Body = http.MaxBytesReader(w, r.Body, 262144)
  defer r.Body.Close()
  decoder := json.NewDecoder(r.Body)
  decoder.DisallowUnknownFields()
  var entries []subscriptionstore.Entry
  if err := decoder.Decode(&entries); err != nil || entries == nil {
   http.Error(w, "invalid metadata", http.StatusBadRequest); return
  }
  var extra any
  if decoder.Decode(&extra) != io.EOF {
   http.Error(w, "invalid trailing content", http.StatusBadRequest); return
  }
  if err := a.subscriptions.Save(entries); err != nil {
   http.Error(w, "metadata could not be saved", http.StatusBadRequest); return
  }
  _ = json.NewEncoder(w).Encode(map[string]any{"ok":true,"count":len(entries)})
 default:
  w.Header().Set("Allow","GET, PUT, POST")
  http.Error(w,"method not allowed",http.StatusMethodNotAllowed)
 }
}


// handleSubscriptionReport returns aggregate offline parser classifications.
// It does not persist the supplied text or use it for network requests.
func (a *App) handleSubscriptionReport(w http.ResponseWriter, r *http.Request) {
 w.Header().Set("Cache-Control","no-store")
 if a.cfg.AuthPassword=="" {http.Error(w,"authentication required",http.StatusForbidden);return}
 if r.Method!=http.MethodPost {w.Header().Set("Allow","POST");http.Error(w,"method not allowed",http.StatusMethodNotAllowed);return}
 if r.Header.Get("X-Helper-Metadata")!="1" || r.Header.Get("Content-Type")!="text/plain" {
  http.Error(w,"invalid request headers",http.StatusUnsupportedMediaType);return
 }
 r.Body=http.MaxBytesReader(w,r.Body,subscription.MaxBytes)
 defer r.Body.Close()
 body,err:=io.ReadAll(r.Body)
 if err!=nil {
  var limit *http.MaxBytesError
  if errors.As(err,&limit) {http.Error(w,"input too large",http.StatusRequestEntityTooLarge);return}
  http.Error(w,"invalid input",http.StatusBadRequest);return
 }
 w.Header().Set("Content-Type","application/json; charset=utf-8")
 _=json.NewEncoder(w).Encode(subscription.InspectContent(body))
}


// handleManualProfileNotes manages descriptive local records only.
func (a *App) handleManualProfileNotes(w http.ResponseWriter, r *http.Request) {
 w.Header().Set("Cache-Control","no-store")
 if a.cfg.AuthPassword=="" || a.manualProfiles==nil {
  http.Error(w,"authenticated storage required",http.StatusForbidden);return
 }
 switch r.Method {
 case http.MethodGet:
  records,err:=a.manualProfiles.Load()
  if err!=nil {http.Error(w,"notes unavailable",http.StatusInternalServerError);return}
  w.Header().Set("Content-Type","application/json; charset=utf-8")
  _=json.NewEncoder(w).Encode(map[string]any{"ok":true,"records":records})
 case http.MethodPut:
  if r.Header.Get("X-Helper-Metadata")!="1" || r.Header.Get("Content-Type")!="application/json" {
   http.Error(w,"invalid request headers",http.StatusUnsupportedMediaType);return
  }
  r.Body=http.MaxBytesReader(w,r.Body,manualprofile.MaxBytes)
  defer r.Body.Close()
  decoder:=json.NewDecoder(r.Body)
  decoder.DisallowUnknownFields()
  var records []manualprofile.Record
  if err:=decoder.Decode(&records);err!=nil||records==nil {
   http.Error(w,"invalid notes",http.StatusBadRequest);return
  }
  var extra any
  if decoder.Decode(&extra)!=io.EOF {http.Error(w,"invalid trailing content",http.StatusBadRequest);return}
  if err:=a.manualProfiles.Save(records);err!=nil {http.Error(w,"notes could not be saved",http.StatusBadRequest);return}
  w.Header().Set("Content-Type","application/json; charset=utf-8")
  _=json.NewEncoder(w).Encode(map[string]any{"ok":true,"count":len(records)})
 default:
  w.Header().Set("Allow","GET, PUT")
  http.Error(w,"method not allowed",http.StatusMethodNotAllowed)
 }
}
