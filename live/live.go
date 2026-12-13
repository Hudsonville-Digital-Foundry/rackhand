// Package live keeps open pages current.
//
// Every change to the lab dispatches LabChanged, a broadcast event, and page props follow it with
// inertia's LiveOn, as the framework's broadcasting guide describes. Rather than run a Reverb
// server, Store writes each broadcast to the live_events table and the stream at GET /live
// (handlers/liveupdates) sends them to open pages as server-sent events, so a self-hosted Rackhand
// needs nothing more. resources/js/lib/live.ts is the browser half.
package live

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/broadcast"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/inertia"

	"rackhand/models"
)

const table = "live_events"

// keep is how long a broadcast stays: long enough for a page whose stream dropped to catch up.
const keep = time.Hour

// LabChanged says something the lab's pages show has changed, such as a device moving or a
// service going down. Note is what happened in a few words, for the others to read, or empty to
// change pages quietly.
type LabChanged struct {
	By     int64
	ByName string
	Note   string
}

func (LabChanged) BroadcastOn() []broadcast.Channel { return []broadcast.Channel{LabChannel} }

func (LabChanged) BroadcastNow() bool { return true }

// LabChannel is the one channel every signed-in person follows: a Rackhand is one lab.
var LabChannel = broadcast.Private("lab")

// Changed tells open pages that the lab changed, with a note for the others when a person made
// the change. A page that misses one update is no reason to fail the change, so a failure is only
// logged.
func Changed(ctx context.Context, note string) {
	e := LabChanged{ByName: "Rackhand", Note: note}
	if auth.ID(ctx) != "" {
		if user := models.CurrentUser(ctx); user != nil {
			e.By, e.ByName, e.Note = user.ID, FirstName(user.Name), note
		}
	}
	if err := event.Dispatch(ctx, e); err != nil {
		slog.WarnContext(ctx, "live: couldn't announce a change", "error", err)
	}
}

// FirstName is how the others see someone: by first name.
func FirstName(name string) string {
	first, _, _ := strings.Cut(strings.TrimSpace(name), " ")

	return first
}

// Store records a dispatched change for open pages. bootstrap registers it as a listener.
func Store(ctx context.Context, e LabChanged) error {
	now := date.Now(ctx)
	rows := []db.Values{}
	for _, channel := range e.BroadcastOn() {
		rows = append(rows, db.Values{
			"channel": channel.String(), "event": broadcast.EventName(e), "by_user_id": zeroNil(e.By),
			"by_name": e.ByName, "note": e.Note, "created_at": now,
		})
	}
	if err := db.Table(table).Insert(ctx, rows...); err != nil {
		slog.WarnContext(ctx, "live: couldn't record a change for open pages", "error", err)
	}

	return nil
}

// Prune deletes broadcasts too old for any page to still want.
func Prune(ctx context.Context) error {
	_, err := db.Table(table).Where("created_at", "<", date.Now(ctx).Add(-keep)).Delete(ctx)

	return err
}

// Broadcast is one stored change, as a page receives it.
type Broadcast struct {
	ID       int64  `json:"-" db:"id"`
	Channel  string `json:"channel" db:"channel"`
	Event    string `json:"event" db:"event"`
	ByUserID *int64 `json:"by" db:"by_user_id"`
	ByName   string `json:"by_name" db:"by_name"`
	Note     string `json:"note" db:"note"`
}

// Start is where a page that just loaded starts following: a few seconds back, so a change made
// between rendering the page and opening its stream still reaches it.
func Start(ctx context.Context) (int64, error) {
	ids, err := db.Table(table).Where("created_at", "<", date.Now(ctx).Add(-5*time.Second)).OrderByDesc("id").Limit(1).Pluck[int64](ctx, "id")
	if err != nil || len(ids) == 0 {
		return 0, err
	}

	return ids[0], nil
}

// Since returns the broadcasts on channels after the one with ID after, oldest first.
func Since(ctx context.Context, channels []string, after int64) ([]Broadcast, error) {
	if len(channels) == 0 {
		return nil, nil
	}

	return db.Table(table).Select("id", "channel", "event", "by_user_id", "by_name", "note").
		WhereIn("channel", channels).
		Where("id", ">", after).
		OrderBy("id").
		Limit(200).
		Get[Broadcast](ctx)
}

// Channels are the channels a signed-in person may follow.
func Channels(*models.User) []broadcast.Channel {
	return []broadcast.Channel{LabChannel}
}

// Page makes every prop of a page reload when the lab changes.
func Page(props inertia.Props) inertia.Props {
	followed := inertia.Props{}
	for key, value := range props {
		prop, ok := value.(*inertia.Prop)
		if !ok {
			prop = inertia.Lazy(func(context.Context) (any, error) { return value, nil })
		}
		followed[key] = prop.LiveOn(LabChannel, LabChanged{})
	}

	return followed
}

func zeroNil(id int64) *int64 {
	if id == 0 {
		return nil
	}

	return &id
}
