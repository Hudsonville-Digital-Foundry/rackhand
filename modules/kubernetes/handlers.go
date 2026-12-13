package kubernetes

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"rackhand/handlers/problems"
	"rackhand/live"
)

// Index is the cluster: nodes, Flux, and workloads. When the API can't be reached the page says why.
func Index(r *web.Request) *web.Response {
	cluster, err := Load(r)
	problem := ""
	if err != nil {
		problem = err.Error()
	}

	return inertia.Render("Kubernetes/Index", live.Page(inertia.Props{"cluster": cluster, "problem": problem}))
}

// ObjectForm names one object: its kind, namespace and name.
type ObjectForm struct {
	Kind      string `json:"kind"`
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
}

func (f *ObjectForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.Max(40)),
		rule.Field(&f.Namespace, rule.Required, rule.Max(253)),
		rule.Field(&f.Name, rule.Required, rule.Max(253)),
	)
}

// RestartStore rolls a workload's pods.
func RestartStore(r *web.Request) *web.Response {
	form, err := r.Validate[ObjectForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := Restart(r, form.Kind, form.Namespace, form.Name); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Restarting "+form.Name+". New pods replace the old ones one at a time.")
}

// ReconcileStore asks Flux to apply something now.
func ReconcileStore(r *web.Request) *web.Response {
	form, err := r.Validate[ObjectForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := Reconcile(r, form.Kind, form.Namespace, form.Name); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Flux is reconciling "+form.Name+".")
}
