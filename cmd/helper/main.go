package main

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/OWNER/mikrotik-proxy-helper/internal/model"
	"github.com/OWNER/mikrotik-proxy-helper/internal/events"
	"github.com/OWNER/mikrotik-proxy-helper/internal/portpool"
	"github.com/OWNER/mikrotik-proxy-helper/internal/results"
	"github.com/OWNER/mikrotik-proxy-helper/internal/subscriptionstore"
	"github.com/OWNER/mikrotik-proxy-helper/internal/manualprofile"
	"github.com/OWNER/mikrotik-proxy-helper/internal/testengine"
)

const version = "0.3.0-dev.12"

type Profile = model.Profile

type Health struct {
	Status        string    `json:"status"`
	Reason        string    `json:"reason,omitempty"`
	LatencyMS     int64     `json:"latency_ms,omitempty"`
	Failures      int       `json:"failures"`
	LastChecked   time.Time `json:"last_checked,omitempty"`
	LastSucceeded time.Time `json:"last_succeeded,omitempty"`
}

type State struct {
	Mode             string    `json:"mode"`
	AutomaticSwitch  bool      `json:"automatic_switching"`
	AutomaticFailback bool     `json:"automatic_failback"`
	SelectedProfile  string    `json:"selected_profile,omitempty"`
	ActiveProfile    string    `json:"active_profile,omitempty"`
	LastGoodProfile  string    `json:"last_good_profile,omitempty"`
	SubscriptionETag string    `json:"subscription_etag,omitempty"`
	UpdatedAt        time.Time `json:"updated_at"`
	Health           Health    `json:"health"`
}

type Config struct {
	ListenAddr      string
	SubscriptionURL string
	DataDir         string
	XrayConfigDir   string
	SocksAddr       string
	HealthURL       string
	HealthInterval  time.Duration
	HealthTimeout   time.Duration
	FailureLimit    int
	AuthUser        string
	AuthPassword    string
	XrayBinary       string
	RuntimeDir       string
	TestURL          string
	TestStartTimeout time.Duration
	TestHTTPTimeout  time.Duration
	TestTotalTimeout time.Duration
}

type App struct {
	subscriptions *subscriptionstore.Store
	manualProfiles *manualprofile.Store
	mu       sync.RWMutex
	ctx      context.Context
	cfg      Config
	state    State
	profiles []Profile
	client   *http.Client
	tests    *testengine.Engine
	lastTests map[string]model.TestResult
	subscriptionError string
	events   *events.Broker
	results  *results.Store
	runMu    sync.Mutex
	activeRun string
	activeCancel context.CancelFunc
}

type ActionResponse struct {
	OK        bool      `json:"ok"`
	Action    string    `json:"action"`
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
	Details   any       `json:"details,omitempty"`
}

