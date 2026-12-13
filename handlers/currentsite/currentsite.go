// Package currentsite remembers which site the person is looking at, so the racks, devices, and
// cables pages show one site at a time.
package currentsite

import (
	"context"
	"errors"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"rackhand/actions"
	"rackhand/handlers/problems"
	"rackhand/models"
)

const key = "current_site"

// Of returns the site the person picked, or the first site.
func Of(r *web.Request) (models.Site, error) {
	if id, _ := r.Session().Value[int64](key); id != 0 {
		site, err := actions.FindSite(r, id)
		if !errors.Is(err, actions.ErrNotFound) {
			return site, err
		}
	}

	return first(r)
}

func first(ctx context.Context) (models.Site, error) {
	sites, err := actions.Sites(ctx)
	if err != nil || len(sites) == 0 {
		return models.Site{}, err
	}

	return sites[0], nil
}

type Form struct {
	SiteID int64 `json:"site_id"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.SiteID, rule.Required))
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	site, err := actions.FindSite(r, form.SiteID)
	if err != nil {
		return problems.Response(err)
	}
	r.Session().Put(key, site.ID)

	return web.Back()
}
