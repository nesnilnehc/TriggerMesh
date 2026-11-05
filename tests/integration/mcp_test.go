package integration

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"triggermesh/internal/storage"
)

func TestMCPTriggerThroughJenkinsAndAudit(t *testing.T) {
	server, cleanup := setupTestServer(t)
	defer cleanup()
	body := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"trigger_build","arguments":{"job":"test-job","parameters":{"REF":"abc123"}}}}`
	req, err := http.NewRequest(http.MethodPost, server.URL+"/mcp", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer test-api-key")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("MCP-Protocol-Version", "2025-06-18")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	var reply struct {
		Result struct {
			IsError bool `json:"isError"`
			Output  struct {
				Status    string `json:"status"`
				RequestID string `json:"request_id"`
			} `json:"structuredContent"`
		} `json:"result"`
	}
	if err = json.Unmarshal(data, &reply); err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK || reply.Result.IsError || reply.Result.Output.Status != "accepted" || reply.Result.Output.RequestID == "" {
		t.Fatalf("trigger failed: HTTP %d %s", resp.StatusCode, data)
	}
	logs, err := storage.GetAuditLogs(10, 0)
	if err != nil || len(logs) != 1 {
		t.Fatalf("expected one trigger audit: %v", err)
	}
	if logs[0].Path != "/mcp" || logs[0].JobName != "test-job" || logs[0].Result != "success" || logs[0].Params != `{"REF":"abc123"}` {
		t.Fatal("MCP trigger did not use shared trigger auditing")
	}
}
