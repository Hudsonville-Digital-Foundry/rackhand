package actions

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"rackhand/live"
	"rackhand/models"
)

// Rack widths, in inches: a full-size rack and a mini rack.
var RackWidths = []string{"19", "10"}

// DeviceKinds are the kinds of hardware a lab has.
var DeviceKinds = []string{
	"server", "storage", "switch", "router", "firewall", "access-point", "patch-panel", "ups", "pdu",
	"mini-pc", "sbc", "kvm", "shelf", "cable-manager", "blank", "other",
}

var DeviceFaces = []string{"front", "rear"}

var CableKinds = []string{"ethernet", "fiber", "dac", "power", "usb", "hdmi", "serial", "other"}

// SiteDetails are what a person sets on a site.
type SiteDetails struct {
	Name     string
	Location *string
	Notes    *string
}

func (d SiteDetails) apply(s *models.Site) error {
	if strings.TrimSpace(d.Name) == "" {
		return &Problem{"name", "Give the site a name."}
	}
	s.Name, s.Location, s.Notes = strings.TrimSpace(d.Name), blankNil(d.Location), blankNil(d.Notes)

	return nil
}

func SiteDetailsOf(s models.Site) SiteDetails {
	return SiteDetails{Name: s.Name, Location: s.Location, Notes: s.Notes}
}

func CreateSite(ctx context.Context, d SiteDetails) (models.Site, error) {
	var site models.Site
	if err := d.apply(&site); err != nil {
		return site, err
	}
	if err := model.Create(ctx, &site); err != nil {
		return site, err
	}
	Audit(ctx, "site.created", site.Name, nil)
	live.Changed(ctx, "added the site "+site.Name)

	return site, nil
}

func UpdateSite(ctx context.Context, site models.Site, d SiteDetails) (models.Site, error) {
	if err := d.apply(&site); err != nil {
		return site, err
	}
	if err := model.Save(ctx, &site); err != nil {
		return site, err
	}
	Audit(ctx, "site.updated", site.Name, nil)
	live.Changed(ctx, "updated "+site.Name)

	return site, nil
}

// DeleteSite removes a site with its racks, devices, and cables. The lab keeps at least one site.
func DeleteSite(ctx context.Context, site models.Site) error {
	count, err := db.Table("sites").Count(ctx)
	if err != nil {
		return err
	}
	if count <= 1 {
		return &Problem{"site", "The lab needs at least one site."}
	}
	if err := model.Delete(ctx, &site); err != nil {
		return err
	}
	Audit(ctx, "site.deleted", site.Name, nil)
	live.Changed(ctx, "removed the site "+site.Name)

	return nil
}

func FindSite(ctx context.Context, id int64) (models.Site, error) {
	return found(model.Query[models.Site]().WhereEq("id", id).First(ctx))
}

func Sites(ctx context.Context) ([]models.Site, error) {
	return model.Query[models.Site]().OrderBy("id").Get(ctx)
}

// RackDetails are what a person sets on a rack.
type RackDetails struct {
	SiteID  int64
	Name    string
	Units   int
	Width   string
	DepthMM *int
	Planned bool
	Notes   *string
}

func RackDetailsOf(r models.Rack) RackDetails {
	return RackDetails{SiteID: r.SiteID, Name: r.Name, Units: r.Units, Width: r.Width, DepthMM: r.DepthMM, Planned: r.Planned, Notes: r.Notes}
}

func (d RackDetails) apply(ctx context.Context, r *models.Rack) error {
	if strings.TrimSpace(d.Name) == "" {
		return &Problem{"name", "Give the rack a name."}
	}
	if d.Units < 1 || d.Units > 60 {
		return &Problem{"units", "A rack is between 1 and 60 units tall."}
	}
	if d.Width == "" {
		d.Width = "19"
	}
	if !slices.Contains(RackWidths, d.Width) {
		return &Problem{"width", "Choose a 19 or 10 inch rack."}
	}
	if d.DepthMM != nil && (*d.DepthMM < 100 || *d.DepthMM > 2000) {
		return &Problem{"depth_mm", "Depth is in millimeters, between 100 and 2000."}
	}
	if _, err := FindSite(ctx, d.SiteID); err != nil {
		return &Problem{"site_id", "Choose a site."}
	}
	if r.ID != 0 {
		top, err := highestUnit(ctx, r.ID)
		if err != nil {
			return err
		}
		if top > d.Units {
			return &Problem{"units", fmt.Sprintf("Devices reach U%d, so the rack can't be shorter than that.", top)}
		}
	}

	r.SiteID, r.Name, r.Units, r.Width, r.DepthMM, r.Planned, r.Notes = d.SiteID, strings.TrimSpace(d.Name), d.Units, d.Width, d.DepthMM, d.Planned, blankNil(d.Notes)

	return nil
}

