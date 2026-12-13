// Package serviceimports brings services over from a Homepage services.yaml.
package serviceimports

import (
	"fmt"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"rackhand/actions"
	"rackhand/handlers/problems"
)

type Form struct {
	YAML string `json:"yaml"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.YAML, rule.Required, rule.Max(500_000)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	result, err := actions.ImportHomepage(r, form.YAML)
	if err != nil {
		return problems.Response(err)
	}

	status := fmt.Sprintf("Added %d services.", len(result.Added))
	if len(result.Skipped) > 0 {
		status += fmt.Sprintf(" Skipped %d already on Home.", len(result.Skipped))
	}

	return web.Back().With("status", status)
}
