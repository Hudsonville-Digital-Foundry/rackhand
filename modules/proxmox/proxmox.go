// Package proxmox is the Proxmox VE module: the cluster's nodes and their load, every VM and
// container with its state, and starting, shutting down, rebooting, or stopping one. It talks to
// the Proxmox API with an API token, so it can do only what that token's role allows.
package proxmox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"rackhand/actions"
	"rackhand/core"
	"rackhand/labnet"
	"rackhand/live"
	"rackhand/tools"
)

const ID = "proxmox"

type Module struct {
	core.Defaults
}

func New() *Module { return &Module{} }

func (*Module) Manifest() core.Manifest {
	return core.Manifest{
		ID: ID, Name: "Proxmox", Icon: "server",
		Description: "Nodes, VMs and containers from Proxmox VE, with start, shut down, reboot and stop.",
	}
}

func (*Module) Fields() []core.Field {
	return []core.Field{
		{Key: "url", Label: "Address", Kind: "url", Required: true, Placeholder: "https://pve.lab.example:8006", Help: "Any node's web address; it sees the whole cluster."},
		{Key: "token_id", Label: "API token ID", Required: true, Placeholder: "rackhand@pve!rackhand", Help: "User, realm and token name. Give the token PVEAuditor to look, or PVEVMUser to start and stop too."},
		{Key: "token_secret", Label: "API token secret", Secret: true, Required: true},
		{Key: "skip_tls_verify", Label: "Accept a self-signed certificate", Kind: "boolean", Help: "Proxmox serves its own certificate unless you gave it one."},
	}
}

func (*Module) Navigation() []core.NavItem {
	return []core.NavItem{{Label: "Proxmox", Href: "/proxmox", Icon: "server"}}
}

func (*Module) Test(ctx context.Context, settings core.Settings) error {
	c, err := clientOf(settings)
	if err != nil {
		return err
	}
	var version struct {
		Version string `json:"version"`
	}

	return c.get(ctx, "/version", &version)
}

func (m *Module) Register(app *laravel.Registrar) error {
	app.Web(func(route *routing.Router, _ *config.Config) {
		route.Middleware(auth.Authenticate{}, core.RequireEnabled(ID)).Group(func(route *routing.Router) {
			route.Get("/proxmox", Index)
			route.Post("/proxmox/power", PowerStore).Middleware(middleware.ThrottlePerMinute(30).WithBucket("proxmox-power"))
		})
	})

	return nil
}

func (*Module) Tools() []tools.Tool { return moduleTools() }

// Notices puts an offline node, or a cluster Rackhand can't reach, on Home.
func (*Module) Notices(ctx context.Context) []core.Notice {
	cluster, err := Load(ctx)
	if err != nil {
		return []core.Notice{{Module: ID, Level: "warning", Title: "Rackhand can't reach Proxmox", Detail: err.Error(), Href: "/proxmox"}}
	}
	notices := []core.Notice{}
	for _, node := range cluster.Nodes {
		if node.Status != "online" {
			notices = append(notices, core.Notice{Module: ID, Level: "critical", Title: "Proxmox node " + node.Name + " is " + node.Status, Href: "/proxmox"})
		}
	}

	return notices
}

// Node is one Proxmox host. CPU is a fraction of all its cores; memory is in bytes.
type Node struct {
	Name     string  `json:"name"`
	Status   string  `json:"status"`
	CPU      float64 `json:"cpu"`
	Cores    int     `json:"cores"`
	Memory   int64   `json:"memory"`
	MaxMem   int64   `json:"max_memory"`
	Uptime   int64   `json:"uptime"`
	DeviceID *int64  `json:"device_id"`
}

// Guest is a VM (qemu) or container (lxc).
type Guest struct {
	VMID     int     `json:"vmid"`
	Name     string  `json:"name"`
	Type     string  `json:"type"`
	Node     string  `json:"node"`
	Status   string  `json:"status"`
	CPU      float64 `json:"cpu"`
	Cores    int     `json:"cores"`
	Memory   int64   `json:"memory"`
	MaxMem   int64   `json:"max_memory"`
	Uptime   int64   `json:"uptime"`
	Template bool    `json:"template"`
	Tags     string  `json:"tags"`
}

type Cluster struct {
	Nodes  []Node  `json:"nodes"`
	Guests []Guest `json:"guests"`
}

