package api_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"triggermesh/internal/api"
	"triggermesh/internal/config"
	"triggermesh/internal/engine"
	"triggermesh/internal/storage"
)

const acceptedStatus = "accepted"

type mcpEngine struct {
	mu       sync.Mutex
	calls    int
	instance string
	job      string
	params   map[string]string
	result   *engine.BuildResult
	err      error
}

func (e *mcpEngine) TriggerBuild(job string, params map[string]string) (*engine.BuildResult, error) {
	return e.TriggerBuildOn("", job, params)
}

func (e *mcpEngine) TriggerBuildOn(instance, job string, params map[string]string) (*engine.BuildResult, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.calls++
	e.instance, e.job, e.params = instance, job, params
	return e.result, e.err
}

func (*mcpEngine) GetBuildStatus(string) (*engine.BuildResult, error) {
	return nil, errors.New("status is not exposed through MCP")
}

type bearerTransport struct{ key string }

func (b bearerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	copyReq := req.Clone(req.Context())
	copyReq.Header.Set("Authorization", "Bearer "+b.key)
	return http.DefaultTransport.RoundTrip(copyReq)
}

func mcpGateway(t *testing.T, e *mcpEngine, maxBody int64) *httptest.Server {
	t.Helper()
	if err := storage.Init(t.TempDir() + "/audit.db"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = storage.Close() })
	if maxBody == 0 {
		maxBody = 1 << 20
	}
	srv := httptest.NewServer(api.NewRouter(config.Config{
		API:    config.APIConfig{Keys: []string{"key-one", "key-two"}},
		Server: config.ServerConfig{MaxBodySize: maxBody, AllowedOrigins: []string{"https://trusted.example"}},
	}, e))
	t.Cleanup(srv.Close)
	return srv
}

func remoteClient(t *testing.T, endpoint, key, version string) *mcp.ClientSession {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	client := mcp.NewClient(&mcp.Implementation{Name: "remote-test", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{
		Endpoint:             endpoint,
		MaxRetries:           -1,
		DisableStandaloneSSE: true,
		HTTPClient: &http.Client{
			Transport: bearerTransport{key: key},
			Timeout:   5 * time.Second,
		},
	}, &mcp.ClientSessionOptions{ProtocolVersion: version})
	if err != nil {
		t.Fatalf("remote MCP connection failed: %v", err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

func triggerMCP(t *testing.T, session *mcp.ClientSession, args map[string]any) (*mcp.CallToolResult, map[string]any) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "trigger_build", Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	var output map[string]any
	if err := json.Unmarshal(data, &output); err != nil {
		t.Fatal(err)
	}
	return result, output
}

func TestRemoteMCPTriggerAndAudit(t *testing.T) {
	e := &mcpEngine{result: &engine.BuildResult{Success: true, Jenkins: "secondary", BuildID: "secondary:team/build/26"}}
	srv := mcpGateway(t, e, 0)
	for i, version := range []string{"2025-06-18", "2026-07-28"} {
		key := []string{"key-one", "key-two"}[i]
		session := remoteClient(t, srv.URL+"/mcp", key, version)
		list, err := session.ListTools(context.Background(), nil)
		if err != nil || len(list.Tools) != 1 || list.Tools[0].Name != "trigger_build" {
			t.Fatalf("expected exactly one trigger tool: %#v, %v", list, err)
		}
		annotations := list.Tools[0].Annotations
		if annotations == nil || annotations.ReadOnlyHint || annotations.IdempotentHint || annotations.DestructiveHint == nil || !*annotations.DestructiveHint {
			t.Fatal("trigger annotations must describe a mutating, potentially destructive, non-idempotent operation")
		}
		result, output := triggerMCP(t, session, map[string]any{
			"job": "team/build", "jenkins": "secondary", "parameters": map[string]string{"REF": "abc123"},
		})
		requestID, hasRequestID := output["request_id"].(string)
		if result.IsError || output["status"] != acceptedStatus || output["build_id"] != "secondary:team/build/26" || !hasRequestID || requestID == "" {
			t.Fatalf("unexpected result: %#v", output)
		}
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.calls != 2 || e.instance != "secondary" || e.job != "team/build" || e.params["REF"] != "abc123" {
		t.Fatalf("routing or arguments lost: %#v", e)
	}
	logs, err := storage.GetAuditLogs(10, 0)
	if err != nil || len(logs) != 2 {
		t.Fatalf("audit missing: %v", err)
	}
	callerID := func(key string) string {
		stored := fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(key)))
		return fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(stored)))
	}
	if logs[0].APIKey != callerID("key-two") || logs[1].APIKey != callerID("key-one") || logs[0].Path != "/mcp" || logs[0].JobName != "team/build" || logs[0].Result != "success" {
		t.Fatal("request identity or trigger audit did not reach shared handling")
	}
}

