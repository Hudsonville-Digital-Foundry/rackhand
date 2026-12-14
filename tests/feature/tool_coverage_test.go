package feature_test

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"testing"

	"rackhand/core"
	"rackhand/tests"
	"rackhand/tools"
)

// toolsFor says which AI tool does what each route does, so Claude can do anything a person can in
// the app. Every signed-in route that changes something needs an entry here, or one in
// withoutTools saying why it has none. A new route that has neither fails
// TestEveryActionHasATool: write its tool in package tools and add it here.
var toolsFor = map[string][]string{
	"DELETE /notifications/devices/{device}": {"notifications_remove_device"},
	"POST /notifications/tests":              {"notifications_send_test"},
	"POST /sites":                            {"sites_create"},
	"PUT /sites/{site}":                      {"sites_update"},
	"DELETE /sites/{site}":                   {"sites_delete"},
	"POST /racks":                            {"racks_create"},
	"PUT /racks/{rack}":                      {"racks_update"},
	"DELETE /racks/{rack}":                   {"racks_delete"},
	"POST /devices":                          {"devices_create"},
	"PUT /devices/{device}":                  {"devices_update"},
	"DELETE /devices/{device}":               {"devices_delete"},
	"POST /ports":                            {"ports_create"},
	"PUT /ports/{port}":                      {"ports_update"},
	"DELETE /ports/{port}":                   {"ports_delete"},
	"POST /devices/{device}/faceplate-ports": {"ports_add_from_faceplate"},
	"POST /cables":                           {"cables_create"},
	"PUT /cables/{cable}":                    {"cables_update"},
	"DELETE /cables/{cable}":                 {"cables_delete"},
	"POST /services":                         {"services_create"},
	"PUT /services/{service}":                {"services_update"},
	"DELETE /services/{service}":             {"services_delete"},
	"POST /service-imports":                  {"services_import"},
	"POST /service-checks":                   {"checks_run"},
	"PUT /modules/{module}":                  {"modules_update"},
	"PUT /settings/theme":                    {"theme_update"},
	"POST /proxmox/power":                    {"proxmox_power"},
	"POST /alerts/silences":                  {"alerts_silence"},
	"POST /truenas/scrubs":                   {"truenas_scrub"},
	"POST /truenas/replications":             {"truenas_replicate"},
	"POST /unifi/restarts":                   {"unifi_restart"},
	"POST /unifi/power-cycles":               {"unifi_power_cycle"},
	"POST /kubernetes/restarts":              {"kubernetes_restart"},
	"POST /kubernetes/reconciles":            {"kubernetes_reconcile"},
	"POST /backups/runs":                     {"backups_run"},
}

var withoutTools = map[string]string{
	"POST /notifications/devices":          "Turns notifications on for the browser in use; the subscription comes from that browser, so an MCP client has none to give.",
	"POST /logout":                         "Signs the person out of the browser.",
	"PUT /current-site":                    "Picks the site the pages show; every tool takes a site argument instead.",
	"POST /settings/logins":                "Sets someone's password, which a person does themselves.",
	"DELETE /settings/logins/{user}":       "Decides who can sign in, which a person does themselves.",
	"DELETE /settings/sso":                 "Unlinks single sign-on from the browser, which a person does themselves.",
	"POST /settings/connections":           "Makes an MCP token, which an MCP client can't use to make more.",
	"DELETE /settings/connections/{token}": "Disconnects an MCP client, which a person does themselves.",
	"POST /oauth/authorize":                "The person's own consent to an MCP client.",
	"PUT /settings/password":               "Changes the person's own password, a secret an MCP client shouldn't hold or set.",
}

// action is a signed-in route that changes something.
func action(method string, middleware []string) bool {
	return method != "GET" && method != "HEAD" && slices.ContainsFunc(middleware, func(m string) bool { return strings.HasSuffix(m, "auth.Authenticate") })
}

func TestEveryActionHasATool(t *testing.T) {
	c := tests.New(t)
	res := c.Command("route:list --json").AssertSuccessful()
	var routes []struct {
		Methods    []string `json:"methods"`
		URI        string   `json:"uri"`
		Middleware []string `json:"middleware"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &routes); err != nil {
		t.Fatal(err)
	}

	all := core.AllTools(core.RegistryFrom(c.Context()))
	seen := map[string]bool{}
	for _, route := range routes {
		for _, method := range route.Methods {
			if !action(method, route.Middleware) {
				continue
			}
			key := method + " " + route.URI
			seen[key] = true
			names, covered := toolsFor[key]
			if _, exempt := withoutTools[key]; !covered && !exempt {
				t.Errorf("%s has no AI tool. Add one in package tools, then list it in toolsFor in tests/feature/tool_coverage_test.go "+
					"(or say why it has none in withoutTools).", key)
			}
			for _, name := range names {
				if !slices.ContainsFunc(all, func(tool tools.Tool) bool { return tool.Name == name }) {
					t.Errorf("toolsFor lists %s for %s, and there's no such tool.", name, key)
				}
			}
		}
	}
	for key := range toolsFor {
		if !seen[key] {
			t.Errorf("toolsFor lists %s, which isn't a route any more.", key)
		}
	}
	for key := range withoutTools {
		if !seen[key] {
			t.Errorf("withoutTools lists %s, which isn't a route any more.", key)
		}
	}
}

func TestToolsFollowTheNamingRule(t *testing.T) {
	c := tests.New(t)
	snake := regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z0-9]+)+$`)
	areas := []string{"sites", "racks", "devices", "ports", "cables", "services", "theme", "audit", "modules"}
	for _, module := range core.RegistryFrom(c.Context()).Modules() {
		areas = append(areas, module.Manifest().ID)
	}
	names := map[string]bool{}
	for _, tool := range core.AllTools(core.RegistryFrom(c.Context())) {
		if names[tool.Name] {
			t.Errorf("two tools are named %s", tool.Name)
		}
		names[tool.Name] = true

		if !snake.MatchString(tool.Name) || len(tool.Name) > 64 {
			t.Errorf("%s isn't snake_case of 64 characters at most", tool.Name)
		}
		if !slices.ContainsFunc(areas, func(area string) bool { return strings.HasPrefix(tool.Name, area+"_") }) {
			t.Errorf("%s doesn't start with one of the areas %s", tool.Name, strings.Join(areas, ", "))
		}
		if tool.Title == "" || tool.Description == "" || tool.Schema == nil || tool.Run == nil {
			t.Errorf("%s needs a title, a description, a schema, and Run", tool.Name)
		}
		if tool.Effect != tools.Read && tool.Effect != tools.Write {
			t.Errorf("%s has effect %q; use tools.Read or tools.Write", tool.Name, tool.Effect)
		}
	}
}