type RouterStatus struct {
	Mode          string    `json:"mode"`
	DesiredMode   string    `json:"desired_mode,omitempty"`
	ActiveProfile string    `json:"active_profile,omitempty"`
	Xray          string    `json:"xray,omitempty"`
	Tun2Socks     string    `json:"tun2socks,omitempty"`
	Route         string    `json:"route,omitempty"`
	Message       string    `json:"message,omitempty"`
	UpdatedAt     time.Time `json:"updated_at,omitempty"`
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func envInt(key string, fallback int) int {
	value, err := strconv.Atoi(env(key, ""))
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func main() {
	if err := run(); err != nil {
		log.Printf("fatal: %v", err)
		os.Exit(1)
	}
}

func run() error {
	cfg := Config{
		ListenAddr:      env("LISTEN_ADDR", ":8080"),
		SubscriptionURL: env("SUBSCRIPTION_URL", ""),
		DataDir:         env("DATA_DIR", "/data"),
		XrayConfigDir:   env("XRAY_CONFIG_DIR", "/shared/xray-config"),
		SocksAddr:       env("SOCKS_ADDR", "172.19.0.2:1080"),
		HealthURL:       env("HEALTH_URL", "https://www.cloudflare.com/cdn-cgi/trace"),
		HealthInterval:  time.Duration(envInt("HEALTH_INTERVAL_SECONDS", 60)) * time.Second,
		HealthTimeout:   time.Duration(envInt("HEALTH_TIMEOUT_SECONDS", 10)) * time.Second,
		FailureLimit:    envInt("HEALTH_FAILURE_LIMIT", 3),
		AuthUser:        env("HELPER_USER", "admin"),
		AuthPassword:    env("HELPER_PASSWORD", ""),
		XrayBinary:      env("XRAY_BINARY", "/usr/local/bin/xray"),
		RuntimeDir:      filepath.Join(env("DATA_DIR", "/data"), "runtime"),
		TestURL:         env("TEST_URL", "https://www.cloudflare.com/cdn-cgi/trace"),
		TestStartTimeout: time.Duration(envInt("TEST_START_TIMEOUT_SECONDS", 4)) * time.Second,
		TestHTTPTimeout: time.Duration(envInt("TEST_HTTP_TIMEOUT_SECONDS", 10)) * time.Second,
		TestTotalTimeout: time.Duration(envInt("TEST_TOTAL_TIMEOUT_SECONDS", 15)) * time.Second,
	}
	if err := os.MkdirAll(cfg.DataDir, 0o700); err != nil {
		return err
	}
	if err := cleanupRuntime(cfg.RuntimeDir); err != nil { return err }
	lockFile, err := acquireInstanceLock(filepath.Join(cfg.DataDir, "helper.lock"))
	if err != nil { return err }
	defer func() { _ = syscall.Flock(int(lockFile.Fd()), syscall.LOCK_UN); _ = lockFile.Close() }()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ports, err := portpool.New(envInt("TEST_PORT_MIN", 12000), envInt("TEST_PORT_MAX", 12031))
	if err != nil { return err }
	app := &App{ctx: ctx, cfg: cfg, state: State{Mode: "manual-health", Health: Health{Status: "unknown"}}, lastTests: make(map[string]model.TestResult), events: events.New()}
	app.subscriptions = subscriptionstore.New(filepath.Join(cfg.DataDir, "subscriptions.json"))
	app.manualProfiles = manualprofile.New(filepath.Join(cfg.DataDir, "manual-profile-notes.json"))
	app.results = results.New(filepath.Join(cfg.DataDir, "test-results.json"), 20)
	if err := app.results.Load(); err != nil { log.Printf("test results load: %v", err) }
	for id, result := range restoreLastTests(app.results.Snapshot()) { app.lastTests[id] = result }
	app.tests = testengine.New(testengine.Config{XrayBinary:cfg.XrayBinary, RuntimeDir:cfg.RuntimeDir, TestURL:cfg.TestURL, StartTimeout:cfg.TestStartTimeout, HTTPTimeout:cfg.TestHTTPTimeout, TotalTimeout:cfg.TestTotalTimeout, StopTimeout:2*time.Second, Concurrency:envInt("TEST_ALL_CONCURRENCY", 1)}, ports)
	app.client = app.proxyHTTPClient()
	if err := app.loadState(); err != nil {
		log.Printf("state load: %v", err)
	}
	if cfg.SubscriptionURL != "" {
		if err := app.refreshSubscription(ctx); err != nil {
			log.Printf("initial subscription refresh: %v", err)
			app.subscriptionError = err.Error()
		}
	}
	go app.healthLoop(ctx)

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
	server := &http.Server{Addr: cfg.ListenAddr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("mikrotik-proxy-helper %s listening on %s", version, cfg.ListenAddr)
	serverErr := make(chan error, 1)
	go func() { serverErr <- server.ListenAndServe() }()
	select {
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) { return fmt.Errorf("HTTP server: %w", err) }
		return nil
	case <-ctx.Done():
		log.Printf("shutdown requested")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil { return fmt.Errorf("HTTP shutdown: %w", err) }
		log.Printf("shutdown complete")
		return nil
	}
}

func cleanupRuntime(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil { return err }
	entries, err := os.ReadDir(dir)
	if err != nil { return err }
	for _, entry := range entries {
		if entry.Type().IsRegular() && strings.HasPrefix(entry.Name(), "probe-") && strings.HasSuffix(entry.Name(), ".json") {
			if err := os.Remove(filepath.Join(dir, entry.Name())); err != nil { return err }
		}
	}
	return nil
}

func acquireInstanceLock(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil { return nil, fmt.Errorf("open instance lock: %w", err) }
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		return nil, errors.New("another helper instance is already running")
	}
	if err := f.Truncate(0); err == nil {
		_, _ = f.WriteString(strconv.Itoa(os.Getpid()) + "\n")
	}
	return f, nil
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
		if a.cfg.AuthPassword != "" {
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

func (a *App) loadState() error {
	data, err := os.ReadFile(filepath.Join(a.cfg.DataDir, "state.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(data, &a.state)
}

func (a *App) saveStateLocked() error {
	a.state.UpdatedAt = time.Now().UTC()
	return writeJSONAtomic(filepath.Join(a.cfg.DataDir, "state.json"), a.state, 0o600)
}

func writeJSONAtomic(path string, value any, mode os.FileMode) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), mode); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func restoreLastTests(runs []results.Run) map[string]model.TestResult {
	last := make(map[string]model.TestResult)
	for _, run := range runs {
		for _, result := range run.Results {
			if result.ProfileID != "" { last[result.ProfileID] = result }
		}
	}
	return last
}

func (a *App) refreshSubscription(ctx context.Context) error {
	if a.cfg.SubscriptionURL == "" {
		return errors.New("SUBSCRIPTION_URL is empty")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.cfg.SubscriptionURL, nil)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("subscription returned HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return err
	}
	profiles, err := parseSubscription(body)
	if err != nil {
		return err
	}
	if len(profiles) == 0 {
		return errors.New("subscription contains no profiles")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.profiles = profiles
	a.subscriptionError = ""
	a.state.SubscriptionETag = resp.Header.Get("ETag")
	if err := writeJSONAtomic(filepath.Join(a.cfg.DataDir, "profiles.json"), profiles, 0o600); err != nil {
		return err
	}
	return a.saveStateLocked()
}

func parseSubscription(body []byte) ([]Profile, error) {
	text := strings.TrimSpace(string(body))
	decoded, err := base64.StdEncoding.DecodeString(strings.Map(func(r rune) rune {
		if r == '\r' || r == '\n' || r == ' ' || r == '\t' { return -1 }
		return r
	}, text))
	if err == nil && strings.Contains(string(decoded), "://") {
		text = string(decoded)
	}
	lines := strings.FieldsFunc(text, func(r rune) bool { return r == '\r' || r == '\n' })
	seen := map[string]bool{}
	profiles := make([]Profile, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" { continue }
		p := parseProfile(line)
		if p.ID == "" || seen[p.ID] { continue }
		seen[p.ID] = true
		profiles = append(profiles, p)
	}
	sort.SliceStable(profiles, func(i, j int) bool { return profiles[i].Name < profiles[j].Name })
	return profiles, nil
}

func parseProfile(raw string) Profile {
	p := Profile{Raw: raw, RequiredCore: "unsupported", Supported: false}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" {
		p.Reason = "invalid URI"
		return p
	}
	p.Scheme = strings.ToLower(u.Scheme)
	p.Host = u.Hostname()
	p.Port = 0
	if value, err := strconv.Atoi(u.Port()); err == nil { p.Port = value }
	p.Name, _ = url.QueryUnescape(strings.TrimPrefix(u.Fragment, "#"))
	if p.Name == "" { p.Name = fmt.Sprintf("%s:%d", p.Host, p.Port) }
	q := u.Query()
	p.Type = strings.ToLower(q.Get("type"))
	p.Security = strings.ToLower(q.Get("security"))
	p.HeaderType = strings.ToLower(q.Get("headerType"))
	p.Path = q.Get("path")
	p.SNI = q.Get("sni")
	if p.SNI == "" { p.SNI = q.Get("serverName") }
	if p.Scheme == "vless" {
		p.UUID = u.User.Username()
		p.RequiredCore = "xray"
		p.Supported = p.Host != "" && p.Port > 0 && validUUID(p.UUID) &&
			(p.Type == "" || p.Type == "tcp" || p.Type == "raw") &&
			(p.Security == "" || p.Security == "none")
		if !p.Supported { p.Reason = "v0.3 supports VLESS raw/TCP with security=none only" }
	} else {
		p.Reason = "protocol detected but not enabled in v0.3"
	}
	identity := strings.Join([]string{p.Scheme, p.UUID, strings.ToLower(p.Host), strconv.Itoa(p.Port), q.Encode()}, "|")
	sum := sha256.Sum256([]byte(identity))
	p.ID = hex.EncodeToString(sum[:8])
	return p
}

func validUUID(value string) bool {
	if len(value) != 36 || value[8] != '-' || value[13] != '-' || value[18] != '-' || value[23] != '-' { return false }
	for i, r := range value {
		if i == 8 || i == 13 || i == 18 || i == 23 { continue }
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')) { return false }
	}
	return true
}

func (a *App) handleRefresh(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "POST required", http.StatusMethodNotAllowed); return }
	if err := a.refreshSubscription(r.Context()); err != nil { a.writeAction(w, http.StatusBadGateway, false, "refresh", "Subscription refresh failed", map[string]any{"error":err.Error()}); return }
	a.mu.RLock(); count := len(a.profiles); a.mu.RUnlock()
	a.writeAction(w, http.StatusOK, true, "refresh", "Subscription refreshed successfully", map[string]any{"profiles":count})
}

func (a *App) handleSelect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "POST required", http.StatusMethodNotAllowed); return }
	id := strings.TrimSpace(r.FormValue("id"))
	a.mu.Lock()
	defer a.mu.Unlock()
	var selected *Profile
	for i := range a.profiles {
		if a.profiles[i].ID == id { selected = &a.profiles[i]; break }
	}
	if selected == nil { a.writeAction(w,http.StatusNotFound,false,"prepare","Profile not found",nil); return }
	if !selected.Supported { a.writeAction(w,http.StatusUnprocessableEntity,false,"prepare","Profile is not supported",map[string]any{"reason":selected.Reason}); return }
	config := makeXrayConfig(*selected)
	if err := writeJSONAtomic(filepath.Join(a.cfg.XrayConfigDir, "config.pending.json"), config, 0o600); err != nil {
		a.writeAction(w,http.StatusInternalServerError,false,"prepare","Could not write pending configuration",map[string]any{"error":err.Error()}); return
	}
	a.state.SelectedProfile = selected.ID
	_ = a.saveStateLocked()
	a.writeAction(w,http.StatusOK,true,"prepare","Pending configuration created",map[string]any{"profile_id":selected.ID,"name":selected.Name,"endpoint":net.JoinHostPort(selected.Host,strconv.Itoa(selected.Port)),"protocol":selected.Scheme+"/"+selected.Type})
}

