// Package services holds Rackhand's own settings, read from the environment.
package services

import (
	"context"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	// OIDC is single sign-on through an OpenID Connect provider such as Pocket ID. It's off unless
	// an issuer and client ID are set.
	OIDC OIDC

	// ThemeCSS is a stylesheet file laid over the built-in theme, such as one mounted from a
	// Kubernetes ConfigMap, so a lab's look can live in its own repository.
	ThemeCSS string
	// ThemeAssets is a folder served at /theme/assets/, for a theme's images and fonts.
	ThemeAssets string
}

type OIDC struct {
	// Name is what the sign-in button calls the provider.
	Name         string
	Issuer       string
	ClientID     string
	ClientSecret string
}

func (o OIDC) Enabled() bool {
	return o.Issuer != "" && o.ClientID != ""
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		OIDC: OIDC{
			Name:         env.String("RACKHAND_OIDC_NAME", "single sign-on"),
			Issuer:       strings.TrimSuffix(env.String("RACKHAND_OIDC_ISSUER", ""), "/"),
			ClientID:     env.String("RACKHAND_OIDC_CLIENT_ID", ""),
			ClientSecret: env.String("RACKHAND_OIDC_CLIENT_SECRET", ""),
		},
		ThemeCSS:    env.String("RACKHAND_THEME_CSS", ""),
		ThemeAssets: env.String("RACKHAND_THEME_ASSETS", ""),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
