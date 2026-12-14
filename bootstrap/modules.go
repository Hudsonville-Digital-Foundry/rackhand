package bootstrap

import (
	laravel "go.laravel.com"

	"rackhand/core"
	"rackhand/modules/alerts"
	"rackhand/modules/backups"
	"rackhand/modules/checks"
	"rackhand/modules/kubernetes"
	"rackhand/modules/notifications"
	"rackhand/modules/proxmox"
	"rackhand/modules/truenas"
	"rackhand/modules/unifi"
)

// modules are the modules this build of Rackhand ships with, in the order the Modules page lists
// them. To add one, import its package and add it here; docs/modules.md has the rest.
func modules() []laravel.Package {
	return core.Install(
		checks.New(),
		proxmox.New(),
		truenas.New(),
		unifi.New(),
		kubernetes.New(),
		backups.New(),
		alerts.New(),
		notifications.New(),
	)
}
