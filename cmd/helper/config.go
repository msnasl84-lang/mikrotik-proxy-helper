package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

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

// loadConfig reads existing environment settings without starting services.
func loadConfig() Config {
	return Config{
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
}
