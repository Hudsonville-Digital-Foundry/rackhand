// Package setup is the first run: the first login and the name of the lab's first site.
package setup

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"rackhand/actions"
	"rackhand/handlers/problems"
)

// Fresh says nobody can sign in yet, so the first visit goes straight to setup. Setup closes once
// the first login exists; more people are added under Settings.
func Fresh(ctx context.Context) (bool, error) {
	count, err := db.Table("users").Count(ctx)

	return count == 0, err
}

type Form struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Site     string `json:"site"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), rule.Unique("users", "email")),
		rule.Field(&f.Password, rule.Required, rule.Min(12), rule.Max(200)),
		rule.Field(&f.Site, rule.Max(100)),
	)
}

func Create(r *web.Request) *web.Response {
	fresh, err := Fresh(r)
	if err != nil {
		return web.Fail(err)
	}
	if !fresh {
		return web.RedirectRoute("login")
	}

	return inertia.Render("Setup/Start", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	fresh, err := Fresh(r)
	if err != nil {
		return web.Fail(err)
	}
	if !fresh {
		return web.RedirectRoute("login")
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	user, err := actions.SetUp(r, actions.Setup{Name: form.Name, Email: form.Email, Password: form.Password, Site: form.Site})
	if err != nil {
		return problems.Response(err)
	}
	if err := auth.Login(r, &user, true); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("home").With("status", "You're set up. Add your services, or plan a rack.")
}
