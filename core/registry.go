package core

import (
	"context"
	"slices"

	laravel "go.laravel.com"
)

// Registry is the installed modules, in install order.
type Registry struct {
	modules []Module
}

// Install returns the packages for modules, led by the registry that lists them, for
// bootstrap.Options' Packages.
func Install(modules ...Module) []laravel.Package {
	registry := &Registry{modules: modules}
	packages := []laravel.Package{registry}
	for _, module := range modules {
		packages = append(packages, module)
	}

	return packages
}

func (r *Registry) Register(app *laravel.Registrar) error {
	app.Services(r)

	return nil
}

func (r *Registry) Modules() []Module {
	return r.modules
}

func (r *Registry) Find(id string) (Module, bool) {
	i := slices.IndexFunc(r.modules, func(m Module) bool { return m.Manifest().ID == id })
	if i < 0 {
		return nil, false
	}

	return r.modules[i], true
}

// RegistryFrom returns the registry of the application ctx carries.
func RegistryFrom(ctx context.Context) *Registry {
	return laravel.ServicesOf[*Registry](ctx)
}
