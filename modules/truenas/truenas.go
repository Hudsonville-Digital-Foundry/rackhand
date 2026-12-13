// Package truenas is the TrueNAS module: pools with their health, space and last scrub, periodic
// snapshot tasks, replication tasks, and TrueNAS's own alerts, with starting a scrub or a
// replication now. It talks JSON-RPC to the middleware with an API key, so it can do only what that
// key's user is allowed to.
package truenas

import (
	"context"
	"fmt"
	"html"
	"regexp"
	"slices"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"rackhand/actions"
	"rackhand/core"
	"rackhand/live"
	"rackhand/tools"
)

const ID = "truenas"

type Module struct {
	core.Defaults
}

func New() *Module { return &Module{} }

func (*Module) Manifest() core.Manifest {
	return core.Manifest{
		ID: ID, Name: "TrueNAS", Icon: "hard-drive",
		Description: "Pools, scrubs, snapshot tasks, replication and alerts from TrueNAS, with scrub and replicate now.",
	}
}

func (*Module) Fields() []core.Field {
	return []core.Field{
		{Key: "url", Label: "Address", Kind: "url", Required: true, Placeholder: "https://nas.lab.example", Help: "The address you open TrueNAS at. Needs TrueNAS 25.04 or newer."},
		{Key: "username", Label: "User", Placeholder: "truenas_admin", Help: "The user the API key belongs to."},
		{Key: "api_key", Label: "API key", Secret: true, Required: true, Help: "Make one under your user menu, API Keys."},
		{Key: "skip_tls_verify", Label: "Accept a self-signed certificate", Kind: "boolean", Help: "TrueNAS serves its own certificate unless you gave it one."},
	}
}

func (*Module) Navigation() []core.NavItem {
	return []core.NavItem{{Label: "TrueNAS", Href: "/truenas", Icon: "hard-drive"}}
}

func (*Module) Test(ctx context.Context, settings core.Settings) error {
	c, err := connect(ctx, settings)
	if err != nil {
		return err
	}
	defer c.close()

	return c.call(ctx, "system.info", nil, nil)
}

func (m *Module) Register(app *laravel.Registrar) error {
	app.Web(func(route *routing.Router, _ *config.Config) {
		route.Middleware(auth.Authenticate{}, core.RequireEnabled(ID)).Group(func(route *routing.Router) {
			route.Get("/truenas", Index)
			route.Post("/truenas/scrubs", ScrubStore).Middleware(middleware.ThrottlePerMinute(10).WithBucket("truenas-scrubs"))
			route.Post("/truenas/replications", ReplicationStore).Middleware(middleware.ThrottlePerMinute(10).WithBucket("truenas-replications"))
		})
	})

	return nil
}

func (*Module) Tools() []tools.Tool { return moduleTools() }

// Notices puts an unhealthy pool, a failed snapshot or replication task, TrueNAS's own serious
// alerts, or a TrueNAS Rackhand can't reach on Home.
func (*Module) Notices(ctx context.Context) []core.Notice {
	nas, err := Load(ctx)
	if err != nil {
		return []core.Notice{{Module: ID, Level: "warning", Title: "Rackhand can't reach TrueNAS", Detail: err.Error(), Href: "/truenas"}}
	}
	notices := []core.Notice{}
	for _, pool := range nas.Pools {
		if !pool.Healthy {
			notices = append(notices, core.Notice{Module: ID, Level: "critical", Title: "Pool " + pool.Name + " is " + strings.ToLower(pool.Status), Href: "/truenas"})
		}
	}
	for _, task := range nas.Snapshots {
		if task.Enabled && task.State == "ERROR" {
			notices = append(notices, core.Notice{Module: ID, Level: "warning", Title: "Snapshots of " + task.Dataset + " failed", Detail: task.Error, Href: "/truenas"})
		}
	}
	for _, task := range nas.Replications {
		if task.Enabled && task.State == "ERROR" {
			notices = append(notices, core.Notice{Module: ID, Level: "warning", Title: "Replication " + task.Name + " failed", Detail: task.Error, Href: "/truenas"})
		}
	}
	for _, alert := range nas.Alerts {
		if level := noticeLevel(alert.Level); level != "" {
			notices = append(notices, core.Notice{Module: ID, Level: level, Title: "TrueNAS: " + alert.Text, Href: "/truenas"})
		}
	}

	return notices
}

