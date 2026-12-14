package seeders

import (
	"context"

	"go.laravel.com/auth"

	"rackhand/actions"
)

// demo is a small lab for trying the app: a full-size rack in the basement, a mini rack still
// being planned, the cables between them, and a few services.
// Sign in as demo@rackhand.test with the password "password1234".
func demo(ctx context.Context) error {
	user, err := actions.SetUp(ctx, actions.Setup{Name: "Sam Rivera", Email: "demo@rackhand.test", Password: "password1234", Site: "Basement"})
	if err != nil {
		return err
	}
	ctx = auth.WithUser(ctx, &user)

	sites, err := actions.Sites(ctx)
	if err != nil {
		return err
	}
	site := sites[0].ID

	main, err := actions.CreateRack(ctx, actions.RackDetails{SiteID: site, Name: "Main rack", Units: 25, Width: "19", DepthMM: ptr(800)})
	if err != nil {
		return err
	}
	mini, err := actions.CreateRack(ctx, actions.RackDetails{SiteID: site, Name: "Mini rack", Units: 9, Width: "10", Planned: true, Notes: ptr("For the mini PCs and the edge switch.")})
	if err != nil {
		return err
	}

	devices := map[string]int64{}
	for _, d := range []actions.DeviceDetails{
		{RackID: &main.ID, Name: "patch-1", Kind: "patch-panel", Position: ptr(25), Height: 1, Face: "front", Faceplate: ptr("patch-24")},
		{RackID: &main.ID, Name: "brush-1", Kind: "cable-manager", Position: ptr(24), Height: 1, Face: "front", Faceplate: ptr("brush-1u")},
		{RackID: &main.ID, Name: "core-switch", Kind: "switch", Make: ptr("Ubiquiti"), Model: ptr("USW Pro 24 PoE"), Position: ptr(23), Height: 1, Face: "front", Faceplate: ptr("cloud-switch-24-poe"), PowerWatts: ptr(60), Address: ptr("10.0.0.2")},
		{RackID: &main.ID, Name: "gateway", Kind: "router", Make: ptr("Ubiquiti"), Model: ptr("UDM Pro"), Position: ptr(22), Height: 1, Face: "front", FullDepth: true, Faceplate: ptr("cloud-gateway"), PowerWatts: ptr(33), Address: ptr("10.0.0.1")},
		{RackID: &main.ID, Name: "lab-switch", Kind: "switch", Position: ptr(21), Height: 1, Face: "front", Faceplate: ptr("switch-48"), PowerWatts: ptr(45), Planned: true},
		{RackID: &main.ID, Name: "hv-1", Kind: "server", Make: ptr("Dell"), Model: ptr("PowerEdge R740"), Position: ptr(18), Height: 2, Face: "front", FullDepth: true, Faceplate: ptr("server-mesh-2u"), PowerWatts: ptr(220), Address: ptr("10.0.0.11")},
		{RackID: &main.ID, Name: "hv-2", Kind: "server", Make: ptr("HPE"), Model: ptr("ProLiant DL380"), Position: ptr(16), Height: 2, Face: "front", FullDepth: true, Faceplate: ptr("server-slat-2u"), PowerWatts: ptr(220), Address: ptr("10.0.0.12")},
		{RackID: &main.ID, Name: "nas", Kind: "storage", Make: ptr("Supermicro"), Model: ptr("SuperStorage 2U"), Position: ptr(14), Height: 2, Face: "front", FullDepth: true, Faceplate: ptr("server-bays-2u"), PowerWatts: ptr(180), Address: ptr("10.0.0.20")},
		{RackID: &main.ID, Name: "nvr", Kind: "storage", Position: ptr(12), Height: 1, Face: "front", FullDepth: true, Faceplate: ptr("cloud-nvr"), PowerWatts: ptr(40)},
		{RackID: &main.ID, Name: "pdu", Kind: "pdu", Position: ptr(4), Height: 1, Face: "rear", Faceplate: ptr("pdu-1u")},
		{RackID: &main.ID, Name: "ups", Kind: "ups", Make: ptr("APC"), Model: ptr("SMT1500RM2U"), Position: ptr(1), Height: 2, Face: "front", FullDepth: true, Faceplate: ptr("ups-2u")},
		{RackID: &mini.ID, Name: "edge-switch", Kind: "switch", Make: ptr("Ubiquiti"), Model: ptr("USW Flex Mini"), Position: ptr(9), Height: 1, Face: "front", Ports: 5, Planned: true},
		{RackID: &mini.ID, Name: "node-1", Kind: "mini-pc", Position: ptr(7), Height: 1, Face: "front", Ports: 1, Planned: true},
		{RackID: &mini.ID, Name: "node-2", Kind: "mini-pc", Position: ptr(6), Height: 1, Face: "front", Ports: 1, Planned: true},
		{SiteID: site, Name: "spare-pi", Kind: "sbc", Ports: 1, Notes: ptr("On the shelf, waiting for a job.")},
	} {
		d.SiteID = site
		if d.Position == nil {
			d.FullDepth = false
		}
		device, err := actions.CreateDevice(ctx, d)
		if err != nil {
			return err
		}
		devices[device.Name] = device.ID
	}

	for _, c := range []actions.CableDetails{
		{FromDeviceID: devices["gateway"], FromPort: ptr("10"), ToDeviceID: devices["core-switch"], ToPort: ptr("25"), Kind: "dac", LengthCM: ptr(50)},
		{FromDeviceID: devices["core-switch"], FromPort: ptr("1"), ToDeviceID: devices["hv-1"], ToPort: ptr("NIC 1"), Kind: "ethernet", Color: ptr("blue"), LengthCM: ptr(150)},
		{FromDeviceID: devices["core-switch"], FromPort: ptr("2"), ToDeviceID: devices["hv-2"], ToPort: ptr("NIC 1"), Kind: "ethernet", Color: ptr("blue"), LengthCM: ptr(150)},
		{FromDeviceID: devices["core-switch"], FromPort: ptr("3"), ToDeviceID: devices["nas"], ToPort: ptr("NIC 1"), Kind: "ethernet", Color: ptr("yellow"), LengthCM: ptr(150)},
		{FromDeviceID: devices["core-switch"], FromPort: ptr("4"), ToDeviceID: devices["hv-1"], ToPort: ptr("Management"), Kind: "ethernet", Color: ptr("red"), LengthCM: ptr(150)},
		{FromDeviceID: devices["core-switch"], FromPort: ptr("5"), ToDeviceID: devices["nvr"], ToPort: ptr("1"), Kind: "ethernet", Color: ptr("purple"), LengthCM: ptr(100)},
		{FromDeviceID: devices["core-switch"], FromPort: ptr("26"), ToDeviceID: devices["hv-1"], ToPort: ptr("SFP+ 1"), Kind: "dac", LengthCM: ptr(200)},
		{FromDeviceID: devices["patch-1"], FromPort: ptr("1"), ToDeviceID: devices["core-switch"], ToPort: ptr("13"), Kind: "ethernet", Color: ptr("white"), LengthCM: ptr(30)},
		{FromDeviceID: devices["patch-1"], FromPort: ptr("2"), ToDeviceID: devices["core-switch"], ToPort: ptr("14"), Kind: "ethernet", Color: ptr("white"), LengthCM: ptr(30)},
		{FromDeviceID: devices["patch-1"], FromPort: ptr("3"), ToDeviceID: devices["core-switch"], ToPort: ptr("15"), Kind: "ethernet", Color: ptr("white"), LengthCM: ptr(30)},
		{FromDeviceID: devices["patch-1"], FromPort: ptr("4"), ToDeviceID: devices["core-switch"], ToPort: ptr("16"), Kind: "ethernet", Color: ptr("white"), LengthCM: ptr(30)},
		{FromDeviceID: devices["ups"], FromPort: ptr("Outlet 1"), ToDeviceID: devices["pdu"], ToPort: ptr("Power in"), Kind: "power", Color: ptr("black")},
		{FromDeviceID: devices["pdu"], FromPort: ptr("Outlet 1"), ToDeviceID: devices["hv-1"], ToPort: ptr("PSU 1"), Kind: "power", Color: ptr("black")},
		{FromDeviceID: devices["pdu"], FromPort: ptr("Outlet 2"), ToDeviceID: devices["hv-2"], ToPort: ptr("PSU 1"), Kind: "power", Color: ptr("black")},
		{FromDeviceID: devices["pdu"], FromPort: ptr("Outlet 3"), ToDeviceID: devices["nas"], ToPort: ptr("PSU 1"), Kind: "power", Color: ptr("black")},
		{FromDeviceID: devices["core-switch"], FromPort: ptr("12"), ToDeviceID: devices["edge-switch"], ToPort: ptr("1"), Kind: "ethernet", Color: ptr("green"), Planned: true},
	} {
		if _, err := actions.CreateCable(ctx, c); err != nil {
			return err
		}
	}

	for _, s := range []actions.ServiceDetails{
		{Name: "Proxmox", Group: "Infrastructure", URL: ptr("https://10.0.0.11:8006"), Icon: ptr("proxmox.png"), Description: ptr("Virtual machines"), DeviceID: ptr(devices["hv-1"])},
		{Name: "TrueNAS", Group: "Infrastructure", URL: ptr("https://10.0.0.20"), Icon: ptr("truenas.png"), Description: ptr("Bulk storage"), DeviceID: ptr(devices["nas"])},
		{Name: "UniFi", Group: "Infrastructure", URL: ptr("https://10.0.0.1"), Icon: ptr("unifi.png"), Description: ptr("Network"), DeviceID: ptr(devices["gateway"])},
		{Name: "Grafana", Group: "Monitoring", URL: ptr("https://grafana.lab.example"), Icon: ptr("grafana.png"), Description: ptr("Metrics and dashboards"), DeviceID: ptr(devices["hv-2"])},
		{Name: "Alertmanager", Group: "Monitoring", URL: ptr("https://alerts.lab.example"), Icon: ptr("alertmanager.png"), Description: ptr("Who gets paged"), DeviceID: ptr(devices["hv-1"])},
		{Name: "Jellyfin", Group: "Media", URL: ptr("https://media.lab.example"), Icon: ptr("jellyfin.png"), Description: ptr("Movies and shows"), DeviceID: ptr(devices["hv-2"])},
		{Name: "Immich", Group: "Media", URL: ptr("https://photos.lab.example"), Icon: ptr("immich.png"), Description: ptr("Family photos"), DeviceID: ptr(devices["hv-1"])},
		{Name: "Home Assistant", Group: "Home", URL: ptr("https://ha.lab.example"), Icon: ptr("home-assistant.png"), Description: ptr("Lights and sensors"), DeviceID: ptr(devices["node-1"])},
		{Name: "AdGuard Home", Group: "Home", URL: ptr("https://dns.lab.example"), Icon: ptr("adguard-home.png"), Description: ptr("DNS for the house"), DeviceID: ptr(devices["node-2"])},
	} {
		s.CheckEnabled = true
		if _, err := actions.CreateService(ctx, s); err != nil {
			return err
		}
	}

	return nil
}

func ptr[T any](v T) *T { return &v }
