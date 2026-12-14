package feature_test

import (
	"encoding/json"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"rackhand/mcp"
	"rackhand/models"
	"rackhand/tests"
)

func call(c *laraveltest.Client, token, name string, arguments map[string]any) map[string]any {
	res := c.WithToken(token).PostJSON("/mcp", map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": name, "arguments": arguments},
	}).AssertOK()

	return res.JSON[map[string]any]()["result"].(map[string]any)
}

func personalToken(t *testing.T, c *laraveltest.Client, user *models.User) string {
	t.Helper()
	_, secret, err := mcp.Personal(c.Context(), user, "Claude Code")
	if err != nil {
		t.Fatal(err)
	}

	return secret
}

func TestClaudePlansARackOverMCP(t *testing.T) {
	c := tests.New(t)
	user := tests.Lab(t, c)
	site := tests.Site(t, c)
	token := personalToken(t, c, user)

	c.PostJSON("/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"}).AssertUnauthorized()
	listed := c.WithToken(token).PostJSON("/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"}).AssertOK()
	if !strings.Contains(listed.Body, "racks_get") || !strings.Contains(listed.Body, "modules_update") {
		t.Fatalf("tools/list = %s", listed.Body)
	}
	if strings.Contains(listed.Body, "checks_run") {
		t.Fatal("a module's tools are listed while it's off")
	}

	rack := call(c, token, "racks_create", map[string]any{"site_id": site.ID, "name": "Mini rack", "units": 9, "width": "10", "planned": true})
	rackID := rack["structuredContent"].(map[string]any)["id"]
	call(c, token, "devices_create", map[string]any{"rack_id": rackID, "name": "node-1", "kind": "mini-pc", "position": 9, "full_depth": true})
	c.AssertDatabaseHas("devices", db.Values{"name": "node-1", "position": 9, "site_id": site.ID})
	c.AssertDatabaseHas("audit_events", db.Values{"action": "device.created", "via": "mcp", "user_id": user.ID})

	taken := call(c, token, "devices_create", map[string]any{"rack_id": rackID, "name": "node-2", "kind": "mini-pc", "position": 9})
	if taken["isError"] != true || !strings.Contains(taken["content"].([]any)[0].(map[string]any)["text"].(string), "node-1 already takes U9") {
		t.Fatalf("placing over node-1 should fail: %v", taken)
	}

	layout := call(c, token, "racks_get", map[string]any{"id": rackID})["structuredContent"].(map[string]any)
	if free := layout["free_units"].([]any); len(free) != 8 || free[0] != float64(8) {
		t.Fatalf("free units = %v", free)
	}

	devices := call(c, token, "devices_list", map[string]any{"site_id": site.ID})["structuredContent"].(map[string]any)
	if items := devices["items"].([]any); len(items) != 1 || items[0].(map[string]any)["name"] != "node-1" {
		t.Fatalf("devices_list = %v", devices)
	}

	device := tests.All[models.Device](t, c)[0]
	call(c, token, "devices_update", map[string]any{"id": device.ID, "position": 1, "notes": "moved to the bottom"})
	c.AssertDatabaseHas("devices", db.Values{"id": device.ID, "position": 1, "notes": "moved to the bottom", "kind": "mini-pc"})
	call(c, token, "devices_update", map[string]any{"id": device.ID, "notes": nil})
	c.AssertDatabaseHas("devices", db.Values{"id": device.ID, "notes": nil, "position": 1})

	call(c, token, "modules_update", map[string]any{"module": "checks", "enabled": true, "settings": map[string]any{"interval": "60"}})
	again := c.WithToken(token).PostJSON("/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"}).AssertOK()
	if !strings.Contains(again.Body, "checks_run") {
		t.Fatal("checks_run isn't listed once Status checks is on")
	}
	bad := call(c, token, "modules_update", map[string]any{"module": "checks", "enabled": true, "settings": map[string]any{"interval": "2"}})
	if bad["isError"] != true {
		t.Fatalf("an interval of 2 seconds should be refused: %v", bad)
	}
}

