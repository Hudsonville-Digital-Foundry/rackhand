package bootstrap

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHostedAppKeyUsesTheSavedKey(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("APP_KEY", "")
	HostedAppKey()
	if got := os.Getenv("APP_KEY"); got != "" {
		t.Fatalf("APP_KEY = %q with no saved key", got)
	}

	if err := os.MkdirAll(filepath.Dir(SavedAppKey), 0o755); err != nil {
		t.Fatal(err)
	}
	saved := "base64:MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="
	if err := os.WriteFile(SavedAppKey, []byte(saved+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	HostedAppKey()
	if got := os.Getenv("APP_KEY"); got != saved {
		t.Fatalf("APP_KEY = %q, want the saved key", got)
	}

	t.Setenv("APP_KEY", "base64:c2V0IGJ5IHRoZSBob3N0IGFuZCBrZXB0IGFzIGl0IGlzIQ==")
	HostedAppKey()
	if got := os.Getenv("APP_KEY"); got == saved {
		t.Fatal("a set APP_KEY should win over the saved one")
	}
}