func (a *App) handleActivate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "POST required", http.StatusMethodNotAllowed); return }
	id := strings.TrimSpace(r.FormValue("id"))
	a.mu.RLock()
	selected := a.state.SelectedProfile
	var name string
	for i := range a.profiles { if a.profiles[i].ID == id { name = a.profiles[i].Name; break } }
	a.mu.RUnlock()
	if id == "" || id != selected { a.writeAction(w,http.StatusConflict,false,"activate","Prepare this profile before activation",nil); return }
	if name == "" { a.writeAction(w,http.StatusNotFound,false,"activate","Profile not found",nil); return }
	request := map[string]any{"action":"apply-profile","profile_id":id,"created_at":time.Now().UTC()}
	if err := writeJSONAtomic(filepath.Join(a.cfg.DataDir, "apply-request.json"), request, 0o600); err != nil {
		a.writeAction(w,http.StatusInternalServerError,false,"activate","Could not write activation request",map[string]any{"error":err.Error()}); return
	}
	a.writeAction(w,http.StatusAccepted,true,"activate","Activation request queued",map[string]any{"profile_id":id,"name":name})
}

func (a *App) handleMode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "POST required", http.StatusMethodNotAllowed); return }
	mode := strings.ToLower(strings.TrimSpace(r.FormValue("mode")))
	allowed := map[string]bool{"vless":true,"blocked":true,"direct":true}
	if !allowed[mode] { a.writeAction(w,http.StatusUnprocessableEntity,false,"mode","Unsupported mode",nil); return }
	request := map[string]any{"action":"set-mode","mode":mode,"created_at":time.Now().UTC()}
	if err := writeJSONAtomic(filepath.Join(a.cfg.DataDir, "mode-request.json"), request, 0o600); err != nil {
		a.writeAction(w,http.StatusInternalServerError,false,"mode","Could not write mode request",map[string]any{"error":err.Error()}); return
	}
	a.writeAction(w,http.StatusAccepted,true,"mode","Mode change request queued",map[string]any{"mode":mode})
}