func TestClaudeRecordsPortsAndWiringOverMCP(t *testing.T) {
	c := tests.New(t)
	user := tests.Lab(t, c)
	site := tests.Site(t, c)
	token := personalToken(t, c, user)

	plates := call(c, token, "devices_list_faceplates", map[string]any{})["structuredContent"].(map[string]any)["items"].([]any)
	if len(plates) < 20 {
		t.Fatalf("devices_list_faceplates = %d faceplates", len(plates))
	}

	call(c, token, "devices_create", map[string]any{"site_id": site.ID, "name": "patch", "kind": "patch-panel", "faceplate": "patch-24"})
	call(c, token, "devices_create", map[string]any{"site_id": site.ID, "name": "nas", "kind": "storage"})
	devices := tests.All[models.Device](t, c)
	patch, nas := devices[0], devices[1]

	added := call(c, token, "ports_create", map[string]any{"device_id": nas.ID, "prefix": "eth", "start": 0, "count": 2, "kind": "rj45", "face": "rear"})
	if items := added["structuredContent"].(map[string]any)["items"].([]any); len(items) != 2 {
		t.Fatalf("ports_create with count = %v", added)
	}
	call(c, token, "cables_create", map[string]any{"from_device_id": patch.ID, "from_port": "3", "to_device_id": nas.ID, "to_port": "eth1", "color": "yellow"})

	wiring := call(c, token, "ports_list", map[string]any{"device_id": nas.ID})["structuredContent"].(map[string]any)["items"].([]any)
	eth1 := wiring[1].(map[string]any)
	if eth1["name"] != "eth1" || eth1["cable"].(map[string]any)["to_device"] != "patch" || eth1["cable"].(map[string]any)["to_port"] != "3" {
		t.Fatalf("ports_list = %v", wiring)
	}
	if wiring[0].(map[string]any)["cable"] != nil {
		t.Fatalf("eth0 should be free: %v", wiring[0])
	}

	call(c, token, "ports_update", map[string]any{"id": eth1["id"], "name": "lan2"})
	c.AssertDatabaseHas("cables", db.Values{"to_device_id": nas.ID, "to_port": "lan2"})
	call(c, token, "ports_delete", map[string]any{"id": eth1["id"]})
	c.AssertDatabaseCount("ports", 25)

	none := call(c, token, "ports_add_from_faceplate", map[string]any{"device_id": nas.ID})
	if none["isError"] != true {
		t.Fatalf("a device without a faceplate has no ports to add: %v", none)
	}
}

func TestPersonalTokensAreManagedInSettings(t *testing.T) {
	c := tests.New(t)
	user := tests.Lab(t, c)

	c.ActingAs(user).Post("/settings/connections", form("name", "Claude Code")).AssertRedirect("/settings/connections")
	tests.Page(c.ActingAs(user).Get("/settings/connections"), "Mcp/Connections")

	var meta map[string]any
	res := c.Get("/.well-known/oauth-authorization-server").AssertOK()
	if err := json.Unmarshal([]byte(res.Body), &meta); err != nil || meta["token_endpoint"] == nil {
		t.Fatalf("authorization server metadata = %s", res.Body)
	}
}

func TestTheMCPAddressServesOnlyTheMachineEndpoints(t *testing.T) {
	c := tests.New(t, laraveltest.Env(map[string]string{
		"APP_URL":          "https://rackhand.home.test",
		"RACKHAND_MCP_URL": "https://rackhand-mcp.example.com",
	}))
	user := tests.Lab(t, c)
	token := personalToken(t, c, user)
	public := "https://rackhand-mcp.example.com"

	var meta map[string]any
	res := c.Get(public + "/.well-known/oauth-authorization-server").AssertOK()
	if err := json.Unmarshal([]byte(res.Body), &meta); err != nil {
		t.Fatalf("authorization server metadata = %s", res.Body)
	}
	want := map[string]string{
		"issuer":                 public,
		"token_endpoint":         public + "/oauth/token",
		"registration_endpoint":  public + "/oauth/register",
		"authorization_endpoint": "https://rackhand.home.test/oauth/authorize",
	}
	for key, value := range want {
		if meta[key] != value {
			t.Errorf("%s = %v, want %s", key, meta[key], value)
		}
	}

	unauthorized := c.PostJSON(public+"/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"}).AssertUnauthorized()
	if header := unauthorized.Header.Get("WWW-Authenticate"); !strings.Contains(header, public+"/.well-known/oauth-protected-resource") {
		t.Errorf("WWW-Authenticate = %q", header)
	}
	c.Get(public + "/.well-known/oauth-protected-resource/mcp").AssertOK()
	c.WithToken(token).PostJSON(public+"/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"}).AssertOK()

	for _, path := range []string{"/", "/login", "/oauth/authorize", "/settings/connections"} {
		c.Get(public + path).AssertNotFound()
	}

	page := tests.Page(c.ActingAs(user).Get("https://rackhand.home.test/settings/connections"), "Mcp/Connections")
	if !strings.Contains(page.Body, public+"/mcp") {
		t.Error("the connections page doesn't show the MCP address")
	}

	inside := c.Get("https://rackhand.home.test/.well-known/oauth-authorization-server").AssertOK()
	if !strings.Contains(inside.Body, `"token_endpoint":"https://rackhand.home.test/oauth/token"`) {
		t.Errorf("metadata at APP_URL = %s", inside.Body)
	}
}
