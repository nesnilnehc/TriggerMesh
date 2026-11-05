package integration

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"triggermesh/internal/api"
	"triggermesh/internal/config"
	"triggermesh/internal/engine/jenkins"
	"triggermesh/internal/storage"
)

func TestMCPForwardsCorrelationToJenkins(t *testing.T) {
	if err := storage.Init(t.TempDir() + "/audit.db"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = storage.Close() })
	var buildCalls atomic.Int32
	ci := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Request-ID") != "trace-test-1" {
			t.Error("request correlation did not reach Jenkins")
		}
		if r.URL.Path == "/crumbIssuer/api/json" {
			_, _ = w.Write([]byte(`{"crumb":"test","crumbRequestField":"Jenkins-Crumb"}`))
			return
		}
		if r.Method == http.MethodPost {
			buildCalls.Add(1)
			w.WriteHeader(http.StatusCreated)
			return
		}
		_, _ = w.Write([]byte(`{"name":"build"}`))
	}))
	defer ci.Close()
	engine := jenkins.NewTrigger(jenkins.NewClient(config.JenkinsConfig{URL: ci.URL, Username: "reader", Token: "test-token", Timeout: 1}))
	router := api.NewRouter(config.Config{Server: config.ServerConfig{MaxBodySize: 1 << 20}, API: config.APIConfig{Keys: []string{"test-key"}}},
		jenkins.NewRoutingTrigger("primary", map[string]jenkins.JobEngine{"primary": engine, "secondary": engine}))
	req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"trigger_build","arguments":{"job":"build","jenkins":"secondary"}}}`))
	req.Header.Set("Authorization", "Bearer test-key")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("MCP-Protocol-Version", "2025-06-18")
	req.Header.Set("X-Request-ID", "trace-test-1")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"status":"accepted"`) || buildCalls.Load() != 1 {
		t.Fatalf("expected exactly one accepted trigger: HTTP %d %s; calls=%d", w.Code, w.Body.String(), buildCalls.Load())
	}
}

func TestCanceledTriggerDoesNotCallJenkins(t *testing.T) {
	if err := storage.Init(t.TempDir() + "/audit.db"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = storage.Close() })
	var ciCalls atomic.Int32
	ci := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		ciCalls.Add(1)
		w.WriteHeader(http.StatusCreated)
	}))
	defer ci.Close()
	engine := jenkins.NewTrigger(jenkins.NewClient(config.JenkinsConfig{URL: ci.URL, Token: "test-token", Timeout: 1}))
	router := api.NewRouter(config.Config{Server: config.ServerConfig{MaxBodySize: 1 << 20}, API: config.APIConfig{Keys: []string{"test-key"}}}, engine)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/trigger/jenkins", strings.NewReader(`{"job":"build"}`)).WithContext(ctx)
	req.Header.Set("Authorization", "Bearer test-key")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if ciCalls.Load() != 0 || w.Code < 500 {
		t.Fatalf("canceled trigger contacted Jenkins: calls=%d, HTTP %d", ciCalls.Load(), w.Code)
	}
}