func CreateRack(ctx context.Context, d RackDetails) (models.Rack, error) {
	var rack models.Rack
	if err := d.apply(ctx, &rack); err != nil {
		return rack, err
	}
	if err := model.Create(ctx, &rack); err != nil {
		return rack, err
	}
	Audit(ctx, "rack.created", rack.Name, map[string]any{"units": rack.Units, "width": rack.Width, "planned": rack.Planned})
	live.Changed(ctx, "added the rack "+rack.Name)

	return rack, nil
}

// UpdateRack changes a rack. Moving it to another site takes its devices and their cables along.
func UpdateRack(ctx context.Context, rack models.Rack, d RackDetails) (models.Rack, error) {
	before := rack.SiteID
	if err := d.apply(ctx, &rack); err != nil {
		return rack, err
	}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Save(ctx, &rack); err != nil {
			return err
		}
		if before == rack.SiteID {
			return nil
		}
		ids, err := db.Table("devices").WhereEq("rack_id", rack.ID).Pluck[int64](ctx, "id")
		if err != nil || len(ids) == 0 {
			return err
		}
		if _, err := db.Table("devices").WhereIn("id", ids).Update(ctx, db.Values{"site_id": rack.SiteID}); err != nil {
			return err
		}
		_, err = db.Table("cables").WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereIn("from_device_id", ids).OrWhereGroup(func(q *db.Query) *db.Query { return q.WhereIn("to_device_id", ids) })
		}).Delete(ctx)

		return err
	})
	if err != nil {
		return rack, err
	}
	Audit(ctx, "rack.updated", rack.Name, nil)
	live.Changed(ctx, "updated the rack "+rack.Name)

	return rack, nil
}

// DeleteRack removes a rack. Its devices stay at the site, off the rack.
func DeleteRack(ctx context.Context, rack models.Rack) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table("devices").WhereEq("rack_id", rack.ID).Update(ctx, db.Values{"rack_id": nil, "position": nil}); err != nil {
			return err
		}

		return model.Delete(ctx, &rack)
	})
	if err != nil {
		return err
	}
	Audit(ctx, "rack.deleted", rack.Name, nil)
	live.Changed(ctx, "removed the rack "+rack.Name)

	return nil
}

func FindRack(ctx context.Context, id int64) (models.Rack, error) {
	return found(model.Query[models.Rack]().WhereEq("id", id).First(ctx))
}

func Racks(ctx context.Context, siteID int64) ([]models.Rack, error) {
	q := model.Query[models.Rack]()
	if siteID != 0 {
		q = q.WhereEq("site_id", siteID)
	}

	return q.OrderBy("planned").OrderBy("id").Get(ctx)
}

func highestUnit(ctx context.Context, rackID int64) (int, error) {
	devices, err := model.Query[models.Device]().WhereEq("rack_id", rackID).WhereNotNull("position").Get(ctx)
	top := 0
	for _, d := range devices {
		top = max(top, *d.Position+d.Height-1)
	}

	return top, err
}

// DeviceDetails are what a person sets on a device. Without a rack, SiteID says where it is.
type DeviceDetails struct {
	SiteID     int64
	RackID     *int64
	Name       string
	Kind       string
	Make       *string
	Model      *string
	Position   *int
	Height     int
	Face       string
	FullDepth  bool
	PowerWatts *int
	Ports      int
	Faceplate  *string
	Address    *string
	Planned    bool
	Notes      *string
}

func DeviceDetailsOf(d models.Device) DeviceDetails {
	return DeviceDetails{
		SiteID: d.SiteID, RackID: d.RackID, Name: d.Name, Kind: d.Kind, Make: d.Make, Model: d.Model, Position: d.Position,
		Height: d.Height, Face: d.Face, FullDepth: d.FullDepth, PowerWatts: d.PowerWatts, Ports: d.Ports, Faceplate: d.Faceplate,
		Address: d.Address, Planned: d.Planned, Notes: d.Notes,
	}
}

