package actions

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"rackhand/live"
	"rackhand/models"
)

// PortDetails are what a person sets on a port.
type PortDetails struct {
	DeviceID int64
	Name     string
	Kind     string
	Face     string
	Speed    *string
	PoE      bool
	Notes    *string
}

func PortDetailsOf(p models.Port) PortDetails {
	return PortDetails{DeviceID: p.DeviceID, Name: p.Name, Kind: p.Kind, Face: p.Face, Speed: p.Speed, PoE: p.PoE, Notes: p.Notes}
}

// PortRun adds count ports in one go, named from Prefix and Start: "1" to "24", or "eth0" to "eth3".
type PortRun struct {
	DeviceID int64
	Prefix   string
	Start    int
	Count    int
	Kind     string
	Face     string
	Speed    *string
	PoE      bool
}

func (d *PortDetails) check(ctx context.Context, portID int64) (models.Device, error) {
	device, err := FindDevice(ctx, d.DeviceID)
	if err != nil {
		return device, &Problem{"device_id", "Choose the device the port is on."}
	}
	d.Name = strings.TrimSpace(d.Name)
	if d.Name == "" {
		return device, &Problem{"name", "Give the port a name, such as 1 or eth0."}
	}
	if len(d.Name) > 50 {
		return device, &Problem{"name", "A port's name is 50 characters at most."}
	}
	if d.Kind == "" {
		d.Kind = "rj45"
	}
	if !slices.Contains(PortKinds, d.Kind) {
		return device, &Problem{"kind", "Choose what kind of port it is."}
	}
	if d.Face == "" {
		d.Face = "front"
	}
	if !slices.Contains(DeviceFaces, d.Face) {
		return device, &Problem{"face", "Choose the front or the rear."}
	}
	d.Speed, d.Notes = blankNil(d.Speed), blankNil(d.Notes)
	count, err := db.Table("ports").WhereEq("device_id", d.DeviceID).WhereEq("name", d.Name).Where("id", "!=", portID).Count(ctx)
	if err != nil {
		return device, err
	}
	if count > 0 {
		return device, &Problem{"name", fmt.Sprintf("%s already has a port named %s.", device.Name, d.Name)}
	}

	return device, nil
}

func CreatePort(ctx context.Context, d PortDetails) (models.Port, error) {
	device, err := d.check(ctx, 0)
	if err != nil {
		return models.Port{}, err
	}
	next, err := nextPortPosition(ctx, device.ID)
	if err != nil {
		return models.Port{}, err
	}
	port := models.Port{DeviceID: device.ID, Name: d.Name, Kind: d.Kind, Face: d.Face, Speed: d.Speed, PoE: d.PoE, Position: next, Notes: d.Notes}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &port); err != nil {
			return err
		}
		return countPorts(ctx, device.ID)
	})
	if err != nil {
		return port, err
	}
	Audit(ctx, "port.created", device.Name+" "+port.Name, nil)
	live.Changed(ctx, "added a port to "+device.Name)

	return port, nil
}

// AddPorts adds a run of ports, leaving out any name the device already has.
func AddPorts(ctx context.Context, r PortRun) ([]models.Port, error) {
	if r.Count < 1 || r.Count > 128 {
		return nil, &Problem{"count", "Add between 1 and 128 ports at a time."}
	}
	if r.Start < 0 {
		return nil, &Problem{"start", "Numbering starts at 0 or more."}
	}
	specs := make([]PortSpec, r.Count)
	for i := range specs {
		specs[i] = PortSpec{Name: strings.TrimLeft(r.Prefix, " ") + strconv.Itoa(r.Start+i), Kind: r.Kind, Face: r.Face, Speed: r.Speed, PoE: r.PoE}
	}

	return addSpecs(ctx, r.DeviceID, specs, "port.created")
}

// AddFaceplatePorts gives a device the ports its faceplate comes with, leaving out any it has.
func AddFaceplatePorts(ctx context.Context, device models.Device) ([]models.Port, error) {
	if device.Faceplate == nil {
		return nil, &Problem{"faceplate", fmt.Sprintf("%s has no faceplate to take ports from.", device.Name)}
	}
	plate, ok := FindFaceplate(*device.Faceplate)
	if !ok || len(plate.Ports) == 0 {
		return nil, &Problem{"faceplate", "That faceplate comes with no ports."}
	}

	return addSpecs(ctx, device.ID, plate.Ports, "port.faceplate")
}

