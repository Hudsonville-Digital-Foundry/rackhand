package truenas

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"rackhand/handlers/problems"
	"rackhand/live"
)

// Index is the NAS: pools, snapshot tasks, replication, and alerts. When TrueNAS can't be reached
// the page says why instead of failing.
func Index(r *web.Request) *web.Response {
	nas, err := Load(r)
	problem := ""
	if err != nil {
		problem = err.Error()
	}

	return inertia.Render("TrueNAS/Index", live.Page(inertia.Props{"nas": nas, "problem": problem}))
}

type ScrubForm struct {
	Pool string `json:"pool"`
}

func (f *ScrubForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Pool, rule.Required, rule.Max(200)))
}

// ScrubStore starts a scrub of a pool.
func ScrubStore(r *web.Request) *web.Response {
	form, err := r.Validate[ScrubForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := Scrub(r, form.Pool); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Scrub of "+form.Pool+" started. It can take hours on a big pool.")
}

type ReplicationForm struct {
	Replication int64 `json:"replication"`
}

func (f *ReplicationForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Replication, rule.Required))
}

// ReplicationStore runs a replication task now.
func ReplicationStore(r *web.Request) *web.Response {
	form, err := r.Validate[ReplicationForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := Replicate(r, form.Replication); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Replication started.")
}
