package backups

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"rackhand/handlers/problems"
	"rackhand/live"
)

// Index is every backup job. When the cluster can't be reached the page says why.
func Index(r *web.Request) *web.Response {
	list, err := Load(r)
	problem := ""
	if err != nil {
		problem = err.Error()
	}

	return inertia.Render("Backups/Index", live.Page(inertia.Props{"list": list, "problem": problem}))
}

type RunForm struct {
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
}

func (f *RunForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Namespace, rule.Required, rule.Max(253)),
		rule.Field(&f.Name, rule.Required, rule.Max(253)),
	)
}

// RunStore starts a backup now.
func RunStore(r *web.Request) *web.Response {
	form, err := r.Validate[RunForm]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := Run(r, form.Namespace, form.Name); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Backup "+form.Name+" started.")
}