func (a *App) routerStatus() RouterStatus {
	var status RouterStatus
	b, err := os.ReadFile(filepath.Join(a.cfg.DataDir, "router-status.json"))
	if err == nil { _ = json.Unmarshal(b, &status) }
	return status
}

func makeXrayConfig(p Profile) map[string]any {
	headerType := p.HeaderType
	if headerType == "" { headerType = "none" }
	rawSettings := map[string]any{"header": map[string]any{"type": headerType}}
	if headerType == "http" {
		request := map[string]any{}
		if p.Path != "" { request["path"] = []string{p.Path} }
		rawSettings["header"] = map[string]any{"type":"http", "request":request}
	}
	stream := map[string]any{"method":"raw", "security":p.Security, "rawSettings":rawSettings}
	if stream["security"] == "" { stream["security"] = "none" }
	return map[string]any{
		"log": map[string]any{"loglevel":"warning"},
		"inbounds": []any{map[string]any{"tag":"socks-in","listen":"0.0.0.0","port":1080,"protocol":"socks","settings":map[string]any{"auth":"noauth","udp":true}}},
		"outbounds": []any{map[string]any{"tag":"selected-proxy","protocol":"vless","settings":map[string]any{"vnext":[]any{map[string]any{"address":p.Host,"port":p.Port,"users":[]any{map[string]any{"id":p.UUID,"encryption":"none"}}}}},"streamSettings":stream}},
		"routing": map[string]any{"domainStrategy":"AsIs","rules":[]any{map[string]any{"type":"field","inboundTag":[]string{"socks-in"},"outboundTag":"selected-proxy"}}},
	}
}

