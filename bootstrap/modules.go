package bootstrap

import (
	laravel "go.laravel.com"

	"rackhand/core"
	"rackhand/modules/checks"
)

// modules are the modules this build of Rackhand ships with, in the order the Modules page lists
// them. To add one, import its package and add it here; docs/modules.md has the rest.
func modules() []laravel.Package {
	return core.Install(
		checks.New(),
	)
}