func noticeLevel(level string) string {
	switch level {
	case "CRITICAL", "ALERT", "EMERGENCY":
		return "critical"
	case "ERROR":
		return "warning"
	}
	return ""
}

type System struct {
	Hostname string `json:"hostname"`
	Version  string `json:"version"`
	Uptime   int64  `json:"uptime"`
	DeviceID *int64 `json:"device_id"`
}

type Scan struct {
	Function   string  `json:"function"`
	State      string  `json:"state"`
	Percentage float64 `json:"percentage"`
	Errors     int64   `json:"errors"`
	StartTime  stamp   `json:"start_time"`
	EndTime    stamp   `json:"end_time"`
}

type Pool struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	Healthy   bool   `json:"healthy"`
	Size      int64  `json:"size"`
	Allocated int64  `json:"allocated"`
	Free      int64  `json:"free"`
	Scan      *Scan  `json:"scan"`
}

// Scrubbing says whether a scrub is running on the pool now.
func (p Pool) Scrubbing() bool {
	return p.Scan != nil && p.Scan.Function == "SCRUB" && p.Scan.State == "SCANNING"
}

type SnapshotTask struct {
	ID      int64  `json:"id"`
	Dataset string `json:"dataset"`
	Enabled bool   `json:"enabled"`
	State   string `json:"state"`
	LastRun stamp  `json:"last_run"`
	Error   string `json:"error"`
}

type Replication struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Enabled      bool   `json:"enabled"`
	State        string `json:"state"`
	LastRun      stamp  `json:"last_run"`
	Error        string `json:"error"`
	LastSnapshot string `json:"last_snapshot"`
}

type Alert struct {
	Level string `json:"level"`
	Text  string `json:"text"`
	At    stamp  `json:"at"`
}

type NAS struct {
	System       System         `json:"system"`
	Pools        []Pool         `json:"pools"`
	Snapshots    []SnapshotTask `json:"snapshots"`
	Replications []Replication  `json:"replications"`
	Alerts       []Alert        `json:"alerts"`
}

type taskState struct {
	State        string `json:"state"`
	Datetime     stamp  `json:"datetime"`
	Error        string `json:"error"`
	LastSnapshot string `json:"last_snapshot"`
}

var tags = regexp.MustCompile(`<[^>]*>`)

// Load reads the NAS now, over one connection.
func Load(ctx context.Context) (NAS, error) {
	settings, err := core.SettingsOf(ctx, ID)
	if err != nil {
		return NAS{}, err
	}
	c, err := connect(ctx, settings)
	if err != nil {
		return NAS{}, err
	}
	defer c.close()

	nas := NAS{Pools: []Pool{}, Snapshots: []SnapshotTask{}, Replications: []Replication{}, Alerts: []Alert{}}
	var info struct {
		Hostname      string  `json:"hostname"`
		Version       string  `json:"version"`
		UptimeSeconds float64 `json:"uptime_seconds"`
	}
	if err := c.call(ctx, "system.info", nil, &info); err != nil {
		return NAS{}, err
	}
	nas.System = System{Hostname: info.Hostname, Version: info.Version, Uptime: int64(info.UptimeSeconds)}
	if devices, err := actions.Devices(ctx, 0); err == nil {
		short, _, _ := strings.Cut(info.Hostname, ".")
		for _, d := range devices {
			if short != "" && strings.EqualFold(d.Name, short) {
				nas.System.DeviceID = &d.ID
			}
		}
	}

	if err := c.call(ctx, "pool.query", nil, &nas.Pools); err != nil {
		return NAS{}, err
	}

	var snapshots []struct {
		ID      int64     `json:"id"`
		Dataset string    `json:"dataset"`
		Enabled bool      `json:"enabled"`
		State   taskState `json:"state"`
	}
	if err := c.call(ctx, "pool.snapshottask.query", nil, &snapshots); err != nil {
		return NAS{}, err
	}
	for _, s := range snapshots {
		nas.Snapshots = append(nas.Snapshots, SnapshotTask{ID: s.ID, Dataset: s.Dataset, Enabled: s.Enabled, State: s.State.State, LastRun: s.State.Datetime, Error: s.State.Error})
	}

	var replications []struct {
		ID      int64     `json:"id"`
		Name    string    `json:"name"`
		Enabled bool      `json:"enabled"`
		State   taskState `json:"state"`
	}
	if err := c.call(ctx, "replication.query", nil, &replications); err != nil {
		return NAS{}, err
	}
	for _, r := range replications {
		nas.Replications = append(nas.Replications, Replication{
			ID: r.ID, Name: r.Name, Enabled: r.Enabled, State: r.State.State, LastRun: r.State.Datetime, Error: r.State.Error, LastSnapshot: r.State.LastSnapshot,
		})
	}

	var alerts []struct {
		Level     string `json:"level"`
		Formatted string `json:"formatted"`
		Text      string `json:"text"`
		Dismissed bool   `json:"dismissed"`
		Datetime  stamp  `json:"datetime"`
	}
	if err := c.call(ctx, "alert.list", nil, &alerts); err != nil {
		return NAS{}, err
	}
	for _, a := range alerts {
		if a.Dismissed {
			continue
		}
		text := a.Formatted
		if text == "" {
			text = a.Text
		}
		text = strings.Join(strings.Fields(html.UnescapeString(tags.ReplaceAllString(text, " "))), " ")
		nas.Alerts = append(nas.Alerts, Alert{Level: a.Level, Text: text, At: a.Datetime})
	}

	slices.SortFunc(nas.Pools, func(a, b Pool) int { return strings.Compare(a.Name, b.Name) })
	slices.SortFunc(nas.Snapshots, func(a, b SnapshotTask) int { return strings.Compare(a.Dataset, b.Dataset) })
	slices.SortFunc(nas.Replications, func(a, b Replication) int { return strings.Compare(a.Name, b.Name) })

	return nas, nil
}