func (d DeviceDetails) apply(ctx context.Context, device *models.Device) error {
	if strings.TrimSpace(d.Name) == "" {
		return &Problem{"name", "Give the device a name."}
	}
	if !slices.Contains(DeviceKinds, d.Kind) {
		return &Problem{"kind", "Choose what kind of device it is."}
	}
	if d.Height == 0 {
		d.Height = 1
	}
	if d.Height < 1 || d.Height > 60 {
		return &Problem{"height", "A device is between 1 and 60 units tall."}
	}
	if d.Face == "" {
		d.Face = "front"
	}
	if !slices.Contains(DeviceFaces, d.Face) {
		return &Problem{"face", "Choose the front or the rear."}
	}
	if d.Ports < 0 || d.Ports > 512 {
		return &Problem{"ports", "Ports are between 0 and 512."}
	}
	if d.PowerWatts != nil && (*d.PowerWatts < 0 || *d.PowerWatts > 100_000) {
		return &Problem{"power_watts", "Power draw is in watts, between 0 and 100000."}
	}
	d.Faceplate = blankNil(d.Faceplate)
	if d.Faceplate != nil {
		if _, ok := FindFaceplate(*d.Faceplate); !ok {
			return &Problem{"faceplate", "Choose a faceplate from the list."}
		}
	}
	if device.ID != 0 {
		recorded, err := db.Table("ports").WhereEq("device_id", device.ID).Count(ctx)
		if err != nil {
			return err
		}
		if recorded > 0 {
			d.Ports = int(recorded)
		}
	}

	if d.RackID != nil {
		rack, err := FindRack(ctx, *d.RackID)
		if err != nil {
			return &Problem{"rack_id", "That rack doesn't exist."}
		}
		d.SiteID = rack.SiteID
		if d.Position != nil {
			if err := fits(ctx, rack, device.ID, d); err != nil {
				return err
			}
		}
	} else {
		d.Position = nil
	}
	if _, err := FindSite(ctx, d.SiteID); err != nil {
		return &Problem{"site_id", "Choose a site."}
	}

	device.SiteID, device.RackID, device.Name, device.Kind = d.SiteID, d.RackID, strings.TrimSpace(d.Name), d.Kind
	device.Make, device.Model, device.Position, device.Height, device.Face = blankNil(d.Make), blankNil(d.Model), d.Position, d.Height, d.Face
	device.FullDepth, device.PowerWatts, device.Ports, device.Address, device.Planned, device.Notes = d.FullDepth, d.PowerWatts, d.Ports, blankNil(d.Address), d.Planned, blankNil(d.Notes)
	device.Faceplate = d.Faceplate

	return nil
}

// fits checks a device can take its units in the rack: inside it, and clear of the devices
// already there. A full-depth device fills both faces; a half-depth one only its own.
func fits(ctx context.Context, rack models.Rack, deviceID int64, d DeviceDetails) error {
	bottom, top := *d.Position, *d.Position+d.Height-1
	if bottom < 1 || top > rack.Units {
		return &Problem{"position", fmt.Sprintf("%s has U1 to U%d, so a %dU device can start at U%d at most.", rack.Name, rack.Units, d.Height, max(1, rack.Units-d.Height+1))}
	}

	others, err := model.Query[models.Device]().WhereEq("rack_id", rack.ID).WhereNotNull("position").Where("id", "!=", deviceID).Get(ctx)
	if err != nil {
		return err
	}
	for _, other := range others {
		otherBottom, otherTop := *other.Position, *other.Position+other.Height-1
		sameSpace := d.FullDepth || other.FullDepth || d.Face == other.Face
		if sameSpace && bottom <= otherTop && otherBottom <= top {
			return &Problem{"position", fmt.Sprintf("%s already takes U%d to U%d.", other.Name, otherBottom, otherTop)}
		}
	}

	return nil
}

// CreateDevice adds a device. With a faceplate, it comes with that faceplate's ports.
func CreateDevice(ctx context.Context, d DeviceDetails) (models.Device, error) {
	var device models.Device
	if err := d.apply(ctx, &device); err != nil {
		return device, err
	}
	if err := model.Create(ctx, &device); err != nil {
		return device, err
	}
	Audit(ctx, "device.created", device.Name, map[string]any{"kind": device.Kind, "rack_id": device.RackID, "position": device.Position})
	live.Changed(ctx, "added "+device.Name)

	return withFaceplatePorts(ctx, device)
}

