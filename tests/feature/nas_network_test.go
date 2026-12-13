package feature_test

import (
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/coder/websocket"
	"go.laravel.com/db"

	"rackhand/core"
	"rackhand/models"
	"rackhand/tests"
	"rackhand/tools"
)

// fakeTrueNAS answers JSON-RPC like a TrueNAS with one healthy pool, one degraded pool, a failed
// replication, and an alert, and records the methods it's asked to run.
func fakeTrueNAS(t *testing.T, ran *[]string) *httptest.Server {
	t.Helper()
	var mu sync.Mutex
	results := map[string]string{
		"system.info": `{"hostname":"nas.lab","version":"TrueNAS-25.10.1","uptime_seconds":86400.5}`,
		"pool.query": `[{"id":1,"name":"tank","status":"ONLINE","healthy":true,"size":1000,"allocated":600,"free":400,
			"scan":{"function":"SCRUB","state":"FINISHED","percentage":100,"errors":0,"start_time":{"$date":1765000000000},"end_time":{"$date":1765003600000}}},
			{"id":2,"name":"fast","status":"DEGRADED","healthy":false,"size":100,"allocated":10,"free":90,"scan":null}]`,
		"pool.snapshottask.query": `[{"id":1,"dataset":"tank/photos","enabled":true,"state":{"state":"FINISHED","datetime":{"$date":1765000000000}}}]`,
		"replication.query":       `[{"id":4,"name":"tank to offsite","enabled":true,"state":{"state":"ERROR","error":"No route to host","datetime":{"$date":1765000000000}}}]`,
		"alert.list": `[{"level":"CRITICAL","formatted":"Pool <b>fast</b> state is DEGRADED","dismissed":false,"datetime":{"$date":1765000000000}},
			{"level":"INFO","formatted":"Dismissed one","dismissed":true}]`,
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/current" {
			http.NotFound(w, r)
			return
		}
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow()
		signedIn := false
		for {
			_, data, err := conn.Read(context.Background())
			if err != nil {
				return
			}
			var req struct {
				ID     int               `json:"id"`
				Method string            `json:"method"`
				Params []json.RawMessage `json:"params"`
			}
			_ = json.Unmarshal(data, &req)
			// An event in between answers, which the client must skip.
			_ = conn.Write(context.Background(), websocket.MessageText, []byte(`{"jsonrpc":"2.0","method":"collection_update","params":{}}`))
			result, rpcErr := "null", ""
			switch {
			case req.Method == "auth.login_ex":
				var login map[string]string
				_ = json.Unmarshal(req.Params[0], &login)
				if login["api_key"] == "1-good" && login["username"] == "rackhand" {
					signedIn, result = true, `{"response_type":"SUCCESS"}`
				} else {
					result = `{"response_type":"AUTH_ERR"}`
				}
			case !signedIn:
				rpcErr = `{"code":-32001,"message":"Not authenticated"}`
			case results[req.Method] != "":
				result = results[req.Method]
			case req.Method == "pool.scrub.run" || req.Method == "replication.run":
				mu.Lock()
				*ran = append(*ran, req.Method+" "+string(req.Params[0]))
				mu.Unlock()
				result = "42"
			default:
				rpcErr = `{"code":-32601,"message":"Method not found"}`
			}
			answer := `{"jsonrpc":"2.0","id":` + itoa(int64(req.ID)) + `,"result":` + result + `}`
			if rpcErr != "" {
				answer = `{"jsonrpc":"2.0","id":` + itoa(int64(req.ID)) + `,"error":` + rpcErr + `}`
			}
			_ = conn.Write(context.Background(), websocket.MessageText, []byte(answer))
		}
	}))
	t.Cleanup(server.Close)

	return server
}

