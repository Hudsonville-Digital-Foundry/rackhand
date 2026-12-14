package feature_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"encoding/json/jsontext"
	"go.laravel.com/db"

	"rackhand/core"
	"rackhand/tests"
	"rackhand/tools"
)

// fakeProxmox answers like a two-node cluster with a VM, a container and a template, and records
// the power requests it gets.
func fakeProxmox(t *testing.T, powered *[]string) *httptest.Server {
	t.Helper()
	var mu sync.Mutex
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "PVEAPIToken=rackhand@pve!rackhand=s3cret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch {
		case r.URL.Path == "/api2/json/version":
			io.WriteString(w, `{"data":{"version":"9.1.1"}}`)
		case r.URL.Path == "/api2/json/cluster/resources":
			io.WriteString(w, `{"data":[
				{"type":"node","node":"pve1","status":"online","cpu":0.12,"maxcpu":16,"mem":8589934592,"maxmem":68719476736,"uptime":86400},
				{"type":"node","node":"pve2","status":"offline"},
				{"type":"qemu","node":"pve1","vmid":101,"name":"talos-cp-1","status":"running","maxmem":8589934592},
				{"type":"lxc","node":"pve1","vmid":102,"name":"pihole","status":"stopped"},
				{"type":"qemu","node":"pve1","vmid":900,"name":"debian-template","status":"stopped","template":1},
				{"type":"storage","node":"pve1","storage":"local"}
			]}`)
		case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/api2/json/nodes/"):
			mu.Lock()
			*powered = append(*powered, strings.TrimPrefix(r.URL.Path, "/api2/json/nodes/"))
			mu.Unlock()
			io.WriteString(w, `{"data":"UPID:pve1:0001:task"}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	return server
}

func toolNamed(t *testing.T, all []tools.Tool, name string) tools.Tool {
	t.Helper()
	i := slices.IndexFunc(all, func(tool tools.Tool) bool { return tool.Name == name })
	if i < 0 {
		t.Fatalf("no tool %s", name)
	}

	return all[i]
}

func TestProxmoxShowsTheClusterAndRunsGuests(t *testing.T) {
	c := tests.New(t)
	user := tests.Lab(t, c)
	var powered []string
	server := fakeProxmox(t, &powered)

	// Off, the module's page and tools are gone.
	c.ActingAs(user).Get("/proxmox").AssertNotFound()
	if slices.ContainsFunc(core.Tools(c.Context()), func(tool tools.Tool) bool { return tool.Name == "proxmox_power" }) {
		t.Fatal("proxmox_power is offered while the module is off")
	}

	settings := map[string]any{"url": server.URL, "token_id": "rackhand@pve!rackhand", "token_secret": "wrong"}
	c.ActingAs(user).From("/modules").PutJSON("/modules/proxmox", map[string]any{"enabled": true, "settings": settings}).AssertInvalid("settings")
	settings["token_id"] = "no-bang"
	c.ActingAs(user).From("/modules").PutJSON("/modules/proxmox", map[string]any{"enabled": true, "settings": settings}).AssertInvalid("settings.token_id")
	settings["token_id"], settings["token_secret"] = "rackhand@pve!rackhand", "s3cret"
	c.ActingAs(user).From("/modules").PutJSON("/modules/proxmox", map[string]any{"enabled": true, "settings": settings}).AssertRedirect("/modules")
	tests.Page(c.ActingAs(user).Get("/modules"), "Modules/Index").AssertDontSee("s3cret")

	c.ActingAs(user).From("/devices").PostJSON("/devices", map[string]any{"site_id": tests.Site(t, c).ID, "name": "PVE1", "kind": "server", "height": 1, "face": "front"}).AssertRedirect("/devices")

	page := tests.Page(c.ActingAs(user).Get("/proxmox"), "Proxmox/Index")
	page.AssertSee("talos-cp-1").AssertSee("pihole").AssertSee("debian-template")
	type node struct {
		Name     string `json:"name"`
		DeviceID *int64 `json:"device_id"`
	}
	nodes := page.Prop[[]node]("cluster.nodes")
	if len(nodes) != 2 || nodes[0].DeviceID == nil || nodes[1].DeviceID != nil {
		t.Fatalf("nodes = %+v, want pve1 linked to the PVE1 device and pve2 unlinked", nodes)
	}

	// The offline node shows on Home.
	tests.Page(c.ActingAs(user).Get("/"), "Home").AssertSee("Proxmox node pve2 is offline")

	c.ActingAs(user).From("/proxmox").PostJSON("/proxmox/power", map[string]any{"vmid": 102, "action": "start"}).AssertRedirect("/proxmox")
	c.ActingAs(user).From("/proxmox").PostJSON("/proxmox/power", map[string]any{"vmid": 900, "action": "start"}).AssertInvalid("vmid")
	c.ActingAs(user).From("/proxmox").PostJSON("/proxmox/power", map[string]any{"vmid": 555, "action": "start"}).AssertInvalid("vmid")
	c.ActingAs(user).From("/proxmox").PostJSON("/proxmox/power", map[string]any{"vmid": 101, "action": "explode"}).AssertInvalid("action")
	c.AssertDatabaseHas("audit_events", db.Values{"action": "proxmox.start", "subject": "pihole (102)"})

	tool := toolNamed(t, core.Tools(c.Context()), "proxmox_power")
	if _, err := tools.Run(c.Context(), user, tool, jsontext.Value(`{"vmid":101,"action":"reboot"}`)); err != nil {
		t.Fatal(err)
	}
	status, err := tools.Run(c.Context(), user, toolNamed(t, core.Tools(c.Context()), "proxmox_status"), jsontext.Value(`{}`))
	if err != nil || status == nil {
		t.Fatalf("proxmox_status = %v, %v", status, err)
	}
	if want := []string{"pve1/lxc/102/status/start", "pve1/qemu/101/status/reboot"}; !slices.Equal(powered, want) {
		t.Fatalf("Proxmox got %v, want %v", powered, want)
	}
}

func TestAlertsListFiringAndSilence(t *testing.T) {
	c := tests.New(t)
	user := tests.Lab(t, c)
	var silences []map[string]any
	var mu sync.Mutex
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v2/status":
			io.WriteString(w, `{"cluster":{"status":"ready"}}`)
		case "/api/v2/alerts":
			if r.URL.Query().Get("silenced") != "false" {
				t.Errorf("alerts asked without silenced=false: %s", r.URL.RawQuery)
			}
			io.WriteString(w, `[
				{"fingerprint":"aaa","labels":{"alertname":"DiskFilling","severity":"warning","instance":"nas-1"},"annotations":{"summary":"Pool data is 91% full"},"startsAt":"2026-12-13T10:00:00Z"},
				{"fingerprint":"bbb","labels":{"alertname":"NodeDown","severity":"critical","instance":"node-3"},"annotations":{"summary":"node-3 stopped answering"},"startsAt":"2026-12-13T11:00:00Z"}
			]`)
		case "/api/v2/silences":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			mu.Lock()
			silences = append(silences, body)
			mu.Unlock()
			io.WriteString(w, `{"silenceID":"s-1"}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	c.ActingAs(user).Get("/alerts").AssertNotFound()
	c.ActingAs(user).From("/modules").PutJSON("/modules/alerts", map[string]any{"enabled": true, "settings": map[string]any{"url": server.URL + "/api/v2"}}).AssertRedirect("/modules")

	page := tests.Page(c.ActingAs(user).Get("/alerts"), "Alerts/Index")
	page.AssertSeeInOrder("NodeDown", "DiskFilling")
	tests.Page(c.ActingAs(user).Get("/"), "Home").AssertSee("node-3 stopped answering")

	c.ActingAs(user).From("/alerts").PostJSON("/alerts/silences", map[string]any{"fingerprint": "bbb", "duration": "4h"}).AssertRedirect("/alerts")
	c.ActingAs(user).From("/alerts").PostJSON("/alerts/silences", map[string]any{"fingerprint": "zzz", "duration": "4h"}).AssertInvalid("fingerprint")
	c.ActingAs(user).From("/alerts").PostJSON("/alerts/silences", map[string]any{"fingerprint": "bbb", "duration": "1y"}).AssertInvalid("duration")
	c.AssertDatabaseHas("audit_events", db.Values{"action": "alerts.silenced", "subject": "NodeDown"})

	if _, err := tools.Run(c.Context(), user, toolNamed(t, core.Tools(c.Context()), "alerts_silence"), jsontext.Value(`{"fingerprint":"aaa","duration":"1h"}`)); err != nil {
		t.Fatal(err)
	}
	if len(silences) != 2 {
		t.Fatalf("Alertmanager got %d silences, want 2", len(silences))
	}
	if silences[0]["createdBy"] != "Sam Rivera (Rackhand)" || len(silences[0]["matchers"].([]any)) != 3 {
		t.Fatalf("silence = %v", silences[0])
	}
}
