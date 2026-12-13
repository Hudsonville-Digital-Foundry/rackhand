// Package servicechecks checks every service right away, rather than waiting for the next round.
package servicechecks

import (
	"go.laravel.com/web"

	"rackhand/modules/checks"
)

func Store(r *web.Request) *web.Response {
	if err := checks.RunAll(r); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "Checked every service.")
}
