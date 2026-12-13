// Package unifi is the UniFi module: every UniFi device with its state, load and ports, how many
// clients hang off each, and a check of each cable in the rack plan against the switch port it
// plugs into. It can restart a device or power-cycle a PoE port. It uses the Network application's
// official Integration API with an API key.
package unifi

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"rackhand/actions"
	"rackhand/core"
	"rackhand/live"
	"rackhand/models"
	"rackhand/tools"
)

const ID = "unifi"

type Module struct {
	core.Defaults
}

func New() *Module { return &Module{} }

func (*Module) Manifest() core.Manifest {
	return core.Manifest{
		ID: ID, Name: "UniFi", Icon: "network",
		Description: "UniFi devices, ports and clients, cables checked against their switch ports, with restart and PoE power-cycle.",
	}
}

func (*Module) Fields() []core.Field {
	return []core.Field{
		{Key: "url", Label: "Console address", Kind: "url", Required: true, Placeholder: "https://10.0.0.1", Help: "The gateway or console that runs UniFi Network 9.0 or newer."},
		{Key: "api_key", Label: "API key", Secret: true, Required: true, Help: "Make one in UniFi Network under Settings, Control Plane, Integrations."},
		{Key: "site", Label: "Site", Placeholder: "Default", Help: "Leave blank for the default site."},
		{Key: "skip_tls_verify", Label: "Accept a self-signed certificate", Kind: "boolean", Help: "UniFi consoles serve their own certificate unless you gave them one."},
	}
}

func (*Module) Navigation() []core.NavItem {
	return []core.NavItem{{Label: "UniFi", Href: "/unifi", Icon: "network"}}
}

func (*Module) Test(ctx context.Context, settings core.Settings) error {
	c, err := clientOf(settings)
	if err != nil {
		return err
	}
	_, err = siteOf(ctx, c, settings["site"])

	return err
}

func (m *Module) Register(app *laravel.Registrar) error {
	app.Web(func(route *routing.Router, _ *config.Config) {
		route.Middleware(auth.Authenticate{}, core.RequireEnabled(ID)).Group(func(route *routing.Router) {
			route.Get("/unifi", Index)
			route.Post("/unifi/restarts", RestartStore).Middleware(middleware.ThrottlePerMinute(10).WithBucket("unifi-restarts"))
			route.Post("/unifi/power-cycles", PowerCycleStore).Middleware(middleware.ThrottlePerMinute(20).WithBucket("unifi-power-cycles"))
		})
	})

	return nil
}

func (*Module) Tools() []tools.Tool { return moduleTools() }

// Notices puts a device that's offline, a cable whose switch port is down, or a console Rackhand
// can't reach on Home.
func (*Module) Notices(ctx context.Context) []core.Notice {
	network, err := Load(ctx)
	if err != nil {
		return []core.Notice{{Module: ID, Level: "warning", Title: "Rackhand can't reach UniFi", Detail: err.Error(), Href: "/unifi"}}
	}
	notices := []core.Notice{}
	for _, d := range network.Devices {
		switch d.State {
		case "OFFLINE", "ISOLATED":
			notices = append(notices, core.Notice{Module: ID, Level: "critical", Title: "UniFi " + d.Name + " is " + words(d.State), Href: "/unifi"})
		case "CONNECTION_INTERRUPTED":
			notices = append(notices, core.Notice{Module: ID, Level: "warning", Title: "UniFi " + d.Name + " lost its connection", Href: "/unifi"})
		}
	}
	for _, check := range network.Cables {
		if check.State == "down" {
			notices = append(notices, core.Notice{Module: ID, Level: "warning", Title: check.Label + " has no link", Detail: fmt.Sprintf("%s port %d is down.", check.Switch, check.Port), Href: "/unifi"})
		}
	}

	return notices
}

func words(state string) string { return strings.ToLower(strings.ReplaceAll(state, "_", " ")) }

