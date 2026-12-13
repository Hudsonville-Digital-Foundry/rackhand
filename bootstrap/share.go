package bootstrap

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"rackhand/actions"
	"rackhand/core"
	"rackhand/handlers/currentsite"
	"rackhand/models"
)

type sharedUser struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func share(r *web.Request) (inertia.Props, error) {
	theme, err := actions.LoadTheme(r)
	if err != nil {
		return nil, err
	}
	props := inertia.Props{
		"name":      theme.Title,
		"auth.user": nil,
		"status":    r.Session().Get("status"),
	}

	if user := models.CurrentUser(r); user != nil {
		props["auth.user"] = sharedUser{ID: user.ID, Name: user.Name, Email: user.Email}

		sites, err := actions.Sites(r)
		if err != nil {
			return nil, err
		}
		current, err := currentsite.Of(r)
		if err != nil && !errors.Is(err, actions.ErrNotFound) {
			return nil, err
		}
		props["sites"] = sites
		props["current_site"] = current.ID

		navigation := []core.NavItem{}
		for _, module := range core.RegistryFrom(r).Modules() {
			if core.Enabled(r, module.Manifest().ID) {
				navigation = append(navigation, module.Navigation()...)
			}
		}
		props["module_navigation"] = navigation
	}

	return props, nil
}