// withFaceplatePorts gives a device without recorded ports the ones its faceplate has.
func withFaceplatePorts(ctx context.Context, device models.Device) (models.Device, error) {
	if device.Faceplate == nil {
		return device, nil
	}
	plate, ok := FindFaceplate(*device.Faceplate)
	if !ok || len(plate.Ports) == 0 {
		return device, nil
	}
	recorded, err := db.Table("ports").WhereEq("device_id", device.ID).Count(ctx)
	if err != nil || recorded > 0 {
		return device, err
	}
	if _, err := AddFaceplatePorts(ctx, device); err != nil {
		return device, err
	}

	return FindDevice(ctx, device.ID)
}

// UpdateDevice changes a device. Moving it to another site drops its cables, which can't cross
// sites.
func UpdateDevice(ctx context.Context, device models.Device, d DeviceDetails) (models.Device, error) {
	before := device
	if err := d.apply(ctx, &device); err != nil {
		return device, err
	}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Save(ctx, &device); err != nil {
			return err
		}
		if before.SiteID == device.SiteID {
			return nil
		}
		_, err := db.Table("cables").WhereEq("from_device_id", device.ID).OrWhereEq("to_device_id", device.ID).Delete(ctx)

		return err
	})
	if err != nil {
		return device, err
	}

	details := map[string]any{}
	if !samePlace(before, device) {
		details["from"], details["to"] = place(before), place(device)
	}
	Audit(ctx, "device.updated", device.Name, details)
	live.Changed(ctx, "updated "+device.Name)

	return withFaceplatePorts(ctx, device)
}

func DeleteDevice(ctx context.Context, device models.Device) error {
	if err := model.Delete(ctx, &device); err != nil {
		return err
	}
	Audit(ctx, "device.deleted", device.Name, nil)
	live.Changed(ctx, "removed "+device.Name)

	return nil
}

func FindDevice(ctx context.Context, id int64) (models.Device, error) {
	return found(model.Query[models.Device]().WhereEq("id", id).First(ctx))
}

// Devices lists a site's devices, or every device for site 0, racked ones top down first.
func Devices(ctx context.Context, siteID int64) ([]models.Device, error) {
	q := model.Query[models.Device]()
	if siteID != 0 {
		q = q.WhereEq("site_id", siteID)
	}

	return q.OrderBy("rack_id").OrderByDesc("position").OrderBy("name").Get(ctx)
}

func samePlace(a, b models.Device) bool {
	return place(a) == place(b)
}

func place(d models.Device) string {
	if d.RackID == nil {
		return fmt.Sprintf("site %d, off rack", d.SiteID)
	}
	if d.Position == nil {
		return fmt.Sprintf("rack %d, unplaced", *d.RackID)
	}

	return fmt.Sprintf("rack %d, U%d %s", *d.RackID, *d.Position, d.Face)
}

// CableDetails are what a person sets on a cable.
type CableDetails struct {
	FromDeviceID int64
	FromPort     *string
	ToDeviceID   int64
	ToPort       *string
	Kind         string
	Color        *string
	LengthCM     *int
	Label        *string
	Planned      bool
}

func CableDetailsOf(c models.Cable) CableDetails {
	return CableDetails{
		FromDeviceID: c.FromDeviceID, FromPort: c.FromPort, ToDeviceID: c.ToDeviceID, ToPort: c.ToPort, Kind: c.Kind,
		Color: c.Color, LengthCM: c.LengthCM, Label: c.Label, Planned: c.Planned,
	}
}

