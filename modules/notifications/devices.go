package notifications

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"rackhand/actions"
)

// Device is one browser or installed app someone turned notifications on in: the push
// subscription the browser handed over.
type Device struct {
	ID           int64      `json:"id"`
	UserID       int64      `json:"-"`
	Name         string     `json:"name"`
	Endpoint     string     `json:"-"`
	EndpointHash string     `json:"endpoint_hash"`
	P256dh       string     `json:"-"`
	Auth         string     `json:"-"`
	LastSentAt   *time.Time `json:"last_sent_at"`
	LastError    *string    `json:"last_error"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

func (Device) TableName() string { return "push_devices" }

func hashEndpoint(endpoint string) string {
	sum := sha256.Sum256([]byte(endpoint))

	return hex.EncodeToString(sum[:])
}

// Subscription is what the browser's PushManager hands over, plus a name for the device.
type Subscription struct {
	Endpoint string
	P256dh   string
	Auth     string
	Name     string
}

// Subscribe saves a person's device, or moves it to them when someone else signed in on it before.
func Subscribe(ctx context.Context, userID int64, s Subscription) (Device, error) {
	if !allowedEndpoint(s.Endpoint) {
		return Device{}, &actions.Problem{Field: "endpoint", Message: "This browser's push service isn't one Rackhand knows."}
	}
	if _, err := encrypt([]byte("check"), s.P256dh, s.Auth); err != nil {
		return Device{}, &actions.Problem{Field: "endpoint", Message: "This browser handed over a broken subscription. Try again."}
	}
	name := s.Name
	if name == "" {
		name = "This device"
	}
	device, _, err := model.UpdateOrCreate[Device](ctx,
		db.Values{"endpoint_hash": hashEndpoint(s.Endpoint)},
		db.Values{
			"user_id": userID, "name": truncate(name, 120), "endpoint": s.Endpoint,
			"p256dh": s.P256dh, "auth": s.Auth, "last_error": nil,
		},
	)
	if err != nil {
		return device, err
	}
	actions.Audit(ctx, "notifications.device_added", device.Name, nil)

	return device, nil
}

// DevicesOf is a person's own devices.
func DevicesOf(ctx context.Context, userID int64) ([]Device, error) {
	return model.Query[Device]().WhereEq("user_id", userID).OrderBy("id").Get(ctx)
}

// RemoveDevice stops notifications to one of the person's own devices.
func RemoveDevice(ctx context.Context, userID, deviceID int64) error {
	device, err := model.Query[Device]().WhereEq("user_id", userID).WhereEq("id", deviceID).First(ctx)
	if db.IsNotFound(err) {
		return actions.ErrNotFound
	}
	if err != nil {
		return err
	}
	if _, err := model.Query[Device]().WhereEq("id", device.ID).Delete(ctx); err != nil {
		return err
	}
	actions.Audit(ctx, "notifications.device_removed", device.Name, nil)

	return nil
}

func markSent(ctx context.Context, device Device, failure error) error {
	values := db.Values{"last_sent_at": date.Now(ctx), "last_error": nil}
	if failure != nil {
		values = db.Values{"last_error": truncate(failure.Error(), 250)}
	}
	_, err := model.Query[Device]().WhereEq("id", device.ID).Update(ctx, values)

	return err
}

func truncate(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}

	return string(runes[:limit-1]) + "…"
}
