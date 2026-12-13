package actions

import (
	"context"
	"encoding/json/v2"
	"log/slog"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"

	"rackhand/models"
)

type viaKey struct{}

// Via marks the changes made with ctx as made through something other than the app, such as
// "mcp" for a tool an MCP client called.
func Via(ctx context.Context, via string) context.Context {
	return context.WithValue(ctx, viaKey{}, via)
}

// Audit records a change: who made it, how, what it did, and to what. Details are any facts worth
// keeping, such as the values a device moved between. The change already happened, so a failure
// to record it is only logged.
func Audit(ctx context.Context, action, subject string, details map[string]any) {
	event := models.AuditEvent{Via: "web", Action: action, Subject: subject, CreatedAt: date.Now(ctx)}
	if via, ok := ctx.Value(viaKey{}).(string); ok {
		event.Via = via
	}
	event.UserName = "Rackhand"
	if auth.ID(ctx) != "" {
		if user := models.CurrentUser(ctx); user != nil {
			event.UserID, event.UserName = &user.ID, user.Name
		}
	}
	if len(details) > 0 {
		if encoded, err := json.Marshal(details); err == nil {
			text := string(encoded)
			event.Details = &text
		}
	}
	if err := model.Create(ctx, &event); err != nil {
		slog.WarnContext(ctx, "audit: couldn't record a change", "action", action, "error", err)
	}
}

// AuditLog is the most recent changes, newest first.
func AuditLog(ctx context.Context, limit int) ([]models.AuditEvent, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}

	return model.Query[models.AuditEvent]().OrderByDesc("id").Limit(limit).Get(ctx)
}