func addSpecs(ctx context.Context, deviceID int64, specs []PortSpec, action string) ([]models.Port, error) {
	device, err := FindDevice(ctx, deviceID)
	if err != nil {
		return nil, &Problem{"device_id", "Choose the device the ports are on."}
	}
	have, err := db.Table("ports").WhereEq("device_id", deviceID).Pluck[string](ctx, "name")
	if err != nil {
		return nil, err
	}
	next, err := nextPortPosition(ctx, deviceID)
	if err != nil {
		return nil, err
	}

	added := []models.Port{}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		for _, spec := range specs {
			d := PortDetails{DeviceID: deviceID, Name: spec.Name, Kind: spec.Kind, Face: spec.Face, Speed: spec.Speed, PoE: spec.PoE}
			if slices.Contains(have, strings.TrimSpace(d.Name)) {
				continue
			}
			if _, err := d.check(ctx, 0); err != nil {
				return err
			}
			port := models.Port{DeviceID: deviceID, Name: d.Name, Kind: d.Kind, Face: d.Face, Speed: d.Speed, PoE: d.PoE, Position: next}
			if err := model.Create(ctx, &port); err != nil {
				return err
			}
			have, next = append(have, port.Name), next+1
			added = append(added, port)
		}
		return countPorts(ctx, deviceID)
	})
	if err != nil {
		return nil, err
	}
	if len(added) > 0 {
		Audit(ctx, action, device.Name, map[string]any{"added": len(added)})
		live.Changed(ctx, "added ports to "+device.Name)
	}

	return added, nil
}

// UpdatePort changes a port. A new name carries over to the cables plugged into it.
func UpdatePort(ctx context.Context, port models.Port, d PortDetails) (models.Port, error) {
	d.DeviceID = port.DeviceID
	device, err := d.check(ctx, port.ID)
	if err != nil {
		return port, err
	}
	before := port.Name
	port.Name, port.Kind, port.Face, port.Speed, port.PoE, port.Notes = d.Name, d.Kind, d.Face, d.Speed, d.PoE, d.Notes
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Save(ctx, &port); err != nil {
			return err
		}
		if before == port.Name {
			return nil
		}
		return renameCableEnds(ctx, port.DeviceID, before, &port.Name)
	})
	if err != nil {
		return port, err
	}
	Audit(ctx, "port.updated", device.Name+" "+port.Name, nil)
	live.Changed(ctx, "updated a port on "+device.Name)

	return port, nil
}

// DeletePort removes a port. A cable plugged into it stays, with that end's port left blank.
func DeletePort(ctx context.Context, port models.Port) error {
	device, err := FindDevice(ctx, port.DeviceID)
	if err != nil {
		return err
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Delete(ctx, &port); err != nil {
			return err
		}
		if err := renameCableEnds(ctx, port.DeviceID, port.Name, nil); err != nil {
			return err
		}
		return countPorts(ctx, port.DeviceID)
	})
	if err != nil {
		return err
	}
	Audit(ctx, "port.deleted", device.Name+" "+port.Name, nil)
	live.Changed(ctx, "removed a port from "+device.Name)

	return nil
}

func FindPort(ctx context.Context, id int64) (models.Port, error) {
	return found(model.Query[models.Port]().WhereEq("id", id).First(ctx))
}

// Ports lists the ports on one device, or on every device at a site, in the order they're drawn.
func Ports(ctx context.Context, siteID, deviceID int64) ([]models.Port, error) {
	q := model.Query[models.Port]()
	if deviceID != 0 {
		q = q.WhereEq("device_id", deviceID)
	}
	if siteID != 0 {
		ids, err := db.Table("devices").WhereEq("site_id", siteID).Pluck[int64](ctx, "id")
		if err != nil {
			return nil, err
		}
		if len(ids) == 0 {
			return []models.Port{}, nil
		}
		q = q.WhereIn("device_id", ids)
	}

	return q.OrderBy("device_id").OrderBy("position").OrderBy("id").Get(ctx)
}

