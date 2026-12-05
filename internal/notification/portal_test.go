package notification

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSeedPortalAlertsWritesOnceAndKeepsTheKeyOut(t *testing.T) {
	path := filepath.Join(t.TempDir(), "notifications.yml")

	t.Setenv("PORTAL_ALERT_WEBHOOK", "")
	seedPortalAlerts(path)
	if _, err := os.Stat(path); err == nil {
		t.Fatal("no webhook configured: nothing should be written")
	}

	t.Setenv("PORTAL_ALERT_WEBHOOK", "http://portal.test/api/incidents/dozzle")
	t.Setenv("INCIDENT_WEBHOOK_KEY", "secret-key")
	seedPortalAlerts(path)

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.Contains(text, "${INCIDENT_WEBHOOK_KEY}") || strings.Contains(text, "secret-key") {
		t.Fatalf("the key must stay a placeholder:\n%s", text)
	}
	if !strings.Contains(text, `level in ["error", "fatal"]`) {
		t.Fatalf("missing the error rule:\n%s", text)
	}

	// Edited in the UI later: never overwritten
	if err := os.WriteFile(path, []byte("subscriptions: []\ndispatchers: []\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	seedPortalAlerts(path)
	if data, _ := os.ReadFile(path); string(data) != "subscriptions: []\ndispatchers: []\n" {
		t.Fatal("existing config was overwritten")
	}
}