type PoE struct {
	Enabled  bool   `json:"enabled"`
	State    string `json:"state"`
	Standard string `json:"standard"`
}

type Port struct {
	Idx       int    `json:"idx"`
	State     string `json:"state"`
	Connector string `json:"connector"`
	Speed     int    `json:"speedMbps"`
	MaxSpeed  int    `json:"maxSpeedMbps"`
	PoE       *PoE   `json:"poe"`
}

// Device is one adopted UniFi device. CPU and memory are percentages.
type Device struct {
	ID                string   `json:"id"`
	Name              string   `json:"name"`
	Model             string   `json:"model"`
	IP                string   `json:"ip"`
	MAC               string   `json:"mac"`
	State             string   `json:"state"`
	Firmware          string   `json:"firmware"`
	FirmwareUpdatable bool     `json:"firmware_updatable"`
	Features          []string `json:"features"`
	Uptime            int64    `json:"uptime"`
	CPU               *float64 `json:"cpu"`
	Memory            *float64 `json:"memory"`
	Ports             []Port   `json:"ports"`
	Clients           int      `json:"clients"`
	UplinkID          string   `json:"uplink_id"`
	DeviceID          *int64   `json:"device_id"`
	DeviceName        string   `json:"device_name"`
}

// CableCheck is a cable from the rack plan checked against the UniFi port it plugs into. State is
// "up", "down", "missing" (the switch has no such port) or "unset" (the cable names no port).
type CableCheck struct {
	CableID int64  `json:"cable_id"`
	Label   string `json:"label"`
	Switch  string `json:"switch"`
	Port    int    `json:"port"`
	State   string `json:"state"`
	Speed   int    `json:"speed"`
}

type Network struct {
	Site     string       `json:"site"`
	Devices  []Device     `json:"devices"`
	Wired    int          `json:"wired"`
	Wireless int          `json:"wireless"`
	Cables   []CableCheck `json:"cables"`
}

type site struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	InternalReference string `json:"internalReference"`
}

func siteOf(ctx context.Context, c *client, want string) (site, error) {
	sites, err := all[site](ctx, c, "/sites")
	if err != nil {
		return site{}, err
	}
	want = strings.TrimSpace(want)
	for _, s := range sites {
		if want == "" && s.InternalReference == "default" {
			return s, nil
		}
		if want != "" && (strings.EqualFold(s.Name, want) || strings.EqualFold(s.InternalReference, want)) {
			return s, nil
		}
	}
	if want == "" && len(sites) > 0 {
		return sites[0], nil
	}

	return site{}, &actions.Problem{Field: "site", Message: "UniFi has no site called " + want + "."}
}

func connect(ctx context.Context) (*client, site, error) {
	settings, err := core.SettingsOf(ctx, ID)
	if err != nil {
		return nil, site{}, err
	}
	c, err := clientOf(settings)
	if err != nil {
		return nil, site{}, err
	}
	s, err := siteOf(ctx, c, settings["site"])

	return c, s, err
}