func TestTrueNASShowsPoolsAndStartsJobs(t *testing.T) {
	c := tests.New(t)
	user := tests.Lab(t, c)
	var ran []string
	server := fakeTrueNAS(t, &ran)

	c.ActingAs(user).Get("/truenas").AssertNotFound()
	settings := map[string]any{"url": server.URL, "username": "rackhand", "api_key": "1-bad"}
	c.ActingAs(user).From("/modules").PutJSON("/modules/truenas", map[string]any{"enabled": true, "settings": settings}).AssertInvalid("settings.api_key")
	settings["api_key"] = "1-good"
	c.ActingAs(user).From("/modules").PutJSON("/modules/truenas", map[string]any{"enabled": true, "settings": settings}).AssertRedirect("/modules")
	tests.Page(c.ActingAs(user).Get("/modules"), "Modules/Index").AssertDontSee("1-good")

	c.ActingAs(user).From("/devices").PostJSON("/devices", map[string]any{"site_id": tests.Site(t, c).ID, "name": "NAS", "kind": "storage", "height": 2, "face": "front"}).AssertRedirect("/devices")
	page := tests.Page(c.ActingAs(user).Get("/truenas"), "TrueNAS/Index")
	page.AssertSee("tank").AssertSee("tank to offsite").AssertSee("No route to host").AssertDontSee("Dismissed one")
	if page.Prop[map[string]any]("nas.system")["device_id"] == nil {
		t.Fatal("the NAS device in the rack plan isn't linked to TrueNAS")
	}
	tests.Page(c.ActingAs(user).Get("/"), "Home").
		AssertSee("Pool fast is degraded").AssertSee("Replication tank to offsite failed").AssertSee("TrueNAS: Pool fast state is DEGRADED")

	c.ActingAs(user).From("/truenas").PostJSON("/truenas/scrubs", map[string]any{"pool": "tank"}).AssertRedirect("/truenas")
	c.ActingAs(user).From("/truenas").PostJSON("/truenas/scrubs", map[string]any{"pool": "nope"}).AssertInvalid("pool")
	c.ActingAs(user).From("/truenas").PostJSON("/truenas/replications", map[string]any{"replication": 9}).AssertInvalid("replication")
	if _, err := tools.Run(c.Context(), user, toolNamed(t, core.Tools(c.Context()), "truenas_replicate"), jsontext.Value(`{"replication":4}`)); err != nil {
		t.Fatal(err)
	}
	if want := []string{`pool.scrub.run "tank"`, "replication.run 4"}; !slices.Equal(ran, want) {
		t.Fatalf("TrueNAS ran %v, want %v", ran, want)
	}
	c.AssertDatabaseHas("audit_events", db.Values{"action": "truenas.scrub", "subject": "tank"})
	c.AssertDatabaseHas("audit_events", db.Values{"action": "truenas.replicate", "subject": "tank to offsite"})
}

