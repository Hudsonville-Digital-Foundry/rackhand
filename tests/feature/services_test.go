package feature_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/db"

	"rackhand/models"
	"rackhand/modules/checks"
	"rackhand/tests"
)

const homepageServices = `
- Infrastructure:
    - Proxmox:
        icon: proxmox.png
        href: https://pve.lab.test:8006
        description: Proxmox node
    - TrueNAS:
        icon: truenas.png
        href: https://nas.lab.test
- Media:
    - Plex:
        href: https://plex.lab.test
`

func TestServicesComeOverFromHomepage(t *testing.T) {
	c := tests.New(t)
	user := tests.Lab(t, c)

	c.ActingAs(user).From("/services").PostJSON("/service-imports", map[string]any{"yaml": homepageServices}).AssertRedirect("/services")
	c.AssertDatabaseHas("services", db.Values{"name": "Proxmox", "group_name": "Infrastructure", "icon": "proxmox.png", "url": "https://pve.lab.test:8006", "description": "Proxmox node"})
	c.AssertDatabaseHas("services", db.Values{"name": "Plex", "group_name": "Media", "status": "unknown"})

	c.ActingAs(user).From("/services").PostJSON("/service-imports", map[string]any{"yaml": homepageServices}).AssertRedirect("/services")
	c.AssertDatabaseCount("services", 3)

	c.ActingAs(user).From("/services").PostJSON("/service-imports", map[string]any{"yaml": "{not: [yaml"}).AssertInvalid("yaml")
	tests.Page(c.ActingAs(user).Get("/"), "Home")
	tests.Page(c.ActingAs(user).Get("/services"), "Services/Index")
}

func TestServicesImportFromTheCommandLine(t *testing.T) {
	c := tests.New(t)
	tests.Lab(t, c)
	file := filepath.Join(t.TempDir(), "services.yaml")
	if err := os.WriteFile(file, []byte(homepageServices), 0o600); err != nil {
		t.Fatal(err)
	}

	c.CommandArgs([]string{"services:import", file}).AssertSuccessful().AssertOutputContains("Added Plex").AssertErrorOutputContains("Added 3 services")
	c.AssertDatabaseHas("services", db.Values{"name": "Proxmox", "group_name": "Infrastructure"})
	c.AssertDatabaseHas("audit_events", db.Values{"action": "service.created", "via": "console"})

	c.CommandArgs([]string{"services:import", file}).AssertSuccessful().AssertErrorOutputContains("Added 0 services, skipped 3")
	c.AssertDatabaseCount("services", 3)
}

func TestStatusChecksMarkServicesUpOrDown(t *testing.T) {
	c := tests.New(t)
	user := tests.Lab(t, c)

	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusUnauthorized) }))
	defer up.Close()
	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadGateway) }))
	defer down.Close()

	for name, url := range map[string]string{"Up": up.URL, "Down": down.URL} {
		c.ActingAs(user).From("/services").PostJSON("/services", map[string]any{"name": name, "group": "Lab", "url": url, "check_enabled": true}).AssertRedirect("/services")
	}
	c.ActingAs(user).From("/services").PostJSON("/services", map[string]any{"name": "Bad", "group": "Lab", "url": "ftp://nope"}).AssertInvalid("url")

	// The button only works while the module is on.
	c.ActingAs(user).From("/services").Post("/service-checks", nil).AssertNotFound()
	c.ActingAs(user).From("/modules").PutJSON("/modules/checks", map[string]any{"enabled": true, "settings": map[string]any{"timeout": "2"}}).AssertRedirect("/modules")
	c.ActingAs(user).From("/services").Post("/service-checks", nil).AssertRedirect("/services")

	c.AssertDatabaseHas("services", db.Values{"name": "Up", "status": "up", "status_code": 401})
	c.AssertDatabaseHas("services", db.Values{"name": "Down", "status": "down", "status_code": 502})

	// A round only checks what's due.
	if err := checks.RunDue(c.Context()); err != nil {
		t.Fatal(err)
	}
	service := tests.All[models.Service](t, c)[0]
	c.ActingAs(user).From("/services").PutJSON("/services/"+itoa(service.ID), map[string]any{"name": "Up", "group": "Lab", "url": up.URL + "/new", "check_enabled": true}).AssertRedirect("/services")
	c.AssertDatabaseHas("services", db.Values{"name": "Up", "status": "unknown", "checked_at": nil})
}

func TestModulesStoreSecretsOutOfSight(t *testing.T) {
	c := tests.New(t)
	user := tests.Lab(t, c)

	page := tests.Page(c.ActingAs(user).Get("/modules"), "Modules/Index")
	page.AssertSee("Status checks")
	c.ActingAs(user).From("/modules").PutJSON("/modules/nope", map[string]any{"enabled": true}).AssertNotFound()
	c.ActingAs(user).From("/modules").PutJSON("/modules/checks", map[string]any{"enabled": true, "settings": map[string]any{"interval": "5"}}).AssertInvalid("settings.interval")
	c.AssertDatabaseCount("modules", 0)
	c.ActingAs(user).From("/modules").PutJSON("/modules/checks", map[string]any{"enabled": false, "settings": map[string]any{"interval": "120"}}).AssertRedirect("/modules")
	c.AssertDatabaseHas("modules", db.Values{"module": "checks", "enabled": false})
	c.AssertDatabaseHas("audit_events", db.Values{"action": "module.updated", "subject": "Status checks"})
	tests.Page(c.ActingAs(user).Get("/audit"), "Audit/Index").AssertSee("module.updated")
}
