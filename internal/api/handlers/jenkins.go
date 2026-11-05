package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"time"

	"triggermesh/internal/api/middleware"
	"triggermesh/internal/engine"
	"triggermesh/internal/logger"
	"triggermesh/internal/storage"
	"triggermesh/internal/storage/models"
)

// JenkinsHandler handles Jenkins-related API requests
type JenkinsHandler struct {
	jenkinsEngine engine.CIEngine
}

// NewJenkinsHandler creates a new JenkinsHandler instance
func NewJenkinsHandler(jenkinsEngine engine.CIEngine) *JenkinsHandler {
	return &JenkinsHandler{
		jenkinsEngine: jenkinsEngine,
	}
}

// TriggerJenkinsBuildRequest represents the request body for triggering a Jenkins build
type TriggerJenkinsBuildRequest struct {
	Job        string            `json:"job"`
	Jenkins    string            `json:"jenkins,omitempty"`
	Parameters map[string]string `json:"parameters"`
}

var (
	// jobNameRegex validates Jenkins job names (supports folder structure: folder/subfolder/job)
	// Jenkins job names can contain: alphanumeric, underscore, hyphen, slash, and spaces
	jobNameRegex = regexp.MustCompile(`^[a-zA-Z0-9_/\- ]+$`)
	// parameterKeyRegex validates parameter keys (alphanumeric, underscore, hyphen, dot)
	// No leading/trailing dots, no consecutive dots
	parameterKeyRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]+(\.[a-zA-Z0-9_-]+)*$`)
)

// TriggerJenkinsBuild handles the POST /api/v1/trigger/jenkins request
func (h *JenkinsHandler) TriggerJenkinsBuild(w http.ResponseWriter, r *http.Request) {
	// Parse request body
	var req TriggerJenkinsBuildRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("Failed to parse request body", "error", err, "request_id", middleware.GetRequestID(r))
		writeErrorWithRequestID(w, r, http.StatusBadRequest, "Invalid request body")
		return
	}
	if err := validateTriggerRequest(req); err != nil {
		logger.Error("Invalid trigger request", "error", err, "request_id", middleware.GetRequestID(r))
		writeErrorWithRequestID(w, r, http.StatusBadRequest, err.Error())
		return
	}
	result, status, triggerErr := h.triggerBuild(r, req)
	if triggerErr != nil {
		w.WriteHeader(status)
	} else {
		w.WriteHeader(http.StatusOK)
	}
	if err := json.NewEncoder(w).Encode(result); err != nil {
		logger.Error("Failed to encode response", "error", err)
	}
}

func validateTriggerRequest(req TriggerJenkinsBuildRequest) error {
	if req.Job == "" {
		return errors.New("Job name is required")
	}
	if len(req.Job) > 255 {
		return errors.New("Job name exceeds maximum length of 255 characters")
	}
	if !jobNameRegex.MatchString(req.Job) {
		return errors.New("Invalid job name format: only alphanumeric characters, underscores, hyphens, slashes, and spaces are allowed")
	}
	if len(req.Parameters) > 100 {
		return errors.New("Maximum 100 parameters allowed")
	}
	for key, value := range req.Parameters {
		if key == "" {
			return errors.New("Parameter key cannot be empty")
		}
		if len(key) > 255 {
			return fmt.Errorf("Parameter key '%s' exceeds maximum length of 255 characters", key)
		}
		if !parameterKeyRegex.MatchString(key) {
			return fmt.Errorf("Invalid parameter key format '%s': only alphanumeric characters, underscores, hyphens, and dots (not leading/trailing/consecutive) are allowed", key)
		}
		if len(value) > 10240 {
			return fmt.Errorf("Parameter value for '%s' exceeds maximum length of 10KB", key)
		}
	}
	return nil
}

// triggerBuild is shared by REST and MCP after request validation.
func (h *JenkinsHandler) triggerBuild(r *http.Request, req TriggerJenkinsBuildRequest) (*engine.BuildResult, int, error) {
	apiKey, ok := r.Context().Value(middleware.APIKeyContextKey).(string)
	if !ok {
		apiKey = "unknown"
	}
	requestID := middleware.GetRequestID(r)

	// Trigger the build
	var result *engine.BuildResult
	var err error
	ctx := engine.WithRequestID(r.Context(), requestID)
	if contextual, ok := h.jenkinsEngine.(interface {
		TriggerBuildOnContext(context.Context, string, string, map[string]string) (*engine.BuildResult, error)
	}); ok {
		result, err = contextual.TriggerBuildOnContext(ctx, req.Jenkins, req.Job, req.Parameters)
	} else if routed, ok := h.jenkinsEngine.(interface {
		TriggerBuildOn(string, string, map[string]string) (*engine.BuildResult, error)
	}); ok {
		result, err = routed.TriggerBuildOn(req.Jenkins, req.Job, req.Parameters)
	} else if contextual, ok := h.jenkinsEngine.(interface {
		TriggerBuildContext(context.Context, string, map[string]string) (*engine.BuildResult, error)
	}); ok {
		result, err = contextual.TriggerBuildContext(ctx, req.Job, req.Parameters)
	} else {
		result, err = h.jenkinsEngine.TriggerBuild(req.Job, req.Parameters)
	}
	if err != nil {
		logger.Error("Failed to trigger Jenkins build", "error", err, "job", req.Job, "request_id", requestID)
		status := http.StatusInternalServerError
		if routedErr, ok := err.(interface{ StatusCode() int }); ok {
			status = routedErr.StatusCode()
		}

		// Log the failure to audit logs
		auditLog := models.AuditLog{
			Timestamp: time.Now(),
			APIKey:    apiKey,
			Method:    r.Method,
			Path:      r.URL.Path,
			Status:    status,
			JobName:   req.Job,
			Params:    marshalParams(req.Parameters),
			Result:    "failed",
			Error:     err.Error(),
		}
		if auditErr := storage.InsertAuditLog(auditLog); auditErr != nil {
			logger.Error("Failed to insert audit log", "error", auditErr)
		}

		return result, status, err
	}

	auditResult, auditError := "success", ""
	if result == nil || !result.Success {
		auditResult, auditError = "failed", "CI engine did not acknowledge the trigger"
		logger.Error(auditError, "job", req.Job, "request_id", requestID)
	}
	auditLog := models.AuditLog{
		Timestamp: time.Now(),
		APIKey:    apiKey,
		Method:    r.Method,
		Path:      r.URL.Path,
		Status:    http.StatusOK,
		JobName:   req.Job,
		Params:    marshalParams(req.Parameters),
		Result:    auditResult,
		Error:     auditError,
	}
	if auditErr := storage.InsertAuditLog(auditLog); auditErr != nil {
		logger.Error("Failed to insert audit log", "error", auditErr)
	}

	return result, http.StatusOK, nil
}

// marshalParams marshals parameters to a JSON string
func marshalParams(params map[string]string) string {
	jsonParams, err := json.Marshal(params)
	if err != nil {
		return "{}"
	}
	return string(jsonParams)
}
