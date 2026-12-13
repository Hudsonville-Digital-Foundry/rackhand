// Package alerts is the Alerts module: what Alertmanager has firing, on Home and on its own page,
// with silences. It reads the Alertmanager v2 API; Alertmanager keeps paging as before, so Rackhand
// being down never hides an alert.
package alerts

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"rackhand/actions"
	"rackhand/core"
	"rackhand/labnet"
	"rackhand/live"
	"rackhand/models"
	"rackhand/tools"
)

const ID = "alerts"

type Module struct {
	core.Defaults
}

func New() *Module { return &Module{} }

func (*Module) Manifest() core.Manifest {
	return core.Manifest{
		ID: ID, Name: "Alerts", Icon: "bell",
		Description: "What Alertmanager has firing, on Home and on its own page, with silences.",
	}
}

func (*Module) Fields() []core.Field {
	return []core.Field{
		{Key: "url", Label: "Alertmanager address", Kind: "url", Required: true, Placeholder: "http://alertmanager.monitoring:9093", Help: "Inside Kubernetes, the Alertmanager service's address."},
		{Key: "skip_tls_verify", Label: "Accept a self-signed certificate", Kind: "boolean"},
	}
}

func (*Module) Navigation() []core.NavItem {
	return []core.NavItem{{Label: "Alerts", Href: "/alerts", Icon: "bell"}}
}

func (*Module) Test(ctx context.Context, settings core.Settings) error {
	c, err := clientOf(settings)
	if err != nil {
		return err
	}
	var status map[string]any

	return c.do(ctx, http.MethodGet, "/status", nil, &status)
}

func (m *Module) Register(app *laravel.Registrar) error {
	app.Web(func(route *routing.Router, _ *config.Config) {
		route.Middleware(auth.Authenticate{}, core.RequireEnabled(ID)).Group(func(route *routing.Router) {
			route.Get("/alerts", Index)
			route.Post("/alerts/silences", SilenceStore).Middleware(middleware.ThrottlePerMinute(30).WithBucket("alert-silences"))
		})
	})
	app.Ticks(laravel.Tick{
		Name:   "alerts-watch",
		Every:  30 * time.Second,
		Jitter: 3 * time.Second,
		When:   func(host laravel.Host) bool { return host.IsServer() },
		Run:    Watch,
	})

	return nil
}

func (*Module) Tools() []tools.Tool { return moduleTools() }

// Notices puts every firing alert on Home, critical first.
func (*Module) Notices(ctx context.Context) []core.Notice {
	firing, err := Firing(ctx)
	if err != nil {
		return []core.Notice{{Module: ID, Level: "warning", Title: "Rackhand can't reach Alertmanager", Detail: err.Error(), Href: "/alerts"}}
	}
	notices := []core.Notice{}
	for _, a := range firing {
		level := "warning"
		if a.Severity == "critical" {
			level = "critical"
		} else if a.Severity == "info" || a.Severity == "none" {
			level = "info"
		}
		notices = append(notices, core.Notice{Module: ID, Level: level, Title: a.Name, Detail: a.Summary, Href: "/alerts"})
	}

	return notices
}

// Alert is one firing alert, as Rackhand shows it.
type Alert struct {
	Fingerprint string            `json:"fingerprint"`
	Name        string            `json:"name"`
	Severity    string            `json:"severity"`
	Summary     string            `json:"summary"`
	Description string            `json:"description"`
	Labels      map[string]string `json:"labels"`
	StartsAt    time.Time         `json:"starts_at"`
	Source      string            `json:"source"`
}

var severityOrder = map[string]int{"critical": 0, "warning": 1, "info": 2}

// Firing is every active alert that isn't silenced or inhibited, critical first, then oldest.
func Firing(ctx context.Context) ([]Alert, error) {
	c, err := clientFor(ctx)
	if err != nil {
		return nil, err
	}
	var raw []struct {
		Fingerprint  string            `json:"fingerprint"`
		Labels       map[string]string `json:"labels"`
		Annotations  map[string]string `json:"annotations"`
		StartsAt     time.Time         `json:"startsAt"`
		GeneratorURL string            `json:"generatorURL"`
	}
	query := "/alerts?active=true&silenced=false&inhibited=false"
	if err := c.do(ctx, http.MethodGet, query, nil, &raw); err != nil {
		return nil, err
	}

	alerts := make([]Alert, 0, len(raw))
	for _, a := range raw {
		summary := a.Annotations["summary"]
		if summary == "" {
			summary = a.Annotations["message"]
		}
		alerts = append(alerts, Alert{
			Fingerprint: a.Fingerprint, Name: a.Labels["alertname"], Severity: a.Labels["severity"], Summary: summary,
			Description: a.Annotations["description"], Labels: a.Labels, StartsAt: a.StartsAt, Source: a.GeneratorURL,
		})
	}
	sort.SliceStable(alerts, func(i, j int) bool {
		a, b := rank(alerts[i].Severity), rank(alerts[j].Severity)
		if a != b {
			return a < b
		}
		return alerts[i].StartsAt.Before(alerts[j].StartsAt)
	})

	return alerts, nil
}

