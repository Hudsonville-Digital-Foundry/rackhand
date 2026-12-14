package core

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"rackhand/actions"
	"rackhand/live"
	"rackhand/models"
)

func state(ctx context.Context, id string) (models.ModuleState, error) {
	s, err := model.Query[models.ModuleState]().WhereEq("module", id).First(ctx)
	if db.IsNotFound(err) {
		return models.ModuleState{Module: id}, nil
	}

	return s, err
}

// Enabled says whether a module is on. A module starts off, until someone connects it.
func Enabled(ctx context.Context, id string) bool {
	s, err := state(ctx, id)

	return err == nil && s.Enabled
}

// SettingsOf returns a module's saved settings, with its secrets decrypted, for the module's own
// code to connect with.
func SettingsOf(ctx context.Context, id string) (Settings, error) {
	s, err := state(ctx, id)
	if err != nil || s.Settings == nil {
		return Settings{}, err
	}

	return Settings(s.Settings.Value), nil
}

// Status is a module as the Modules page shows it: what it is, whether it's on, and its settings
// with every secret left out, reporting only whether one is saved.
type Status struct {
	Manifest
	Enabled bool              `json:"enabled"`
	Fields  []Field           `json:"fields"`
	Values  map[string]string `json:"values"`
	Saved   map[string]bool   `json:"saved"`
	// Href is the module's own page, if it has one.
	Href string `json:"href,omitempty"`
}

func Statuses(ctx context.Context) ([]Status, error) {
	statuses := []Status{}
	for _, module := range RegistryFrom(ctx).Modules() {
		s, err := state(ctx, module.Manifest().ID)
		if err != nil {
			return nil, err
		}
		status := Status{Manifest: module.Manifest(), Enabled: s.Enabled, Fields: module.Fields(), Values: map[string]string{}, Saved: map[string]bool{}}
		if status.Fields == nil {
			status.Fields = []Field{}
		}
		if nav := module.Navigation(); len(nav) > 0 {
			status.Href = nav[0].Href
		}
		if s.Settings != nil {
			for _, field := range status.Fields {
				value := s.Settings.Value[field.Key]
				status.Saved[field.Key] = value != ""
				if !field.Secret {
					status.Values[field.Key] = value
				}
			}
		}
		statuses = append(statuses, status)
	}

	return statuses, nil
}

// Configure saves a module's settings and turns it on or off. A secret left blank keeps the one
// saved. Turning a module on tests its settings first, so a typo in an address shows up here
// rather than as a broken page later.
func Configure(ctx context.Context, module Module, enabled bool, values map[string]string) error {
	id := module.Manifest().ID
	s, err := state(ctx, id)
	if err != nil {
		return err
	}

	settings := Settings{}
	if s.Settings != nil {
		for key, value := range s.Settings.Value {
			settings[key] = value
		}
	}
	for _, field := range module.Fields() {
		value, given := values[field.Key]
		value = strings.TrimSpace(value)
		if field.Secret && value == "" {
			continue
		}
		if given {
			settings[field.Key] = value
		}
	}
	if enabled {
		for _, field := range module.Fields() {
			if field.Required && settings[field.Key] == "" {
				return &actions.Problem{Field: "settings." + field.Key, Message: field.Label + " is needed to turn it on."}
			}
		}
		if err := module.Test(ctx, settings); err != nil {
			var problem *actions.Problem
			if errors.As(err, &problem) && problem.Field != "" {
				return &actions.Problem{Field: "settings." + problem.Field, Message: problem.Message}
			}
			return &actions.Problem{Field: "settings", Message: "Rackhand couldn't connect: " + err.Error()}
		}
	}

	encrypted := crypt.NewEncrypted(map[string]string(settings))
	s.Enabled, s.Settings = enabled, &encrypted
	if s.ID == 0 {
		err = model.Create(ctx, &s)
	} else {
		err = model.Save(ctx, &s)
	}
	if err != nil {
		return err
	}

	verb := "turned off"
	if enabled {
		verb = "turned on"
	}
	actions.Audit(ctx, "module.updated", module.Manifest().Name, map[string]any{"enabled": enabled})
	live.Changed(ctx, fmt.Sprintf("%s %s", verb, module.Manifest().Name))

	return nil
}

// RequireEnabled answers 404 for a module's pages while the module is off.
func RequireEnabled(id string) web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		if !Enabled(r, id) {
			return web.Abort(http.StatusNotFound)
		}

		return next(r)
	})
}
