package feature_test

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json/jsontext"
	"net/http"
	"strings"
	"sync"
	"testing"

	"go.laravel.com/db"

	"rackhand/core"
	"rackhand/modules/notifications"
	"rackhand/tests"
	"rackhand/tools"
)

func TestRackhandInstallsAsAnApp(t *testing.T) {
	c := tests.New(t)
	user := tests.Lab(t, c)
	c.ActingAs(user).From("/settings").PutJSON("/settings/theme", map[string]any{"title": "Professor's Lab", "custom_css": ""}).AssertRedirect("/settings")

	res := c.Get("/manifest.webmanifest").AssertOK().AssertHeader("Content-Type", "application/manifest+json")
	for _, want := range []string{`"name":"Professor's Lab"`, `"display":"standalone"`, `"src":"/icon-512.png"`, `"purpose":"maskable"`} {
		if !strings.Contains(res.Body, want) {
			t.Errorf("manifest is missing %s: %s", want, res.Body)
		}
	}
	page := c.ActingAs(user).Get("/").AssertOK().Body
	for _, want := range []string{`rel="manifest" href="/manifest.webmanifest"`, `rel="apple-touch-icon"`} {
		if !strings.Contains(page, want) {
			t.Errorf("the page head is missing %s", want)
		}
	}
}

// pushService records what Rackhand posts and answers with status.
type pushService struct {
	mu       sync.Mutex
	requests []*http.Request
	status   int
}

func (p *pushService) RoundTrip(r *http.Request) (*http.Response, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.requests = append(p.requests, r)

	return &http.Response{StatusCode: p.status, Body: http.NoBody, Header: http.Header{}, Request: r}, nil
}

func (p *pushService) count() int {
	p.mu.Lock()
	defer p.mu.Unlock()

	return len(p.requests)
}

func browserSubscription(t *testing.T, endpoint string) map[string]any {
	t.Helper()
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	secret := make([]byte, 16)
	_, _ = rand.Read(secret)

	return map[string]any{
		"endpoint": endpoint,
		"keys":     map[string]any{"p256dh": base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes()), "auth": base64.RawURLEncoding.EncodeToString(secret)},
		"name":     "iPhone (installed app)",
	}
}

func TestPhoneNotificationsSendWhatStartsAndClears(t *testing.T) {
	push := &pushService{status: http.StatusCreated}
	previous := notifications.Transport
	notifications.Transport = push
	t.Cleanup(func() { notifications.Transport = previous })

	c := tests.New(t)
	user := tests.Lab(t, c)
	ctx := c.Context()

	c.ActingAs(user).Get("/notifications").AssertNotFound()
	c.ActingAs(user).From("/modules").PutJSON("/modules/notifications", map[string]any{"enabled": true, "settings": map[string]any{}}).AssertRedirect("/modules")
	c.ActingAs(user).From("/modules").PutJSON("/modules/checks", map[string]any{"enabled": true, "settings": map[string]any{}}).AssertRedirect("/modules")
	tests.Page(c.ActingAs(user).Get("/notifications"), "Notifications/Index")

	c.ActingAs(user).From("/notifications").PostJSON("/notifications/devices", browserSubscription(t, "https://evil.example/push")).AssertInvalid("endpoint")
	broken := browserSubscription(t, "https://web.push.apple.com/abc")
	broken["keys"] = map[string]any{"p256dh": "nope", "auth": "nope"}
	c.ActingAs(user).From("/notifications").PostJSON("/notifications/devices", broken).AssertInvalid("endpoint")
	c.ActingAs(user).From("/notifications").PostJSON("/notifications/devices", browserSubscription(t, "https://web.push.apple.com/device-1")).AssertRedirect("/notifications")
	c.AssertDatabaseHas("push_devices", db.Values{"name": "iPhone (installed app)", "user_id": user.ID})

	c.ActingAs(user).From("/notifications").Post("/notifications/tests", nil).AssertRedirect("/notifications")
	if push.count() != 1 {
		t.Fatalf("the test sent %d pushes", push.count())
	}
	first := push.requests[0]
	if first.Header.Get("Content-Encoding") != "aes128gcm" || !strings.HasPrefix(first.Header.Get("Authorization"), "vapid t=") {
		t.Errorf("the push went out with headers %v", first.Header)
	}

	c.ActingAs(user).From("/services").PostJSON("/services", map[string]any{"name": "Plex", "group": "Media", "url": "https://plex.lab.test", "check_enabled": true}).AssertRedirect("/services")
	if _, err := db.Table("services").WhereEq("name", "Plex").Update(ctx, db.Values{"status": "down"}); err != nil {
		t.Fatal(err)
	}

	result, err := notifications.Round(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Started) != 1 || result.Started[0].Title != "Plex is down" || result.Sent != 1 {
		t.Fatalf("the first round found %+v", result)
	}
	if push.requests[1].Header.Get("Urgency") != "high" {
		t.Errorf("a service going down should be urgent, got %q", push.requests[1].Header.Get("Urgency"))
	}

	// The same problem isn't sent twice.
	if result, _ := notifications.Round(ctx); len(result.Started) != 0 || result.Sent != 0 {
		t.Fatalf("the second round sent again: %+v", result)
	}

	// Once it's fixed it takes two rounds to clear, then sends that it cleared.
	if _, err := db.Table("services").WhereEq("name", "Plex").Update(ctx, db.Values{"status": "up"}); err != nil {
		t.Fatal(err)
	}
	if result, _ := notifications.Round(ctx); len(result.Cleared) != 0 {
		t.Fatalf("cleared after one round: %+v", result)
	}
	result, _ = notifications.Round(ctx)
	if len(result.Cleared) != 1 || result.Sent != 1 {
		t.Fatalf("didn't clear: %+v", result)
	}
	c.AssertDatabaseCount("notification_states", 0)

	all := core.Tools(ctx)
	status, err := tools.Run(ctx, user, toolNamed(t, all, "notifications_status"), jsontext.Value(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if devices := status.(map[string]any)["devices"].([]notifications.Device); len(devices) != 1 {
		t.Fatalf("notifications_status shows %d devices", len(devices))
	}
	if _, err := tools.Run(ctx, user, toolNamed(t, all, "notifications_send_test"), jsontext.Value(`{}`)); err != nil {
		t.Fatal(err)
	}

	// A browser that unsubscribed answers 410, and Rackhand forgets it.
	push.status = http.StatusGone
	c.ActingAs(user).From("/notifications").Post("/notifications/tests", nil).AssertInvalid("test")
	c.AssertDatabaseCount("push_devices", 0)

	c.ActingAs(user).From("/notifications").PostJSON("/notifications/devices", browserSubscription(t, "https://fcm.googleapis.com/fcm/send/device-2")).AssertRedirect("/notifications")
	devices, err := notifications.DevicesOf(ctx, user.ID)
	if err != nil || len(devices) != 1 {
		t.Fatal(devices, err)
	}
	if _, err := tools.Run(ctx, user, toolNamed(t, all, "notifications_remove_device"), jsontext.Value(`{"device":`+itoa(devices[0].ID)+`}`)); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseCount("push_devices", 0)
	c.AssertDatabaseHas("audit_events", db.Values{"action": "notifications.device_removed", "via": "mcp"})
}
