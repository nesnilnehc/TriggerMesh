package jenkins

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"triggermesh/internal/config"
)

func TestTriggerRejectsRedirectInsteadOfReplayingSubmission(t *testing.T) {
	var replays atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		replays.Add(1)
		w.WriteHeader(http.StatusCreated)
	}))
	defer target.Close()
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/crumbIssuer/api/json" {
			_, _ = w.Write([]byte(`{"crumb":"test","crumbRequestField":"Jenkins-Crumb"}`))
			return
		}
		http.Redirect(w, r, target.URL, http.StatusTemporaryRedirect)
	}))
	defer source.Close()
	for _, params := range []map[string]string{nil, {"REF": "abc123"}} {
		trigger := NewTrigger(NewClient(config.JenkinsConfig{URL: source.URL, Token: "test-token", Timeout: 1}))
		result, err := trigger.TriggerBuild("build", params)
		if err == nil || result.Success || replays.Load() != 0 {
			t.Fatalf("submission redirect was replayed or accepted: err=%v result=%+v replays=%d", err, result, replays.Load())
		}
	}
}
