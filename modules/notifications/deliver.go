package notifications

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"rackhand/actions"
	"rackhand/core"
	"rackhand/modules/checks"
)

// Problem is something in the lab worth a push: a module's notice on Home, or a service whose
// status check failed.
type Problem struct {
	ID        int64     `json:"-"`
	Key       string    `json:"key"`
	Module    string    `json:"module"`
	Level     string    `json:"level"`
	Title     string    `json:"title"`
	Detail    *string   `json:"detail"`
	Href      *string   `json:"href"`
	Missed    int       `json:"-"`
	StartedAt time.Time `json:"started_at"`
}

func (Problem) TableName() string { return "notification_states" }

// clearAfter is how many rounds in a row a problem must be gone before it counts as cleared, so
// one slow answer from a module doesn't send "cleared" and then the problem again.
const clearAfter = 2

// batchOver is how many problems one round sends separately. More than that arrive as one push
// that lists them, such as when the module is first turned on or a whole host goes down.
const batchOver = 3

type options struct {
	warnings, skipServices, skipCleared bool
}

func optionsOf(ctx context.Context) (options, error) {
	settings, err := core.SettingsOf(ctx, ID)

	return options{
		warnings:     settings.Bool("warnings"),
		skipServices: settings.Bool("skip_services"),
		skipCleared:  settings.Bool("skip_cleared"),
	}, err
}

// current is every problem in the lab right now that the settings say to send.
func current(ctx context.Context, o options) ([]Problem, error) {
	found := []Problem{}
	for _, notice := range core.Notices(ctx) {
		if notice.Level != "critical" && (notice.Level != "warning" || !o.warnings) {
			continue
		}
		found = append(found, Problem{
			Key: keyOf(notice.Module, notice.Title), Module: notice.Module, Level: notice.Level, Title: notice.Title,
			Detail: blankNil(notice.Detail), Href: blankNil(notice.Href),
		})
	}

	if !o.skipServices && core.Enabled(ctx, checks.ID) {
		services, err := actions.Services(ctx)
		if err != nil {
			return nil, err
		}
		for _, s := range services {
			if !s.CheckEnabled || s.Status != "down" {
				continue
			}
			title := s.Name + " is down"
			found = append(found, Problem{
				Key: keyOf(checks.ID, title), Module: checks.ID, Level: "critical", Title: title,
				Detail: blankNil(s.GroupName), Href: blankNil("/"),
			})
		}
	}

	return found, nil
}

// RoundResult is what one round found and sent.
type RoundResult struct {
	Started []Problem `json:"started"`
	Cleared []Problem `json:"cleared"`
	Sent    int       `json:"sent"`
}

// Round compares the lab's problems with the last round's, and pushes the ones that started or
// cleared to every device.
func Round(ctx context.Context) (RoundResult, error) {
	result := RoundResult{Started: []Problem{}, Cleared: []Problem{}}
	o, err := optionsOf(ctx)
	if err != nil {
		return result, err
	}
	now, err := current(ctx, o)
	if err != nil {
		return result, err
	}
	known, err := model.Query[Problem]().Get(ctx)
	if err != nil {
		return result, err
	}

	seen := map[string]bool{}
	for _, p := range now {
		seen[p.Key] = true
	}
	was := map[string]Problem{}
	for _, p := range known {
		was[p.Key] = p
	}

	at := date.Now(ctx)
	for _, p := range now {
		if old, ok := was[p.Key]; ok {
			if old.Missed > 0 {
				if _, err := model.Query[Problem]().WhereEq("key", p.Key).Update(ctx, db.Values{"missed": 0}); err != nil {
					return result, err
				}
			}
			continue
		}
		if containsKey(result.Started, p.Key) {
			continue
		}
		p.StartedAt = at
		inserted, err := db.Table("notification_states").InsertOrIgnore(ctx, db.Values{
			"key": p.Key, "module": p.Module, "level": p.Level, "title": truncate(p.Title, 250),
			"detail": p.Detail, "href": p.Href, "missed": 0, "started_at": at,
		})
		if err != nil {
			return result, err
		}
		if inserted > 0 {
			result.Started = append(result.Started, p)
		}
	}
	for _, p := range known {
		if seen[p.Key] {
			continue
		}
		if p.Missed+1 < clearAfter {
			if _, err := model.Query[Problem]().WhereEq("key", p.Key).Update(ctx, db.Values{"missed": p.Missed + 1}); err != nil {
				return result, err
			}
			continue
		}
		if _, err := model.Query[Problem]().WhereEq("key", p.Key).Delete(ctx); err != nil {
			return result, err
		}
		result.Cleared = append(result.Cleared, p)
	}

	pushes := startedPushes(ctx, result.Started)
	if !o.skipCleared {
		pushes = append(pushes, clearedPushes(result.Cleared)...)
	}
	if len(pushes) == 0 {
		return result, nil
	}
	devices, err := model.Query[Device]().OrderBy("id").Get(ctx)
	if err != nil {
		return result, err
	}
	for _, device := range devices {
		for _, push := range pushes {
			if err := pushTo(ctx, device, push); err != nil {
				slog.WarnContext(ctx, "notifications: a push didn't go out", "device", device.ID, "error", err)
				break
			}
			result.Sent++
		}
	}

	return result, nil
}

// Push is one notification on a device.
type Push struct {
	Title  string
	Body   string
	Path   string
	Tag    string
	Urgent bool
}