func (d CableDetails) apply(ctx context.Context, cable *models.Cable) error {
	if d.Kind == "" {
		d.Kind = "ethernet"
	}
	if !slices.Contains(CableKinds, d.Kind) {
		return &Problem{"kind", "Choose what kind of cable it is."}
	}
	if d.FromDeviceID == d.ToDeviceID {
		return &Problem{"to_device_id", "A cable joins two different devices."}
	}
	from, err := FindDevice(ctx, d.FromDeviceID)
	if err != nil {
		return &Problem{"from_device_id", "Choose the device it starts at."}
	}
	to, err := FindDevice(ctx, d.ToDeviceID)
	if err != nil {
		return &Problem{"to_device_id", "Choose the device it ends at."}
	}
	if from.SiteID != to.SiteID {
		return &Problem{"to_device_id", "Both ends have to be at the same site."}
	}
	if d.LengthCM != nil && (*d.LengthCM < 1 || *d.LengthCM > 100_000) {
		return &Problem{"length_cm", "Length is in centimeters, between 1 and 100000."}
	}

	d.FromPort, d.ToPort = blankNil(d.FromPort), blankNil(d.ToPort)
	for _, end := range []struct {
		field  string
		device models.Device
		port   *string
	}{{"from_port", from, d.FromPort}, {"to_port", to, d.ToPort}} {
		if end.port == nil {
			continue
		}
		ok, err := recordedPort(ctx, end.device, *end.port)
		if err != nil {
			return err
		}
		if !ok {
			return &Problem{end.field, fmt.Sprintf("%s has no port named %s. Add it under the device's ports first.", end.device.Name, *end.port)}
		}
		taken, err := portTaken(ctx, cable.ID, end.device.ID, *end.port)
		if err != nil {
			return err
		}
		if taken {
			return &Problem{end.field, fmt.Sprintf("Port %s on %s already has a cable.", *end.port, end.device.Name)}
		}
	}

	cable.SiteID, cable.FromDeviceID, cable.FromPort, cable.ToDeviceID, cable.ToPort = from.SiteID, from.ID, d.FromPort, to.ID, d.ToPort
	cable.Kind, cable.Color, cable.LengthCM, cable.Label, cable.Planned = d.Kind, blankNil(d.Color), d.LengthCM, blankNil(d.Label), d.Planned

	return nil
}

func portTaken(ctx context.Context, cableID, deviceID int64, port string) (bool, error) {
	count, err := db.Table("cables").Where("id", "!=", cableID).WhereGroup(func(q *db.Query) *db.Query {
		return q.WhereGroup(func(q *db.Query) *db.Query { return q.WhereEq("from_device_id", deviceID).WhereEq("from_port", port) }).
			OrWhereGroup(func(q *db.Query) *db.Query { return q.WhereEq("to_device_id", deviceID).WhereEq("to_port", port) })
	}).Count(ctx)

	return count > 0, err
}

func CreateCable(ctx context.Context, d CableDetails) (models.Cable, error) {
	var cable models.Cable
	if err := d.apply(ctx, &cable); err != nil {
		return cable, err
	}
	if err := model.Create(ctx, &cable); err != nil {
		return cable, err
	}
	Audit(ctx, "cable.created", cableName(ctx, cable), nil)
	live.Changed(ctx, "added a cable")

	return cable, nil
}

func UpdateCable(ctx context.Context, cable models.Cable, d CableDetails) (models.Cable, error) {
	if err := d.apply(ctx, &cable); err != nil {
		return cable, err
	}
	if err := model.Save(ctx, &cable); err != nil {
		return cable, err
	}
	Audit(ctx, "cable.updated", cableName(ctx, cable), nil)
	live.Changed(ctx, "updated a cable")

	return cable, nil
}

func DeleteCable(ctx context.Context, cable models.Cable) error {
	if err := model.Delete(ctx, &cable); err != nil {
		return err
	}
	Audit(ctx, "cable.deleted", cableName(ctx, cable), nil)
	live.Changed(ctx, "removed a cable")

	return nil
}

func FindCable(ctx context.Context, id int64) (models.Cable, error) {
	return found(model.Query[models.Cable]().WhereEq("id", id).First(ctx))
}

func Cables(ctx context.Context, siteID int64) ([]models.Cable, error) {
	q := model.Query[models.Cable]()
	if siteID != 0 {
		q = q.WhereEq("site_id", siteID)
	}

	return q.OrderBy("id").Get(ctx)
}

// cableName names a cable in the audit log by its label, or by its two ends, such as
// "gateway 10 to core-switch 25".
func cableName(ctx context.Context, c models.Cable) string {
	if c.Label != nil {
		return *c.Label
	}
	end := func(id int64, port *string) string {
		name := fmt.Sprintf("device %d", id)
		if device, err := FindDevice(ctx, id); err == nil {
			name = device.Name
		}
		if port != nil && *port != "" {
			name += " " + *port
		}

		return name
	}

	return end(c.FromDeviceID, c.FromPort) + " to " + end(c.ToDeviceID, c.ToPort)
}

// found turns a missing row into ErrNotFound.
func found[T any](v T, err error) (T, error) {
	if db.IsNotFound(err) {
		return v, ErrNotFound
	}

	return v, err
}
