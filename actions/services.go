package actions

import (
	"context"
	"net/url"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"rackhand/live"
	"rackhand/models"
)

// ServiceDetails are what a person sets on a service. Position orders tiles within the lab, and is
// put last when left out.
type ServiceDetails struct {
	Name         string
	Group        string
	URL          *string
	Icon         *string
	Description  *string
	DeviceID     *int64
	Position     *int
	CheckEnabled bool
}

func ServiceDetailsOf(s models.Service) ServiceDetails {
	position := s.Position

	return ServiceDetails{
		Name: s.Name, Group: s.GroupName, URL: s.URL, Icon: s.Icon, Description: s.Description, DeviceID: s.DeviceID,
		Position: &position, CheckEnabled: s.CheckEnabled,
	}
}

func (d ServiceDetails) apply(ctx context.Context, s *models.Service) error {
	if strings.TrimSpace(d.Name) == "" {
		return &Problem{"name", "Give the service a name."}
	}
	if strings.TrimSpace(d.Group) == "" {
		return &Problem{"group", "Choose a group for it, such as Infrastructure or Media."}
	}
	if link := blankNil(d.URL); link != nil {
		parsed, err := url.Parse(*link)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return &Problem{"url", "Use a full http:// or https:// address."}
		}
	}
	if d.DeviceID != nil {
		if _, err := FindDevice(ctx, *d.DeviceID); err != nil {
			return &Problem{"device_id", "That device doesn't exist."}
		}
	}
	if d.Position == nil {
		last, err := db.Table("services").OrderByDesc("position").Limit(1).Pluck[int](ctx, "position")
		if err != nil {
			return err
		}
		next := 1
		if len(last) > 0 {
			next = last[0] + 1
		}
		if s.ID != 0 {
			next = s.Position
		}
		d.Position = &next
	}

	urlChanged := text(s.URL) != text(blankNil(d.URL))
	s.Name, s.GroupName, s.URL, s.Icon, s.Description = strings.TrimSpace(d.Name), strings.TrimSpace(d.Group), blankNil(d.URL), blankNil(d.Icon), blankNil(d.Description)
	s.DeviceID, s.Position, s.CheckEnabled = d.DeviceID, *d.Position, d.CheckEnabled
	if urlChanged || !s.CheckEnabled || s.URL == nil {
		s.Status, s.StatusCode, s.LatencyMS, s.CheckedAt = "unknown", nil, nil, nil
	}

	return nil
}

func CreateService(ctx context.Context, d ServiceDetails) (models.Service, error) {
	service := models.Service{Status: "unknown"}
	if err := d.apply(ctx, &service); err != nil {
		return service, err
	}
	if err := model.Create(ctx, &service); err != nil {
		return service, err
	}
	Audit(ctx, "service.created", service.Name, nil)
	live.Changed(ctx, "added "+service.Name)

	return service, nil
}

func UpdateService(ctx context.Context, service models.Service, d ServiceDetails) (models.Service, error) {
	if err := d.apply(ctx, &service); err != nil {
		return service, err
	}
	if err := model.Save(ctx, &service); err != nil {
		return service, err
	}
	Audit(ctx, "service.updated", service.Name, nil)
	live.Changed(ctx, "updated "+service.Name)

	return service, nil
}

func DeleteService(ctx context.Context, service models.Service) error {
	if err := model.Delete(ctx, &service); err != nil {
		return err
	}
	Audit(ctx, "service.deleted", service.Name, nil)
	live.Changed(ctx, "removed "+service.Name)

	return nil
}

func FindService(ctx context.Context, id int64) (models.Service, error) {
	return found(model.Query[models.Service]().WhereEq("id", id).First(ctx))
}

func Services(ctx context.Context) ([]models.Service, error) {
	return model.Query[models.Service]().OrderBy("position").OrderBy("id").Get(ctx)
}

// RecordCheck saves what a status check found. Pages only hear about it when the status changed,
// so a lab where everything stays up doesn't reload every page on each round of checks.
func RecordCheck(ctx context.Context, service models.Service, status string, code, latency *int) error {
	changed := service.Status != status
	_, err := db.Table("services").WhereEq("id", service.ID).Update(ctx, db.Values{
		"status": status, "status_code": code, "latency_ms": latency, "checked_at": date.Now(ctx),
	})
	if err == nil && changed && service.Status != "unknown" {
		live.Changed(ctx, service.Name+" is "+status)
	} else if err == nil && changed {
		live.Changed(ctx, "")
	}

	return err
}

func text(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}