// Load reads the cluster's nodes and guests, and links each node to the device of the same name in
// the rack plan.
func Load(ctx context.Context) (Cluster, error) {
	settings, err := core.SettingsOf(ctx, ID)
	if err != nil {
		return Cluster{}, err
	}
	c, err := clientOf(settings)
	if err != nil {
		return Cluster{}, err
	}

	var resources []struct {
		Type     string  `json:"type"`
		Node     string  `json:"node"`
		Status   string  `json:"status"`
		Name     string  `json:"name"`
		VMID     int     `json:"vmid"`
		CPU      float64 `json:"cpu"`
		MaxCPU   int     `json:"maxcpu"`
		Mem      int64   `json:"mem"`
		MaxMem   int64   `json:"maxmem"`
		Uptime   int64   `json:"uptime"`
		Template int     `json:"template"`
		Tags     string  `json:"tags"`
	}
	if err := c.get(ctx, "/cluster/resources", &resources); err != nil {
		return Cluster{}, err
	}

	devices, err := actions.Devices(ctx, 0)
	if err != nil {
		return Cluster{}, err
	}

	cluster := Cluster{Nodes: []Node{}, Guests: []Guest{}}
	for _, r := range resources {
		switch r.Type {
		case "node":
			node := Node{Name: r.Node, Status: r.Status, CPU: r.CPU, Cores: r.MaxCPU, Memory: r.Mem, MaxMem: r.MaxMem, Uptime: r.Uptime}
			for _, d := range devices {
				if strings.EqualFold(d.Name, r.Node) {
					node.DeviceID = &d.ID
				}
			}
			cluster.Nodes = append(cluster.Nodes, node)
		case "qemu", "lxc":
			cluster.Guests = append(cluster.Guests, Guest{
				VMID: r.VMID, Name: r.Name, Type: r.Type, Node: r.Node, Status: r.Status, CPU: r.CPU, Cores: r.MaxCPU,
				Memory: r.Mem, MaxMem: r.MaxMem, Uptime: r.Uptime, Template: r.Template == 1, Tags: r.Tags,
			})
		}
	}
	slices.SortFunc(cluster.Nodes, func(a, b Node) int { return strings.Compare(a.Name, b.Name) })
	slices.SortFunc(cluster.Guests, func(a, b Guest) int { return a.VMID - b.VMID })

	return cluster, nil
}

// Actions are what Rackhand can do to a guest. Shutdown asks the guest to stop; stop pulls the plug.
var Actions = []string{"start", "shutdown", "reboot", "stop"}

var actionWords = map[string]string{"start": "started", "shutdown": "shut down", "reboot": "rebooted", "stop": "stopped"}

// Power starts, shuts down, reboots, or stops a guest, by its ID. Proxmox does it in the
// background; the task ID it returns names the job in the node's task log.
func Power(ctx context.Context, vmid int, action string) (string, error) {
	if !slices.Contains(Actions, action) {
		return "", &actions.Problem{Field: "action", Message: "Choose start, shutdown, reboot, or stop."}
	}
	cluster, err := Load(ctx)
	if err != nil {
		return "", &actions.Problem{Field: "proxmox", Message: "Rackhand can't reach Proxmox: " + err.Error() + "."}
	}
	i := slices.IndexFunc(cluster.Guests, func(g Guest) bool { return g.VMID == vmid })
	if i < 0 {
		return "", &actions.Problem{Field: "vmid", Message: fmt.Sprintf("There's no VM or container %d.", vmid)}
	}
	guest := cluster.Guests[i]
	if guest.Template {
		return "", &actions.Problem{Field: "vmid", Message: guest.Name + " is a template, so it can't run."}
	}

	settings, err := core.SettingsOf(ctx, ID)
	if err != nil {
		return "", err
	}
	c, err := clientOf(settings)
	if err != nil {
		return "", err
	}
	var task string
	path := fmt.Sprintf("/nodes/%s/%s/%d/status/%s", url.PathEscape(guest.Node), guest.Type, guest.VMID, action)
	if err := c.post(ctx, path, &task); err != nil {
		return "", &actions.Problem{Field: "proxmox", Message: "Proxmox didn't do it: " + err.Error() + "."}
	}

	label := fmt.Sprintf("%s (%d)", guest.Name, guest.VMID)
	actions.Audit(ctx, "proxmox."+action, label, map[string]any{"node": guest.Node, "task": task})
	live.Changed(ctx, actionWords[action]+" "+guest.Name)

	return task, nil
}

type client struct {
	base  string
	token string
	http  *http.Client
}

func clientOf(settings core.Settings) (*client, error) {
	base := strings.TrimRight(strings.TrimSpace(settings["url"]), "/")
	u, err := url.Parse(base)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return nil, &actions.Problem{Field: "url", Message: "Enter the address you open Proxmox at, such as https://pve.lab.example:8006."}
	}
	if !strings.Contains(settings["token_id"], "!") {
		return nil, &actions.Problem{Field: "token_id", Message: "A token ID looks like user@realm!name."}
	}

	return &client{
		base:  base + "/api2/json",
		token: "PVEAPIToken=" + strings.TrimSpace(settings["token_id"]) + "=" + strings.TrimSpace(settings["token_secret"]),
		http:  labnet.Client(8*time.Second, settings.Bool("skip_tls_verify")),
	}, nil
}

func (c *client) get(ctx context.Context, path string, into any) error {
	return c.do(ctx, http.MethodGet, path, into)
}

func (c *client) post(ctx context.Context, path string, into any) error {
	return c.do(ctx, http.MethodPost, path, into)
}

func (c *client) do(ctx context.Context, method, path string, into any) error {
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", c.token)
	req.Header.Set("Accept", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return fmt.Errorf("couldn't reach Proxmox: %w", err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return err
	}
	switch {
	case res.StatusCode == http.StatusUnauthorized:
		return errors.New("Proxmox refused the API token")
	case res.StatusCode == http.StatusForbidden:
		return errors.New("the API token's role doesn't allow that")
	case res.StatusCode >= 300:
		return fmt.Errorf("Proxmox answered %s", res.Status)
	}

	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return fmt.Errorf("Proxmox sent something unexpected: %w", err)
	}

	return json.Unmarshal(envelope.Data, into)
}
