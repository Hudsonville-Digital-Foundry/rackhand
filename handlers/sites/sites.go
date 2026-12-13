// Package sites adds, changes, and removes the places the lab lives.
package sites

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"rackhand/actions"
	"rackhand/handlers/problems"
)

type Form struct {
	Name     string  `json:"name"`
	Location *string `json:"location"`
	Notes    *string `json:"notes"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Location, rule.Max(255)),
		rule.Field(&f.Notes, rule.Max(5000)),
	)
}

func (f Form) Details() actions.SiteDetails {
	return actions.SiteDetails{Name: f.Name, Location: f.Location, Notes: f.Notes}
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	site, err := actions.CreateSite(r, form.Details())
	if err != nil {
		return problems.Response(err)
	}
	r.Session().Put("current_site", site.ID)

	return web.Back().With("status", "Added "+site.Name+".")
}

func Update(r *web.Request) *web.Response {
	site, response := problems.Find(r, "site", actions.FindSite)
	if response != nil {
		return response
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := actions.UpdateSite(r, site, form.Details()); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Saved "+form.Name+".")
}

func Destroy(r *web.Request) *web.Response {
	site, response := problems.Find(r, "site", actions.FindSite)
	if response != nil {
		return response
	}
	if err := actions.DeleteSite(r, site); err != nil {
		return problems.Response(err)
	}
	r.Session().Forget("current_site")

	return web.Redirect("/racks").With("status", "Removed "+site.Name+".")
}