func (a *App) proxyHTTPClient() *http.Client {
	dialer := &net.Dialer{Timeout: a.cfg.HealthTimeout}
	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			conn, err := dialer.DialContext(ctx, "tcp", a.cfg.SocksAddr)
			if err != nil { return nil, err }
			if err := socksConnect(conn, address); err != nil { conn.Close(); return nil, err }
			return conn, nil
		},
		TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
		TLSHandshakeTimeout: a.cfg.HealthTimeout,
	}
	return &http.Client{Transport: transport, Timeout: a.cfg.HealthTimeout}
}

func socksConnect(conn net.Conn, target string) error {
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
	if _, err := conn.Write([]byte{5,1,0}); err != nil { return err }
	reply := make([]byte,2)
	if _, err := io.ReadFull(conn, reply); err != nil || reply[0] != 5 || reply[1] != 0 { return errors.New("SOCKS authentication failed") }
	host, portText, err := net.SplitHostPort(target)
	if err != nil { return err }
	port, err := strconv.Atoi(portText); if err != nil { return err }
	request := []byte{5,1,0,3,byte(len(host))}
	request = append(request, []byte(host)...)
	request = append(request, byte(port>>8), byte(port))
	if _, err := conn.Write(request); err != nil { return err }
	head := make([]byte,4)
	if _, err := io.ReadFull(conn, head); err != nil { return err }
	if head[1] != 0 { return fmt.Errorf("SOCKS connect error %d", head[1]) }
	var skip int
	switch head[3] { case 1: skip=4; case 4: skip=16; case 3: one:=make([]byte,1); if _,err:=io.ReadFull(conn,one);err!=nil{return err}; skip=int(one[0]); default:return errors.New("invalid SOCKS reply") }
	if _, err := io.CopyN(io.Discard, conn, int64(skip+2)); err != nil { return err }
	_ = conn.SetDeadline(time.Time{})
	return nil
}

func (a *App) runHealth(ctx context.Context) Health {
	started := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.cfg.HealthURL, nil)
	if err == nil { req.Header.Set("User-Agent", "mikrotik-proxy-helper/"+version) }
	if err == nil {
		resp, doErr := a.client.Do(req); err = doErr
		if resp != nil { io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10)); resp.Body.Close(); if resp.StatusCode < 200 || resp.StatusCode >= 400 { err = fmt.Errorf("HTTP %d", resp.StatusCode) } }
	}
	a.mu.Lock(); defer a.mu.Unlock()
	h := a.state.Health
	h.LastChecked = time.Now().UTC()
	if err == nil {
		h.Status="healthy"; h.Reason=""; h.Failures=0; h.LatencyMS=time.Since(started).Milliseconds(); h.LastSucceeded=h.LastChecked
		if a.state.ActiveProfile != "" { a.state.LastGoodProfile = a.state.ActiveProfile }
	} else {
		h.Failures++; h.Reason=err.Error(); h.LatencyMS=0
		if h.Failures >= a.cfg.FailureLimit { h.Status="unhealthy" } else { h.Status="degraded" }
	}
	a.state.Health=h; _=a.saveStateLocked(); return h
}