func TestUniFiShowsDevicesAndChecksCables(t *testing.T) {
	c := tests.New(t)
	user := tests.Lab(t, c)
	var posts []string
	var mu sync.Mutex
	const prefix = "/proxy/network/integration/v1"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-API-KEY") != "good-key" {
			w.WriteHeader(http.StatusUnauthorized)
			io.WriteString(w, `{"statusCode":401,"message":"Unauthorized"}`)
			return
		}
		path := strings.TrimPrefix(r.URL.Path, prefix)
		if r.Method == http.MethodPost {
			body, _ := io.ReadAll(r.Body)
			mu.Lock()
			posts = append(posts, path+" "+string(body))
			mu.Unlock()
			return
		}
		switch path {
		case "/sites":
			io.WriteString(w, `{"offset":0,"limit":200,"count":2,"totalCount":2,"data":[{"id":"s-other","internalReference":"abc","name":"Garage"},{"id":"s-1","internalReference":"default","name":"Default"}]}`)
		case "/sites/s-1/devices":
			io.WriteString(w, `{"offset":0,"limit":200,"count":3,"totalCount":3,"data":[
				{"id":"d-sw","name":"Core Switch","model":"USW-Pro-24","ipAddress":"10.0.0.2","macAddress":"aa","state":"ONLINE","firmwareVersion":"7.1","firmwareUpdatable":true,"features":["switching"],"interfaces":["ports"]},
				{"id":"d-ap","name":"Office AP","model":"U7-Pro","ipAddress":"10.0.0.3","macAddress":"bb","state":"ONLINE","features":["accessPoint"],"interfaces":["radios"]},
				{"id":"d-old","name":"Shed AP","model":"U6-Lite","ipAddress":"10.0.0.4","macAddress":"cc","state":"OFFLINE","features":["accessPoint"],"interfaces":["radios"]}]}`)
		case "/sites/s-1/devices/d-sw":
			io.WriteString(w, `{"id":"d-sw","interfaces":{"ports":[
				{"idx":1,"state":"UP","connector":"RJ45","speedMbps":1000,"maxSpeedMbps":1000,"poe":{"enabled":true,"state":"UP","standard":"802.3at","type":2}},
				{"idx":2,"state":"DOWN","connector":"RJ45","maxSpeedMbps":1000},
				{"idx":25,"state":"UP","connector":"SFPPLUS","speedMbps":10000,"maxSpeedMbps":10000}]}}`)
		case "/sites/s-1/devices/d-sw/statistics/latest", "/sites/s-1/devices/d-ap/statistics/latest":
			io.WriteString(w, `{"uptimeSec":3600,"cpuUtilizationPct":12.5,"memoryUtilizationPct":40,"interfaces":{}}`)
		case "/sites/s-1/clients":
			io.WriteString(w, `{"offset":0,"limit":200,"count":3,"totalCount":3,"data":[
				{"type":"WIRED","id":"c1","name":"hv-1","uplinkDeviceId":"d-sw"},
				{"type":"WIRELESS","id":"c2","name":"phone","uplinkDeviceId":"d-ap"},
				{"type":"WIRELESS","id":"c3","name":"laptop","uplinkDeviceId":"d-ap"}]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	c.ActingAs(user).Get("/unifi").AssertNotFound()
	settings := map[string]any{"url": server.URL, "api_key": "bad-key"}
	c.ActingAs(user).From("/modules").PutJSON("/modules/unifi", map[string]any{"enabled": true, "settings": settings}).AssertInvalid("settings")
	settings["api_key"], settings["site"] = "good-key", "Nowhere"
	c.ActingAs(user).From("/modules").PutJSON("/modules/unifi", map[string]any{"enabled": true, "settings": settings}).AssertInvalid("settings.site")
	settings["site"] = ""
	c.ActingAs(user).From("/modules").PutJSON("/modules/unifi", map[string]any{"enabled": true, "settings": settings}).AssertRedirect("/modules")

	// The rack plan: the switch by address, a server, and cables to ports 1, 2, 9, and one planned.
	site := tests.Site(t, c).ID
	for _, d := range []map[string]any{
		{"name": "switch", "kind": "switch", "address": "10.0.0.2"},
		{"name": "hv-1", "kind": "server"},
	} {
		d["site_id"], d["height"], d["face"] = site, 1, "front"
		c.ActingAs(user).From("/devices").PostJSON("/devices", d).AssertRedirect("/devices")
	}
	plan := tests.All[models.Device](t, c)
	sw, hv := plan[0].ID, plan[1].ID
	for _, cable := range []map[string]any{
		{"from_device_id": hv, "from_port": "eno1", "to_device_id": sw, "to_port": "Port 1", "label": "A1"},
		{"from_device_id": sw, "from_port": "2", "to_device_id": hv, "to_port": "eno2", "label": "A2"},
		{"from_device_id": hv, "to_device_id": sw, "to_port": "9", "label": "A3"},
		{"from_device_id": hv, "to_device_id": sw, "to_port": "3", "label": "A4", "planned": true},
	} {
		cable["site_id"], cable["kind"] = site, "ethernet"
		c.ActingAs(user).From("/cables").PostJSON("/cables", cable).AssertRedirect("/cables")
	}

	page := tests.Page(c.ActingAs(user).Get("/unifi"), "UniFi/Index")
	page.AssertSee("Core Switch").AssertSee("Office AP")
	type check struct {
		Label string `json:"label"`
		Port  int    `json:"port"`
		State string `json:"state"`
	}
	checks := page.Prop[[]check]("network.cables")
	want := []check{{"Cable A1", 1, "up"}, {"Cable A2", 2, "down"}, {"Cable A3", 9, "missing"}}
	if !slices.Equal(checks, want) {
		t.Fatalf("cable checks = %+v, want %+v", checks, want)
	}
	if page.Prop[int]("network.wireless") != 2 || page.Prop[int]("network.wired") != 1 {
		t.Fatal("client counts are wrong")
	}
	tests.Page(c.ActingAs(user).Get("/"), "Home").AssertSee("UniFi Shed AP is offline").AssertSee("Cable A2 has no link")

	c.ActingAs(user).From("/unifi").PostJSON("/unifi/power-cycles", map[string]any{"device": "d-sw", "port": 1}).AssertRedirect("/unifi")
	c.ActingAs(user).From("/unifi").PostJSON("/unifi/power-cycles", map[string]any{"device": "d-sw", "port": 25}).AssertInvalid("port")
	c.ActingAs(user).From("/unifi").PostJSON("/unifi/restarts", map[string]any{"device": "d-old"}).AssertInvalid("device")
	if _, err := tools.Run(c.Context(), user, toolNamed(t, core.Tools(c.Context()), "unifi_restart"), jsontext.Value(`{"device":"office ap"}`)); err != nil {
		t.Fatal(err)
	}
	wantPosts := []string{`/sites/s-1/devices/d-sw/interfaces/ports/1/actions {"action":"POWER_CYCLE"}`, `/sites/s-1/devices/d-ap/actions {"action":"RESTART"}`}
	if !slices.Equal(posts, wantPosts) {
		t.Fatalf("UniFi got %v, want %v", posts, wantPosts)
	}
	c.AssertDatabaseHas("audit_events", db.Values{"action": "unifi.power_cycle", "subject": "Core Switch port 1"})
}