func TestRemoteMCPRejectsInvalidArguments(t *testing.T) {
	e := &mcpEngine{}
	srv := mcpGateway(t, e, 0)
	session := remoteClient(t, srv.URL+"/mcp", "key-one", "2025-06-18")
	for _, args := range []map[string]any{
		{}, {"job": ""}, {"job": 1}, {"job": "../build"},
		{"job": "build", "parameters": map[string]any{"PUBLISH": true}},
		{"job": "build", "parameters": map[string]string{".bad": "x"}},
		{"job": "build", "parameters": map[string]string{"REF": strings.Repeat("x", 10241)}},
		{"job": "build", "url": "https://other.example"},
	} {
		result, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "trigger_build", Arguments: args})
		if err == nil && !result.IsError {
			t.Errorf("accepted invalid input: %#v", args)
		}
	}
	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "get_build_status", Arguments: map[string]any{}})
	if err == nil && !result.IsError {
		t.Error("unexpected status tool")
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.calls != 0 {
		t.Fatal("invalid input triggered CI")
	}
}

type mcpRouteError struct{ code int }

func (e mcpRouteError) Error() string   { return "cannot resolve job" }
func (e mcpRouteError) StatusCode() int { return e.code }

func TestRemoteMCPOutcomes(t *testing.T) {
	for _, tc := range []struct {
		name, status string
		result       *engine.BuildResult
		err          error
	}{
		{"acknowledged without build reference", acceptedStatus, &engine.BuildResult{Success: true}, nil},
		{"routing conflict", "rejected", nil, mcpRouteError{409}},
		{"missing job", "rejected", nil, mcpRouteError{404}},
		{"lookup failure", "unknown", nil, mcpRouteError{503}},
		{"CI timeout", "unknown", nil, context.DeadlineExceeded},
		{"missing acknowledgement", "unknown", nil, nil},
		{"explicit rejection", "rejected", &engine.BuildResult{Success: false}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := &mcpEngine{result: tc.result, err: tc.err}
			srv := mcpGateway(t, e, 0)
			result, output := triggerMCP(t, remoteClient(t, srv.URL+"/mcp", "key-one", "2025-06-18"), map[string]any{"job": "build"})
			if result.IsError != (tc.status != acceptedStatus) || output["status"] != tc.status {
				t.Fatalf("unexpected outcome: isError=%v output=%#v", result.IsError, output)
			}
			logs, auditErr := storage.GetAuditLogs(1, 0)
			if auditErr != nil || len(logs) != 1 {
				t.Fatalf("missing trigger outcome audit: %v", auditErr)
			}
			wantAudit := "failed"
			if tc.status == acceptedStatus {
				wantAudit = "success"
			}
			if logs[0].Result != wantAudit {
				t.Fatalf("audit reports %q for trigger outcome %q", logs[0].Result, tc.status)
			}
			e.mu.Lock()
			defer e.mu.Unlock()
			if e.calls != 1 {
				t.Fatal("trigger retried")
			}
		})
	}
}

func TestRemoteMCPHTTPBoundaries(t *testing.T) {
	e := &mcpEngine{}
	srv := mcpGateway(t, e, 512)
	body := `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`
	for _, tc := range []struct {
		name, method, key, origin, body string
		code                            int
	}{
		{"no key", "POST", "", "", body, 401},
		{"wrong key", "POST", "wrong", "", body, 401},
		{"GET needs key", "GET", "", "", "", 401},
		{"DELETE needs key", "DELETE", "", "", "", 401},
		{"untrusted origin", "POST", "key-one", "https://evil.example", body, 403},
		{"invalid origin", "POST", "key-one", "null", body, 403},
		{"same host with wrong scheme", "POST", "key-one", strings.Replace(srv.URL, "http:", "https:", 1), body, 403},
		{"trusted origin", "POST", "key-one", "https://trusted.example", body, 200},
		{"same origin", "POST", "key-one", srv.URL, body, 200},
		{"oversized body", "POST", "key-one", "", strings.Repeat("x", 513), 413},
		{"no SSE stream", "GET", "key-one", "", "", 405},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req, err := http.NewRequest(tc.method, srv.URL+"/mcp", bytes.NewBufferString(tc.body))
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Accept", "application/json, text/event-stream")
			req.Header.Set("MCP-Protocol-Version", "2025-06-18")
			if tc.key != "" {
				req.Header.Set("Authorization", "Bearer "+tc.key)
			}
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != tc.code {
				t.Fatalf("HTTP %d, want %d", resp.StatusCode, tc.code)
			}
		})
	}
	// A successful earlier request must not authorize a later request without a key.
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/mcp?api_key=key-one", strings.NewReader(body))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatal("query-string credential was accepted")
	}
}

func TestRemoteMCPBehindProxy(t *testing.T) {
	srv := mcpGateway(t, &mcpEngine{}, 0)
	for _, key := range []string{"", "key-one"} {
		req, err := http.NewRequest(http.MethodPost, srv.URL+"/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`))
		if err != nil {
			t.Fatal(err)
		}
		req.Host = "gateway.example"
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		req.Header.Set("MCP-Protocol-Version", "2025-06-18")
		if key != "" {
			req.Header.Set("Authorization", "Bearer "+key)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		want := http.StatusOK
		if key == "" {
			want = http.StatusUnauthorized
		}
		if resp.StatusCode != want {
			t.Fatalf("proxy Host request: HTTP %d, want %d", resp.StatusCode, want)
		}
	}
}