// Load reads the site's devices with their ports and load, counts clients per device, and checks
// the rack plan's cables against the switch ports they plug into.
func Load(ctx context.Context) (Network, error) {
	c, s, err := connect(ctx)
	if err != nil {
		return Network{}, err
	}
	prefix := "/sites/" + s.ID

	type overview struct {
		ID                string   `json:"id"`
		Name              string   `json:"name"`
		Model             string   `json:"model"`
		IPAddress         string   `json:"ipAddress"`
		MacAddress        string   `json:"macAddress"`
		State             string   `json:"state"`
		FirmwareVersion   string   `json:"firmwareVersion"`
		FirmwareUpdatable bool     `json:"firmwareUpdatable"`
		Features          []string `json:"features"`
		Interfaces        []string `json:"interfaces"`
	}
	list, err := all[overview](ctx, c, prefix+"/devices")
	if err != nil {
		return Network{}, err
	}

	devices := make([]Device, len(list))
	var wg sync.WaitGroup
	limit := make(chan struct{}, 6)
	for i, o := range list {
		devices[i] = Device{
			ID: o.ID, Name: o.Name, Model: o.Model, IP: o.IPAddress, MAC: o.MacAddress, State: o.State,
			Firmware: o.FirmwareVersion, FirmwareUpdatable: o.FirmwareUpdatable, Features: o.Features, Ports: []Port{},
		}
		if devices[i].Features == nil {
			devices[i].Features = []string{}
		}
		if o.State != "ONLINE" {
			continue
		}
		wg.Add(1)
		go func(d *Device, hasPorts bool) {
			defer wg.Done()
			limit <- struct{}{}
			defer func() { <-limit }()
			if hasPorts {
				var detail struct {
					Interfaces struct {
						Ports []Port `json:"ports"`
					} `json:"interfaces"`
					Uplink *struct {
						DeviceID string `json:"deviceId"`
					} `json:"uplink"`
				}
				if c.get(ctx, prefix+"/devices/"+d.ID, &detail) == nil {
					if detail.Interfaces.Ports != nil {
						d.Ports = detail.Interfaces.Ports
					}
					if detail.Uplink != nil {
						d.UplinkID = detail.Uplink.DeviceID
					}
				}
			}
			var stats struct {
				UptimeSec            int64    `json:"uptimeSec"`
				CPUUtilizationPct    *float64 `json:"cpuUtilizationPct"`
				MemoryUtilizationPct *float64 `json:"memoryUtilizationPct"`
			}
			if c.get(ctx, prefix+"/devices/"+d.ID+"/statistics/latest", &stats) == nil {
				d.Uptime, d.CPU, d.Memory = stats.UptimeSec, stats.CPUUtilizationPct, stats.MemoryUtilizationPct
			}
		}(&devices[i], slices.Contains(o.Interfaces, "ports"))
	}
	wg.Wait()

	network := Network{Site: s.Name, Devices: devices, Cables: []CableCheck{}}
	clients, err := all[struct {
		Type           string `json:"type"`
		UplinkDeviceID string `json:"uplinkDeviceId"`
	}](ctx, c, prefix+"/clients")
	if err != nil {
		return Network{}, err
	}
	for _, cl := range clients {
		switch cl.Type {
		case "WIRED":
			network.Wired++
		case "WIRELESS":
			network.Wireless++
		}
		for i := range network.Devices {
			if network.Devices[i].ID == cl.UplinkDeviceID {
				network.Devices[i].Clients++
			}
		}
	}

	slices.SortFunc(network.Devices, func(a, b Device) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	if err := checkCables(ctx, &network); err != nil {
		return Network{}, err
	}

	return network, nil
}

var portNumber = regexp.MustCompile(`(\d+)\s*$`)

// checkCables links UniFi devices to rack-plan devices by name or address, then checks each real
// cable that plugs into a linked switch against that port.
func checkCables(ctx context.Context, network *Network) error {
	planned, err := actions.Devices(ctx, 0)
	if err != nil {
		return err
	}
	byPlan := map[int64]*Device{}
	names := map[int64]string{}
	for _, p := range planned {
		names[p.ID] = p.Name
		for i := range network.Devices {
			d := &network.Devices[i]
			if strings.EqualFold(d.Name, p.Name) || (p.Address != nil && d.IP != "" && strings.EqualFold(strings.TrimSpace(*p.Address), d.IP)) {
				d.DeviceID, d.DeviceName = &p.ID, p.Name
				byPlan[p.ID] = d
			}
		}
	}

	cables, err := actions.Cables(ctx, 0)
	if err != nil {
		return err
	}
	for _, cable := range cables {
		if cable.Planned {
			continue
		}
		for _, end := range []struct {
			device, other int64
			port          *string
		}{{cable.FromDeviceID, cable.ToDeviceID, cable.FromPort}, {cable.ToDeviceID, cable.FromDeviceID, cable.ToPort}} {
			sw := byPlan[end.device]
			if sw == nil || len(sw.Ports) == 0 {
				continue
			}
			network.Cables = append(network.Cables, check(cable, sw, end.port, names[end.other]))
		}
	}

	return nil
}

func check(cable models.Cable, sw *Device, port *string, other string) CableCheck {
	label := "Cable to " + other
	if cable.Label != nil && strings.TrimSpace(*cable.Label) != "" {
		label = "Cable " + strings.TrimSpace(*cable.Label)
	}
	result := CableCheck{CableID: cable.ID, Label: label, Switch: sw.Name, State: "unset"}
	if port == nil {
		return result
	}
	match := portNumber.FindStringSubmatch(*port)
	if match == nil {
		return result
	}
	result.Port, _ = strconv.Atoi(match[1])
	i := slices.IndexFunc(sw.Ports, func(p Port) bool { return p.Idx == result.Port })
	if i < 0 {
		result.State = "missing"
		return result
	}
	if sw.Ports[i].State == "UP" {
		result.State, result.Speed = "up", sw.Ports[i].Speed
	} else {
		result.State = "down"
	}

	return result
}

func find(network Network, id string) (Device, error) {
	i := slices.IndexFunc(network.Devices, func(d Device) bool { return d.ID == id || strings.EqualFold(d.Name, id) })
	if i < 0 {
		return Device{}, &actions.Problem{Field: "device", Message: "There's no UniFi device " + id + "."}
	}

	return network.Devices[i], nil
}

// Restart restarts a UniFi device, by its ID or name. Everything behind it drops off for a minute
// or two.
func Restart(ctx context.Context, id string) error {
	network, err := Load(ctx)
	if err != nil {
		return &actions.Problem{Field: "unifi", Message: "Rackhand can't reach UniFi: " + err.Error() + "."}
	}
	device, err := find(network, id)
	if err != nil {
		return err
	}
	if device.State != "ONLINE" {
		return &actions.Problem{Field: "device", Message: device.Name + " is " + words(device.State) + ", so it can't be restarted now."}
	}
	c, s, err := connect(ctx)
	if err != nil {
		return err
	}
	if err := c.do(ctx, "POST", "/sites/"+s.ID+"/devices/"+device.ID+"/actions", map[string]string{"action": "RESTART"}, nil); err != nil {
		return &actions.Problem{Field: "unifi", Message: "UniFi didn't restart it: " + err.Error() + "."}
	}
	actions.Audit(ctx, "unifi.restart", device.Name, map[string]any{"model": device.Model})
	live.Changed(ctx, "restarted "+device.Name)

	return nil
}

// PowerCycle cuts power to a PoE port for a moment, which restarts whatever it powers.
func PowerCycle(ctx context.Context, id string, port int) error {
	network, err := Load(ctx)
	if err != nil {
		return &actions.Problem{Field: "unifi", Message: "Rackhand can't reach UniFi: " + err.Error() + "."}
	}
	device, err := find(network, id)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(device.Ports, func(p Port) bool { return p.Idx == port })
	if i < 0 {
		return &actions.Problem{Field: "port", Message: fmt.Sprintf("%s has no port %d.", device.Name, port)}
	}
	if poe := device.Ports[i].PoE; poe == nil || !poe.Enabled {
		return &actions.Problem{Field: "port", Message: fmt.Sprintf("Port %d on %s doesn't supply PoE.", port, device.Name)}
	}
	c, s, err := connect(ctx)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/sites/%s/devices/%s/interfaces/ports/%d/actions", s.ID, device.ID, port)
	if err := c.do(ctx, "POST", path, map[string]string{"action": "POWER_CYCLE"}, nil); err != nil {
		return &actions.Problem{Field: "unifi", Message: "UniFi didn't power-cycle it: " + err.Error() + "."}
	}
	label := fmt.Sprintf("%s port %d", device.Name, port)
	actions.Audit(ctx, "unifi.power_cycle", label, map[string]any{})
	live.Changed(ctx, "power-cycled "+label)

	return nil
}
