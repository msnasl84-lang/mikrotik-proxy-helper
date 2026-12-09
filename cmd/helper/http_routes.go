package main

import (
	"crypto/subtle"
	"net/http"
)

// newHTTPMux assembles the existing HTTP routes without starting services.
func (app *App) newHTTPMux() *http.ServeMux {
	mux := http.NewServeMux()
	app.registerLocalRoutes(mux)
	mux.HandleFunc("/api/status", app.auth(app.handleStatus))
	mux.HandleFunc("/api/refresh", app.auth(app.handleRefresh))
	mux.HandleFunc("/api/select", app.auth(app.handleSelect))
	mux.HandleFunc("/api/activate", app.auth(app.handleActivate))
	mux.HandleFunc("/api/mode", app.auth(app.handleMode))
	mux.HandleFunc("/api/health", app.auth(app.handleHealth))
	mux.HandleFunc("/api/tests/profile", app.auth(app.handleTestProfile))
	mux.HandleFunc("/api/tests/all", app.auth(app.handleTestAll))
	mux.HandleFunc("/api/tests/cancel", app.auth(app.handleCancelTest))
	mux.HandleFunc("/api/tests", app.auth(app.handleTestHistory))
	mux.HandleFunc("/api/events", app.auth(app.handleEvents))
	return mux
}

// registerLocalRoutes serves the page and local metadata APIs without starting operational services.
func (app *App) registerLocalRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/", app.auth(app.handleIndex))
	mux.HandleFunc("/api/subscription-metadata", app.auth(app.handleSubscriptionMetadata))
	mux.HandleFunc("/api/subscription-report", app.auth(app.handleSubscriptionReport))
	mux.HandleFunc("/api/manual-profile-notes", app.auth(app.handleManualProfileNotes))
}

func (a *App) auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if a.cfg.AuthPassword == "" || a.cfg.AuthUser == "" {
			http.Error(w, "authentication not configured", http.StatusForbidden)
			return
		}
		{
			user, password, ok := r.BasicAuth()
			userOK := subtle.ConstantTimeCompare([]byte(user), []byte(a.cfg.AuthUser)) == 1
			passwordOK := subtle.ConstantTimeCompare([]byte(password), []byte(a.cfg.AuthPassword)) == 1
			if !ok || !userOK || !passwordOK {
				w.Header().Set("WWW-Authenticate", `Basic realm="MikroTik Proxy Helper"`)
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
		}
		next(w, r)
	}
}