// Scrub starts a scrub of a pool now, whenever the last one ran.
func Scrub(ctx context.Context, name string) error {
	nas, err := Load(ctx)
	if err != nil {
		return &actions.Problem{Field: "truenas", Message: "Rackhand can't reach TrueNAS: " + err.Error() + "."}
	}
	i := slices.IndexFunc(nas.Pools, func(p Pool) bool { return p.Name == name })
	if i < 0 {
		return &actions.Problem{Field: "pool", Message: "There's no pool called " + name + "."}
	}
	if nas.Pools[i].Scrubbing() {
		return &actions.Problem{Field: "pool", Message: name + " is already being scrubbed."}
	}

	if err := run(ctx, "pool.scrub.run", name, 0); err != nil {
		return &actions.Problem{Field: "truenas", Message: "TrueNAS didn't start the scrub: " + err.Error() + "."}
	}
	actions.Audit(ctx, "truenas.scrub", name, map[string]any{})
	live.Changed(ctx, "started a scrub of "+name)

	return nil
}

// Replicate runs a replication task now.
func Replicate(ctx context.Context, id int64) error {
	nas, err := Load(ctx)
	if err != nil {
		return &actions.Problem{Field: "truenas", Message: "Rackhand can't reach TrueNAS: " + err.Error() + "."}
	}
	i := slices.IndexFunc(nas.Replications, func(r Replication) bool { return r.ID == id })
	if i < 0 {
		return &actions.Problem{Field: "replication", Message: fmt.Sprintf("There's no replication task %d.", id)}
	}
	task := nas.Replications[i]
	if task.State == "RUNNING" {
		return &actions.Problem{Field: "replication", Message: task.Name + " is already running."}
	}

	if err := run(ctx, "replication.run", id); err != nil {
		return &actions.Problem{Field: "truenas", Message: "TrueNAS didn't start it: " + err.Error() + "."}
	}
	actions.Audit(ctx, "truenas.replicate", task.Name, map[string]any{"id": id})
	live.Changed(ctx, "started replication "+task.Name)

	return nil
}

// run calls a method that starts a TrueNAS job; the job carries on after the call returns.
func run(ctx context.Context, method string, params ...any) error {
	settings, err := core.SettingsOf(ctx, ID)
	if err != nil {
		return err
	}
	c, err := connect(ctx, settings)
	if err != nil {
		return err
	}
	defer c.close()

	return c.call(ctx, method, params, nil)
}