func rank(severity string) int {
	if r, ok := severityOrder[severity]; ok {
		return r
	}
	return 3
}

// Durations are how long a silence from Rackhand can last.
var Durations = map[string]time.Duration{"1h": time.Hour, "4h": 4 * time.Hour, "1d": 24 * time.Hour, "1w": 7 * 24 * time.Hour}

// Silence mutes one firing alert, by its fingerprint, for a while. The silence matches the alert's
// exact labels, so other alerts with the same name keep firing.
func Silence(ctx context.Context, fingerprint, duration, comment string) (string, error) {
	length, ok := Durations[duration]
	if !ok {
		return "", &actions.Problem{Field: "duration", Message: "Choose 1h, 4h, 1d, or 1w."}
	}
	firing, err := Firing(ctx)
	if err != nil {
		return "", &actions.Problem{Field: "alerts", Message: "Rackhand can't reach Alertmanager: " + err.Error() + "."}
	}
	i := slices.IndexFunc(firing, func(a Alert) bool { return a.Fingerprint == fingerprint })
	if i < 0 {
		return "", &actions.Problem{Field: "fingerprint", Message: "That alert isn't firing any more."}
	}
	alert := firing[i]

	matchers := []map[string]any{}
	for name, value := range alert.Labels {
		matchers = append(matchers, map[string]any{"name": name, "value": value, "isRegex": false, "isEqual": true})
	}
	sort.Slice(matchers, func(i, j int) bool { return matchers[i]["name"].(string) < matchers[j]["name"].(string) })
	by := "Rackhand"
	if auth.ID(ctx) != "" {
		if user := models.CurrentUser(ctx); user != nil {
			by = user.Name + " (Rackhand)"
		}
	}
	if strings.TrimSpace(comment) == "" {
		comment = "Silenced from Rackhand"
	}
	now := date.Now(ctx)
	body := map[string]any{
		"matchers": matchers, "startsAt": now.UTC().Format(time.RFC3339), "endsAt": now.Add(length).UTC().Format(time.RFC3339),
		"createdBy": by, "comment": comment,
	}

	c, err := clientFor(ctx)
	if err != nil {
		return "", err
	}
	var created struct {
		SilenceID string `json:"silenceID"`
	}
	if err := c.do(ctx, http.MethodPost, "/silences", body, &created); err != nil {
		return "", &actions.Problem{Field: "alerts", Message: "Alertmanager didn't take the silence: " + err.Error() + "."}
	}

	actions.Audit(ctx, "alerts.silenced", alert.Name, map[string]any{"for": duration, "silence": created.SilenceID, "comment": comment})
	live.Changed(ctx, "silenced "+alert.Name+" for "+duration)

	return created.SilenceID, nil
}

// lastSeen is the set of firing alerts at the last watch, so open pages hear only about changes.
var lastSeen struct {
	sync.Mutex
	key string
}

// Watch checks Alertmanager every round and tells open pages when the firing set changes, so Home
// shows a new alert without a reload.
func Watch(ctx context.Context) error {
	if !core.Enabled(ctx, ID) {
		return nil
	}
	firing, err := Firing(ctx)
	if err != nil {
		slog.DebugContext(ctx, "alerts: couldn't reach Alertmanager", "error", err)
		return nil
	}
	keys := make([]string, 0, len(firing))
	for _, a := range firing {
		keys = append(keys, a.Fingerprint)
	}
	slices.Sort(keys)
	key := strings.Join(keys, ",")

	lastSeen.Lock()
	changed := lastSeen.key != key
	first := lastSeen.key == "" && key == ""
	lastSeen.key = key
	lastSeen.Unlock()
	if changed && !first {
		live.Changed(ctx, fmt.Sprintf("%d alerts firing", len(firing)))
	}

	return nil
}

type client struct {
	base string
	http *http.Client
}

func clientFor(ctx context.Context) (*client, error) {
	settings, err := core.SettingsOf(ctx, ID)
	if err != nil {
		return nil, err
	}

	return clientOf(settings)
}

func clientOf(settings core.Settings) (*client, error) {
	base := strings.TrimRight(strings.TrimSpace(settings["url"]), "/")
	base = strings.TrimSuffix(base, "/api/v2")
	u, err := url.Parse(base)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return nil, &actions.Problem{Field: "url", Message: "Enter Alertmanager's address, such as http://alertmanager.monitoring:9093."}
	}

	return &client{base: base + "/api/v2", http: labnet.Client(4*time.Second, settings.Bool("skip_tls_verify"))}, nil
}

func (c *client) do(ctx context.Context, method, path string, body, into any) error {
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := c.http.Do(req)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return fmt.Errorf("couldn't reach Alertmanager: %w", err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return err
	}
	if res.StatusCode >= 300 {
		return fmt.Errorf("Alertmanager answered %s", res.Status)
	}

	return json.Unmarshal(data, into)
}
