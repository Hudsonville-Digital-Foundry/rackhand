package alerts

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"rackhand/handlers/problems"
	"rackhand/live"
)

// Index is everything firing. When Alertmanager can't be reached the page says why.
func Index(r *web.Request) *web.Response {
	firing, err := Firing(r)
	problem := ""
	if err != nil {
		problem = err.Error()
		firing = []Alert{}
	}

	return inertia.Render("Alerts/Index", live.Page(inertia.Props{"alerts": firing, "problem": problem}))
}

type SilenceForm struct {
	Fingerprint string `json:"fingerprint"`
	Duration    string `json:"duration"`
	Comment     string `json:"comment"`
}

func (f *SilenceForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Fingerprint, rule.Required),
		rule.Field(&f.Duration, rule.Required, rule.In("1h", "4h", "1d", "1w")),
		rule.Field(&f.Comment, rule.Max(500)),
	)
}

// SilenceStore silences one alert.
func SilenceStore(r *web.Request) *web.Response {
	form, err := r.Validate[SilenceForm]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := Silence(r, form.Fingerprint, form.Duration, form.Comment); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Silenced for "+form.Duration+".")
}
