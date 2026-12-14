package actions

import "strconv"

// PortKinds are the sockets a device can have. Cable ends plug into them.
var PortKinds = []string{
	"rj45", "sfp", "sfp-plus", "sfp28", "qsfp", "lc", "power-in", "power-out", "usb", "console", "hdmi", "other",
}

// Faceplate is how a device is drawn in the rack, with the ports that kind of hardware has. Each
// one is an original drawing of a common look; none copies a maker's logo or name.
type Faceplate struct {
	Key       string     `json:"key"`
	Label     string     `json:"label"`
	Group     string     `json:"group"`
	Kind      string     `json:"kind"`
	Height    int        `json:"height"`
	FullDepth bool       `json:"full_depth"`
	Ports     []PortSpec `json:"ports"`
}

// PortSpec is one port a faceplate comes with.
type PortSpec struct {
	Name  string  `json:"name"`
	Kind  string  `json:"kind"`
	Face  string  `json:"face"`
	Speed *string `json:"speed"`
	PoE   bool    `json:"poe"`
}

// Faceplates is the catalog people pick from when they add a device.
var Faceplates = []Faceplate{
	plate("cloud-switch-16", "Cloud switch, 16 ports", "Cloud-managed network", "switch", 1, false,
		run("", 1, 16, "rj45", "1G", false), run("", 17, 2, "sfp-plus", "10G", false)),
	plate("cloud-switch-24", "Cloud switch, 24 ports", "Cloud-managed network", "switch", 1, false,
		run("", 1, 24, "rj45", "1G", false), run("", 25, 2, "sfp-plus", "10G", false)),
	plate("cloud-switch-24-poe", "Cloud switch, 24 PoE ports", "Cloud-managed network", "switch", 1, false,
		run("", 1, 24, "rj45", "1G", true), run("", 25, 2, "sfp-plus", "10G", false)),
	plate("cloud-switch-48", "Cloud switch, 48 ports", "Cloud-managed network", "switch", 1, false,
		run("", 1, 48, "rj45", "1G", false), run("", 49, 4, "sfp-plus", "10G", false)),
	plate("cloud-aggregation", "Cloud aggregation switch, 8 SFP+", "Cloud-managed network", "switch", 1, false,
		run("", 1, 8, "sfp-plus", "10G", false)),
	plate("cloud-gateway", "Cloud gateway with screen", "Cloud-managed network", "router", 1, true,
		run("", 1, 8, "rj45", "1G", false), run("", 9, 1, "rj45", "2.5G", false), run("", 10, 2, "sfp-plus", "10G", false)),
	plate("cloud-nvr", "Cloud video recorder, 4 bays", "Cloud-managed network", "storage", 1, true,
		run("", 1, 1, "rj45", "1G", false), run("", 2, 1, "sfp-plus", "10G", false)),

	plate("switch-24", "Switch, 24 ports", "Switches", "switch", 1, false,
		run("", 1, 24, "rj45", "1G", false), run("", 25, 4, "sfp-plus", "10G", false), rear(run("Console", 0, 1, "console", "", false))),
	plate("switch-48", "Switch, 48 ports", "Switches", "switch", 1, false,
		run("", 1, 48, "rj45", "1G", false), run("", 49, 4, "sfp-plus", "10G", false), rear(run("Console", 0, 1, "console", "", false))),
	plate("switch-sfp-24", "Fiber switch, 24 SFP+", "Switches", "switch", 1, false,
		run("", 1, 24, "sfp-plus", "10G", false), run("", 25, 2, "qsfp", "40G", false)),
	plate("firewall-1u", "Firewall, 6 ports", "Switches", "firewall", 1, true,
		run("", 1, 6, "rj45", "1G", false), run("", 7, 2, "sfp-plus", "10G", false)),

	plate("patch-24", "Patch panel, 24 ports", "Panels", "patch-panel", 1, false, run("", 1, 24, "rj45", "", false)),
	plate("patch-48", "Patch panel, 48 ports", "Panels", "patch-panel", 2, false, run("", 1, 48, "rj45", "", false)),
	plate("patch-fiber-12", "Fiber patch panel, 12 LC", "Panels", "patch-panel", 1, false, run("", 1, 12, "lc", "", false)),
	plate("brush-1u", "Brush panel", "Panels", "cable-manager", 1, false),
	plate("cable-manager-1u", "Cable manager, rings", "Panels", "cable-manager", 1, false),
	plate("blank-1u", "Blank panel", "Panels", "blank", 1, false),
	plate("vent-1u", "Vented panel", "Panels", "blank", 1, false),

	plate("server-mesh-1u", "Server, mesh bezel, 1U", "Servers", "server", 1, true, serverPorts(4)...),
	plate("server-mesh-2u", "Server, mesh bezel, 2U", "Servers", "server", 2, true, serverPorts(4)...),
	plate("server-slat-1u", "Server, slatted bezel, 1U", "Servers", "server", 1, true, serverPorts(4)...),
	plate("server-slat-2u", "Server, slatted bezel, 2U", "Servers", "server", 2, true, serverPorts(4)...),
	plate("server-bays-1u", "Server, 10 drive bays, 1U", "Servers", "server", 1, true, serverPorts(2)...),
	plate("server-bays-2u", "Server, 12 drive bays, 2U", "Servers", "server", 2, true, serverPorts(2)...),
	plate("storage-4u", "Storage, 24 drive bays, 4U", "Servers", "storage", 4, true, serverPorts(2)...),
	plate("nas-1u", "Storage, 4 drive bays, 1U", "Servers", "storage", 1, true,
		rear(run("LAN ", 1, 2, "rj45", "1G", false)), rear(run("SFP+ ", 1, 1, "sfp-plus", "10G", false)), rear(run("Power", 0, 1, "power-in", "", false))),
	plate("mini-pc-shelf", "Mini PCs on a shelf", "Servers", "shelf", 1, false),

	plate("ups-1u", "UPS, 1U", "Power", "ups", 1, true,
		rear(run("Power in", 0, 1, "power-in", "", false)), rear(run("Outlet ", 1, 6, "power-out", "", false)), rear(run("USB", 0, 1, "usb", "", false))),
	plate("ups-2u", "UPS, 2U", "Power", "ups", 2, true,
		rear(run("Power in", 0, 1, "power-in", "", false)), rear(run("Outlet ", 1, 8, "power-out", "", false)), rear(run("Network", 0, 1, "rj45", "1G", false))),
	plate("pdu-1u", "Power strip, 8 outlets", "Power", "pdu", 1, false,
		run("Outlet ", 1, 8, "power-out", "", false), rear(run("Power in", 0, 1, "power-in", "", false))),
	plate("kvm-1u", "Console drawer", "Power", "kvm", 1, true, rear(run("Port ", 1, 8, "other", "", false))),
	plate("shelf-1u", "Shelf", "Power", "shelf", 1, false),
}