// PortConnection is a port with what's plugged into it.
type PortConnection struct {
	models.Port
	Device string     `json:"device"`
	Cable  *PortCable `json:"cable"`
}

// PortCable is the cable in a port and where its other end goes.
type PortCable struct {
	ID       int64   `json:"id"`
	Kind     string  `json:"kind"`
	Color    *string `json:"color"`
	Label    *string `json:"label"`
	Planned  bool    `json:"planned"`
	ToDevice string  `json:"to_device"`
	ToID     int64   `json:"to_device_id"`
	ToPort   *string `json:"to_port"`
}

// Wiring lists ports with the cable in each, for a device or a site.
func Wiring(ctx context.Context, siteID, deviceID int64) ([]PortConnection, error) {
	ports, err := Ports(ctx, siteID, deviceID)
	if err != nil {
		return nil, err
	}
	if siteID == 0 && deviceID != 0 {
		device, err := FindDevice(ctx, deviceID)
		if err != nil {
			return nil, err
		}
		siteID = device.SiteID
	}
	devices, err := Devices(ctx, siteID)
	if err != nil {
		return nil, err
	}
	cables, err := Cables(ctx, siteID)
	if err != nil {
		return nil, err
	}
	names := map[int64]string{}
	for _, d := range devices {
		names[d.ID] = d.Name
	}

	wiring := make([]PortConnection, len(ports))
	for i, p := range ports {
		wiring[i] = PortConnection{Port: p, Device: names[p.DeviceID]}
		for _, c := range cables {
			if c.FromDeviceID == p.DeviceID && c.FromPort != nil && *c.FromPort == p.Name {
				wiring[i].Cable = &PortCable{ID: c.ID, Kind: c.Kind, Color: c.Color, Label: c.Label, Planned: c.Planned, ToDevice: names[c.ToDeviceID], ToID: c.ToDeviceID, ToPort: c.ToPort}
			} else if c.ToDeviceID == p.DeviceID && c.ToPort != nil && *c.ToPort == p.Name {
				wiring[i].Cable = &PortCable{ID: c.ID, Kind: c.Kind, Color: c.Color, Label: c.Label, Planned: c.Planned, ToDevice: names[c.FromDeviceID], ToID: c.FromDeviceID, ToPort: c.FromPort}
			}
		}
	}

	return wiring, nil
}

// recordedPort says whether a cable end may use port on device: any name on a device without
// recorded ports, one of its ports otherwise.
func recordedPort(ctx context.Context, device models.Device, port string) (bool, error) {
	ports, err := db.Table("ports").WhereEq("device_id", device.ID).Pluck[string](ctx, "name")
	if err != nil || len(ports) == 0 {
		return err == nil, err
	}

	return slices.Contains(ports, port), nil
}

func renameCableEnds(ctx context.Context, deviceID int64, from string, to *string) error {
	var value any
	if to != nil {
		value = *to
	}
	if _, err := db.Table("cables").WhereEq("from_device_id", deviceID).WhereEq("from_port", from).Update(ctx, db.Values{"from_port": value}); err != nil {
		return err
	}
	_, err := db.Table("cables").WhereEq("to_device_id", deviceID).WhereEq("to_port", from).Update(ctx, db.Values{"to_port": value})

	return err
}

// countPorts keeps a device's port count in step with its recorded ports.
func countPorts(ctx context.Context, deviceID int64) error {
	count, err := db.Table("ports").WhereEq("device_id", deviceID).Count(ctx)
	if err != nil {
		return err
	}
	_, err = db.Table("devices").WhereEq("id", deviceID).Update(ctx, db.Values{"ports": count})

	return err
}

func nextPortPosition(ctx context.Context, deviceID int64) (int, error) {
	positions, err := db.Table("ports").WhereEq("device_id", deviceID).Pluck[int](ctx, "position")
	next := 0
	for _, p := range positions {
		next = max(next, p+1)
	}

	return next, err
}