func startedPushes(ctx context.Context, started []Problem) []Push {
	if len(started) == 0 {
		return nil
	}
	if len(started) > batchOver {
		return []Push{{
			Title: fmt.Sprintf("%d problems in the lab", len(started)), Body: titles(started),
			Path: "/", Tag: "started", Urgent: anyCritical(started),
		}}
	}
	pushes := []Push{}
	for _, p := range started {
		body := moduleName(ctx, p.Module)
		if p.Detail != nil {
			body = *p.Detail
		}
		pushes = append(pushes, Push{Title: p.Title, Body: body, Path: hrefOf(p), Tag: p.Key, Urgent: p.Level == "critical"})
	}

	return pushes
}

func clearedPushes(cleared []Problem) []Push {
	if len(cleared) == 0 {
		return nil
	}
	if len(cleared) > batchOver {
		return []Push{{Title: fmt.Sprintf("%d problems cleared", len(cleared)), Body: titles(cleared), Path: "/", Tag: "cleared"}}
	}
	pushes := []Push{}
	for _, p := range cleared {
		pushes = append(pushes, Push{Title: "Cleared: " + p.Title, Body: "Started " + p.StartedAt.Format("Jan 2, 3:04 PM") + ".", Path: hrefOf(p), Tag: p.Key})
	}

	return pushes
}

type payload struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url"`
	Tag   string `json:"tag,omitempty"`
}

// pushTo sends one push to one device. A device whose browser unsubscribed is forgotten.
func pushTo(ctx context.Context, device Device, push Push) error {
	key, err := signingKey(ctx)
	if err != nil {
		return err
	}
	content, err := json.Marshal(payload{
		Title: truncate(oneLine(push.Title), 80),
		Body:  truncate(oneLine(push.Body), 300),
		URL:   push.Path,
		Tag:   push.Tag,
	})
	if err != nil {
		return err
	}

	err = sendPush(ctx, key, subject(ctx), pushMessage{
		Endpoint: device.Endpoint, P256dh: device.P256dh, Auth: device.Auth,
		Payload: content, Urgent: push.Urgent, Topic: topicOf(push.Tag),
	})
	if errors.Is(err, errGone) {
		slog.InfoContext(ctx, "notifications: forgetting a device that unsubscribed", "device", device.ID, "error", err)
		_, deleteErr := model.Query[Device]().WhereEq("id", device.ID).Delete(ctx)
		return errors.Join(errors.New("its browser turned notifications off, so Rackhand forgot it"), deleteErr)
	}

	return errors.Join(err, markSent(ctx, device, err))
}

// SendTest pushes a test to each of the person's devices, and says how many it reached.
func SendTest(ctx context.Context, userID int64) (int, error) {
	devices, err := DevicesOf(ctx, userID)
	if err != nil {
		return 0, err
	}
	if len(devices) == 0 {
		return 0, &actions.Problem{Field: "test", Message: "No devices have notifications on yet. Turn them on for this device first."}
	}

	sent := 0
	failures := []string{}
	for _, device := range devices {
		err := pushTo(ctx, device, Push{
			Title: "Notifications work", Body: "This is how Rackhand will tell you when something in the lab needs a look.",
			Path: "/notifications", Tag: "test",
		})
		if err != nil {
			failures = append(failures, device.Name+": "+err.Error())
			continue
		}
		sent++
	}
	if sent == 0 {
		return 0, &actions.Problem{Field: "test", Message: "The test didn't reach any device. " + strings.Join(failures, " ")}
	}

	return sent, nil
}

// Open is every problem already sent that hasn't cleared yet.
func Open(ctx context.Context) ([]Problem, error) {
	return model.Query[Problem]().OrderBy("started_at").Get(ctx)
}

// subject tells push services who runs this Rackhand: its https address, or the project's page
// when it has none.
func subject(ctx context.Context) string {
	if address := strings.TrimSuffix(config.From(ctx).App.URL, "/"); strings.HasPrefix(address, "https://") {
		return address
	}

	return "https://github.com/Hudsonville-Digital-Foundry/rackhand"
}

func keyOf(module, title string) string {
	sum := sha256.Sum256([]byte(module + "\x00" + title))

	return hex.EncodeToString(sum[:16])
}

// topicOf turns a tag into a Topic header, which allows only 32 URL-safe characters.
func topicOf(tag string) string {
	if tag == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(tag))

	return hex.EncodeToString(sum[:16])
}

func hrefOf(p Problem) string {
	if p.Href != nil && strings.HasPrefix(*p.Href, "/") && !strings.HasPrefix(*p.Href, "//") {
		return *p.Href
	}

	return "/"
}

func titles(problems []Problem) string {
	names := []string{}
	for _, p := range problems {
		names = append(names, p.Title)
	}

	return strings.Join(names, " · ")
}

func anyCritical(problems []Problem) bool {
	for _, p := range problems {
		if p.Level == "critical" {
			return true
		}
	}

	return false
}

func containsKey(problems []Problem, key string) bool {
	for _, p := range problems {
		if p.Key == key {
			return true
		}
	}

	return false
}

func moduleName(ctx context.Context, id string) string {
	for _, module := range core.RegistryFrom(ctx).Modules() {
		if module.Manifest().ID == id {
			return module.Manifest().Name
		}
	}

	return id
}

func blankNil(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}

	return &value
}

func oneLine(text string) string {
	return strings.Join(strings.Fields(text), " ")
}