// FindFaceplate returns the faceplate with key, if there is one.
func FindFaceplate(key string) (Faceplate, bool) {
	for _, f := range Faceplates {
		if f.Key == key {
			return f, true
		}
	}

	return Faceplate{}, false
}

func plate(key, label, group, kind string, height int, fullDepth bool, runs ...[]PortSpec) Faceplate {
	f := Faceplate{Key: key, Label: label, Group: group, Kind: kind, Height: height, FullDepth: fullDepth, Ports: []PortSpec{}}
	for _, r := range runs {
		f.Ports = append(f.Ports, r...)
	}

	return f
}

// run names count ports from prefix and start: "1" to "24", or "Outlet 1" to "Outlet 8". A start of
// 0 is one port named prefix alone.
func run(prefix string, start, count int, kind, speed string, poe bool) []PortSpec {
	var s *string
	if speed != "" {
		s = &speed
	}
	if start == 0 {
		return []PortSpec{{Name: prefix, Kind: kind, Face: "front", Speed: s, PoE: poe}}
	}
	ports := make([]PortSpec, count)
	for i := range ports {
		ports[i] = PortSpec{Name: prefix + strconv.Itoa(start+i), Kind: kind, Face: "front", Speed: s, PoE: poe}
	}

	return ports
}

func rear(ports []PortSpec) []PortSpec {
	for i := range ports {
		ports[i].Face = "rear"
	}

	return ports
}

func serverPorts(nics int) [][]PortSpec {
	return [][]PortSpec{
		rear(run("NIC ", 1, nics, "rj45", "1G", false)),
		rear(run("SFP+ ", 1, 2, "sfp-plus", "10G", false)),
		rear(run("Management", 0, 1, "rj45", "1G", false)),
		rear(run("PSU ", 1, 2, "power-in", "", false)),
	}
}
