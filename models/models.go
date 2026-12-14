// Package models holds Rackhand's records. A Rackhand is one lab: the people who sign in, the
// sites and racks it's spread over, the devices and cables in them, and the services they run.
package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
)

type User struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	Email         string    `json:"email"`
	Password      string    `json:"-"`
	OIDCSubject   *string   `json:"-" db:"oidc_subject"`
	RememberToken *string   `json:"-"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

// Site is a place the lab lives, such as a basement or a closet.
type Site struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Location  *string   `json:"location"`
	Notes     *string   `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Rack is a rack at a site, 19 or 10 inches wide and Units tall. A planned rack is one that
// doesn't exist yet, such as a mini rack being laid out.
type Rack struct {
	ID        int64     `json:"id"`
	SiteID    int64     `json:"site_id"`
	Name      string    `json:"name"`
	Units     int       `json:"units"`
	Width     string    `json:"width"`
	DepthMM   *int      `json:"depth_mm" db:"depth_mm"`
	Planned   bool      `json:"planned"`
	Notes     *string   `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Device is a piece of hardware. In a rack it takes Height units starting at Position, counted
// from 1 at the bottom, on the front or rear face; without a rack or position it sits on a shelf.
type Device struct {
	ID         int64   `json:"id"`
	SiteID     int64   `json:"site_id"`
	RackID     *int64  `json:"rack_id"`
	Name       string  `json:"name"`
	Kind       string  `json:"kind"`
	Make       *string `json:"make"`
	Model      *string `json:"model"`
	Position   *int    `json:"position"`
	Height     int     `json:"height"`
	Face       string  `json:"face"`
	FullDepth  bool    `json:"full_depth"`
	PowerWatts *int    `json:"power_watts"`
	Ports      int     `json:"ports"`
	// Faceplate is the key of the drawing from actions.Faceplates, or nil to draw it by kind.
	Faceplate *string `json:"faceplate"`
	// Address is how the lab reaches it, such as an IP address or host name.
	Address   *string   `json:"address"`
	Planned   bool      `json:"planned"`
	Notes     *string   `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Cable joins a port on one device to a port on another.
type Cable struct {
	ID           int64     `json:"id"`
	SiteID       int64     `json:"site_id"`
	FromDeviceID int64     `json:"from_device_id"`
	FromPort     *string   `json:"from_port"`
	ToDeviceID   int64     `json:"to_device_id"`
	ToPort       *string   `json:"to_port"`
	Kind         string    `json:"kind"`
	Color        *string   `json:"color"`
	LengthCM     *int      `json:"length_cm" db:"length_cm"`
	Label        *string   `json:"label"`
	Planned      bool      `json:"planned"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Port is a socket on a device, on its front or rear. A cable's end names the port it plugs into,
// so a port is connected when a cable at its device carries its name.
type Port struct {
	ID        int64     `json:"id"`
	DeviceID  int64     `json:"device_id"`
	Name      string    `json:"name"`
	Kind      string    `json:"kind"`
	Face      string    `json:"face"`
	Speed     *string   `json:"speed"`
	PoE       bool      `json:"poe" db:"poe"`
	Position  int       `json:"position"`
	Notes     *string   `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Service is something the lab runs, shown as a tile on Home. DeviceID places it on the hardware
// that runs it. Status is the result of its last check: up, down, or unknown.
type Service struct {
	ID           int64      `json:"id"`
	Name         string     `json:"name"`
	GroupName    string     `json:"group_name"`
	URL          *string    `json:"url" db:"url"`
	Icon         *string    `json:"icon"`
	Description  *string    `json:"description"`
	DeviceID     *int64     `json:"device_id"`
	Position     int        `json:"position"`
	CheckEnabled bool       `json:"check_enabled"`
	Status       string     `json:"status"`
	StatusCode   *int       `json:"status_code"`
	LatencyMS    *int       `json:"latency_ms" db:"latency_ms"`
	CheckedAt    *time.Time `json:"checked_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// ModuleState is whether a module is on, and its connection settings, encrypted since they hold
// API keys.
type ModuleState struct {
	ID        int64                               `json:"id"`
	Module    string                              `json:"module"`
	Enabled   bool                                `json:"enabled"`
	Settings  *crypt.Encrypted[map[string]string] `json:"-"`
	CreatedAt time.Time                           `json:"created_at"`
	UpdatedAt time.Time                           `json:"updated_at"`
}

func (ModuleState) TableName() string { return "modules" }

// AuditEvent is one change someone made, in the app or through a tool.
type AuditEvent struct {
	ID        int64     `json:"id"`
	UserID    *int64    `json:"user_id"`
	UserName  string    `json:"user_name"`
	Via       string    `json:"via"`
	Action    string    `json:"action"`
	Subject   string    `json:"subject"`
	Details   *string   `json:"details"`
	CreatedAt time.Time `json:"created_at"`
}