func (a *App) healthLoop(ctx context.Context) {
	ticker := time.NewTicker(a.cfg.HealthInterval); defer ticker.Stop()
	modeTicker := time.NewTicker(time.Second); defer modeTicker.Stop()
	lastMode := ""
	for {
		select {
		case <-ctx.Done(): return
		case <-modeTicker.C:
			mode := a.routerStatus().Mode
			if mode != lastMode {
				lastMode = mode
				if mode == "vless" {
					a.mu.Lock()
					a.state.Health = Health{Status:"checking"}
					a.mu.Unlock()
					checkCtx,cancel:=context.WithTimeout(ctx,a.cfg.HealthTimeout); a.runHealth(checkCtx); cancel()
				}
			}
		case <-ticker.C:
			if a.routerStatus().Mode != "vless" { continue }
			checkCtx,cancel:=context.WithTimeout(ctx,a.cfg.HealthTimeout); a.runHealth(checkCtx); cancel()
		}
	}
}

func (a *App) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w,"POST required",http.StatusMethodNotAllowed); return }
	ctx,cancel:=context.WithTimeout(r.Context(),a.cfg.HealthTimeout); defer cancel(); h:=a.runHealth(ctx)
	ok := h.Status == "healthy"
	status := http.StatusOK; message := "Active tunnel is healthy"
	if !ok { status = http.StatusBadGateway; message = "Active tunnel health check failed" }
	a.writeAction(w,status,ok,"health",message,h)
}

func (a *App) handleTestProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w,"POST required",http.StatusMethodNotAllowed); return }
	id := strings.TrimSpace(r.FormValue("id"))
	a.mu.RLock()
	var profile *Profile
	for i := range a.profiles { if a.profiles[i].ID == id { copy := a.profiles[i]; profile = &copy; break } }
	a.mu.RUnlock()
	if profile == nil { a.writeAction(w,http.StatusNotFound,false,"test-profile","Profile not found",nil); return }
	testCtx, cancel := context.WithCancel(r.Context())
	stopOnShutdown := context.AfterFunc(a.ctx, cancel)
	defer func() { stopOnShutdown(); cancel() }()
	result := a.tests.TestProfile(testCtx, *profile)
	a.mu.Lock(); a.lastTests[result.ProfileID] = result; a.mu.Unlock()
	run := results.Run{ID:result.RunID, Status:"completed", Results:[]model.TestResult{result}, StartedAt:result.TestedAt.Format(time.RFC3339Nano), EndedAt:time.Now().UTC().Format(time.RFC3339Nano)}
	if err := a.results.Save(run); err != nil { log.Printf("save profile test result: %v", err) }
	status := http.StatusOK
	message := "Profile test completed"
	if result.Status != "healthy" { status = http.StatusBadGateway; message = "Profile test failed" }
	a.writeAction(w,status,result.Status == "healthy","test-profile",message,result)
}

