package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"triggermesh/internal/api/middleware"
)

const (
	mcpAccepted = "accepted"
	mcpRejected = "rejected"
	mcpUnknown  = "unknown"
)

type mcpTriggerResult struct {
	Status     string `json:"status" jsonschema:"accepted acknowledges a trigger, rejected means it was refused, unknown means acceptance could not be confirmed"`
	Message    string `json:"message"`
	HTTPStatus int    `json:"http_status"`
	RequestID  string `json:"request_id,omitempty"`
	Jenkins    string `json:"jenkins,omitempty"`
	BuildID    string `json:"build_id,omitempty"`
	BuildURL   string `json:"build_url,omitempty"`
}

// MCPHandler exposes only the trigger tool over stateless Streamable HTTP.
// Authentication and Origin validation must wrap this handler at the router.
func (h *JenkinsHandler) MCPHandler(maxBodySize int64) http.Handler {
	return mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		// A server per HTTP request keeps each tool call bound to its authenticated caller.
		s := mcp.NewServer(&mcp.Implementation{Name: "triggermesh", Version: "dev"}, &mcp.ServerOptions{Capabilities: &mcp.ServerCapabilities{}})
		destructive := true
		mcp.AddTool(s, &mcp.Tool{
			Name: "trigger_build",
			Description: "Trigger a Jenkins job through TriggerMesh. The pipeline may publish or deploy. " +
				"Acceptance does not mean build success. This operation is not idempotent; " +
				"do not automatically retry an unknown outcome. Omit jenkins to use gateway instance discovery.",
			InputSchema: json.RawMessage(`{
				"type":"object", "additionalProperties":false,
				"properties":{
					"job":{"type":"string","minLength":1,"maxLength":255,"description":"Jenkins job name, including folders if needed"},
					"jenkins":{"type":"string","description":"Optional configured Jenkins instance name"},
					"parameters":{"type":"object","maxProperties":100,"additionalProperties":{"type":"string"},"description":"Job parameters as string values"}
				},
				"required":["job"]
			}`),
			Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive},
		}, func(ctx context.Context, _ *mcp.CallToolRequest, input TriggerJenkinsBuildRequest) (*mcp.CallToolResult, mcpTriggerResult, error) {
			callCtx, cancel := context.WithCancel(r.Context())
			defer cancel()
			stop := context.AfterFunc(ctx, cancel)
			defer stop()
			output := h.triggerMCP(r.WithContext(callCtx), input)
			return &mcp.CallToolResult{IsError: output.Status != mcpAccepted}, output, nil
		})
		return s
	}, &mcp.StreamableHTTPOptions{
		Stateless: true, JSONResponse: true, MaxRequestBodyBytes: maxBodySize, PropagateRequestCancellation: true,
		// The router requires Bearer auth and validates Origin on every request;
		// permit reverse proxies to preserve their public Host on a loopback upstream.
		DisableLocalhostProtection: true,
	})
}

func (h *JenkinsHandler) triggerMCP(r *http.Request, input TriggerJenkinsBuildRequest) mcpTriggerResult {
	key, ok := r.Context().Value(middleware.APIKeyContextKey).(string)
	if !ok || key == "" {
		return mcpTriggerResult{Status: mcpRejected, HTTPStatus: http.StatusUnauthorized, Message: "Authentication is required."}
	}
	redact := func(value string) string {
		return strings.ReplaceAll(value, key, "[redacted]")
	}
	output := mcpTriggerResult{
		Status:     mcpUnknown,
		HTTPStatus: http.StatusInternalServerError,
		RequestID:  redact(middleware.GetRequestID(r)),
		Message:    "Trigger acceptance could not be confirmed. Do not automatically retry; check the CI system before submitting another trigger.",
	}
	if err := validateTriggerRequest(input); err != nil {
		output.Status, output.HTTPStatus, output.Message = mcpRejected, http.StatusBadRequest, redact(err.Error())
		return output
	}
	result, status, err := h.triggerBuild(r, input)
	output.HTTPStatus = status
	if err != nil {
		if status >= 400 && status < 500 {
			output.Status, output.Message = mcpRejected, redact(err.Error())
		}
		return output
	}
	if result == nil {
		return output
	}
	if !result.Success {
		output.Status, output.Message = mcpRejected, "TriggerMesh refused the trigger request."
		return output
	}
	output.Status, output.Message = mcpAccepted, "Trigger request accepted. This does not indicate build success."
	output.Jenkins, output.BuildID, output.BuildURL = redact(result.Jenkins), redact(result.BuildID), redact(result.BuildURL)
	return output
}
