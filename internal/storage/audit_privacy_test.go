package storage

import (
	"strings"
	"testing"
	"time"

	"triggermesh/internal/storage/models"
)

func TestAuditDoesNotPersistCredential(t *testing.T) {
	if err := Init(t.TempDir() + "/audit.db"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = Close() })
	const key = "privacy-test-credential"
	for i := 0; i < 2; i++ {
		if err := InsertAuditLog(models.AuditLog{Timestamp: time.Unix(0, 0), APIKey: key, Method: "POST", Path: "/mcp", Status: 200}); err != nil {
			t.Fatal(err)
		}
	}
	var stored string
	if err := db.QueryRow("SELECT api_key FROM audit_logs LIMIT 1").Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored == key || stored == "" {
		t.Fatal("audit storage must hold an opaque caller identifier, not the credential")
	}
	logs, err := GetAuditLogs(10, 0)
	if err != nil || len(logs) != 2 {
		t.Fatalf("audit read failed: %v", err)
	}
	if logs[0].APIKey == key || logs[0].APIKey == "" || logs[0].APIKey != logs[1].APIKey {
		t.Fatal("same caller must have a stable, non-secret audit identifier")
	}
}

func TestAuditLegacyCredentialsAreNotReturned(t *testing.T) {
	if err := Init(t.TempDir() + "/legacy.db"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = Close() })
	for _, key := range []string{"legacy-test-credential", "sha256:" + strings.Repeat("a", 64)} {
		if _, err := db.Exec(`INSERT INTO audit_logs (timestamp,api_key,method,path,status,job_name,params,result,error) VALUES (?,?,?,?,?,'','','','')`, "2026-11-05 10:00:00", key, "POST", "/mcp", 200); err != nil {
			t.Fatal(err)
		}
		logs, err := GetAuditLogs(1, 0)
		if err != nil || len(logs) != 1 {
			t.Fatalf("legacy audit read failed: %v", err)
		}
		if logs[0].APIKey == key || logs[0].APIKey == "" {
			t.Fatal("legacy credential was returned, including one shaped like an identifier")
		}
	}
}