func (a *App) handleTestAll(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w,"POST required",http.StatusMethodNotAllowed); return }
	a.runMu.Lock()
	if a.activeRun != "" {
		runID := a.activeRun
		a.runMu.Unlock()
		a.writeAction(w,http.StatusConflict,false,"test-all","Another Test All run is active",map[string]any{"run_id":runID})
		return
	}
	runID := fmt.Sprintf("run-%d", time.Now().UTC().UnixNano())
	runCtx, cancel := context.WithCancel(a.ctx)
	a.activeRun, a.activeCancel = runID, cancel
	a.runMu.Unlock()
	a.mu.RLock(); profiles := append([]Profile(nil), a.profiles...); a.mu.RUnlock()
	startedAt := time.Now().UTC()
	a.events.Publish(events.Event{Type:"run-started", Data:map[string]any{"run_id":runID,"total":len(profiles),"started_at":startedAt}})
	go func() {
		defer cancel()
		collected := a.tests.TestAll(runCtx, profiles, func(index, total int, result model.TestResult) {
			a.mu.Lock(); a.lastTests[result.ProfileID] = result; a.mu.Unlock()
			a.events.Publish(events.Event{Type:"profile-result", Data:map[string]any{"run_id":runID,"index":index,"total":total,"result":result}})
		})
		status := "completed"
		if runCtx.Err() != nil { status = "cancelled" }
		run := results.Run{ID:runID, Status:status, Results:collected, StartedAt:startedAt.Format(time.RFC3339Nano), EndedAt:time.Now().UTC().Format(time.RFC3339Nano)}
		if err := a.results.Save(run); err != nil { log.Printf("save test results: %v", err) }
		a.events.Publish(events.Event{Type:"run-completed", Data:run})
		a.runMu.Lock()
		if a.activeRun == runID { a.activeRun, a.activeCancel = "", nil }
		a.runMu.Unlock()
	}()
	w.Header().Set("Retry-After", "1")
	a.writeAction(w,http.StatusAccepted,true,"test-all","Test All started",map[string]any{"run_id":runID,"profiles":len(profiles)})
}

func (a *App) handleCancelTest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w,"POST required",http.StatusMethodNotAllowed); return }
	a.runMu.Lock(); runID, cancel := a.activeRun, a.activeCancel; a.runMu.Unlock()
	if cancel == nil { a.writeAction(w,http.StatusConflict,false,"cancel-test","No Test All run is active",nil); return }
	cancel()
	a.writeAction(w,http.StatusOK,true,"cancel-test","Cancellation requested",map[string]any{"run_id":runID})
}

func (a *App) handleTestHistory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet { http.Error(w,"GET required",http.StatusMethodNotAllowed); return }
	w.Header().Set("Content-Type","application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{"runs":a.results.Snapshot()})
}

func (a *App) handleEvents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet { http.Error(w,"GET required",http.StatusMethodNotAllowed); return }
	flusher, ok := w.(http.Flusher)
	if !ok { http.Error(w,"streaming unsupported",http.StatusInternalServerError); return }
	w.Header().Set("Content-Type","text/event-stream")
	w.Header().Set("Cache-Control","no-cache")
	w.Header().Set("Connection","keep-alive")
	stream, unsubscribe := a.events.Subscribe(); defer unsubscribe()
	keepalive := time.NewTicker(15*time.Second); defer keepalive.Stop()
	_, _ = io.WriteString(w, ": connected\n\n"); flusher.Flush()
	for {
		select {
		case <-a.ctx.Done(): return
		case <-r.Context().Done(): return
		case payload, open := <-stream:
			if !open { return }
			_, _ = fmt.Fprintf(w, "data: %s\n\n", payload); flusher.Flush()
		case <-keepalive.C:
			_, _ = io.WriteString(w, ": keepalive\n\n"); flusher.Flush()
		}
	}
}

func (a *App) writeAction(w http.ResponseWriter, status int, ok bool, action, message string, details any) {
	w.Header().Set("Content-Type","application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(ActionResponse{OK:ok,Action:action,Message:message,Timestamp:time.Now().UTC(),Details:details})
}

func (a *App) handleStatus(w http.ResponseWriter, r *http.Request) { a.writeStatus(w) }
func (a *App) writeStatus(w http.ResponseWriter) { a.mu.RLock(); defer a.mu.RUnlock(); a.writeStatusLocked(w) }
func (a *App) writeStatusLocked(w http.ResponseWriter) {
	w.Header().Set("Content-Type","application/json")
	a.runMu.Lock(); activeRun := a.activeRun; a.runMu.Unlock()
	router := a.routerStatus()
	state := a.state
	if router.Mode != "vless" {
		state.Health = Health{Status:"inactive"}
	}
	profiles := a.profiles
	if profiles == nil { profiles = []Profile{} }
	json.NewEncoder(w).Encode(map[string]any{"version":version,"state":state,"router":router,"profiles":profiles,"subscription_error":a.subscriptionError,"last_tests":a.lastTests,"active_run":activeRun})
}
