// Package tests builds a Rackhand application for feature tests, with helpers for the lab most
// tests start from.
package tests

import (
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"rackhand/actions"
	"rackhand/bootstrap"
	"rackhand/models"
)

var testEnv = map[string]string{
	"APP_NAME":             "Rackhand",
	"APP_ENV":              "testing",
	"APP_DEBUG":            "true",
	"BCRYPT_ROUNDS":        "4",
	"BROADCAST_CONNECTION": "discard",
	"CACHE_STORE":          "memory",
	"FEATURE_STORE":        "memory",
	"INERTIA_SSR":          "false",
	"MAIL_MAILER":          "log",
	"OTEL_SDK_DISABLED":    "true",
	"QUEUE_CONNECTION":     "sync",
	"SESSION_DRIVER":       "memory",
	"WORKFLOW_STORE":       "memory",
}

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	return laraveltest.New(t, bootstrap.Options(), append([]laraveltest.Option{laraveltest.Env(testEnv), laraveltest.RefreshDatabase}, with...)...)
}

// NewOnFile is an application on its own SQLite file, migrated, with no test transaction around
// it, for code that can't run inside one (such as VACUUM).
func NewOnFile(t testing.TB, path string) *laraveltest.Client {
	env := map[string]string{"DATABASE_URL": "sqlite:" + path}
	c := laraveltest.New(t, bootstrap.Options(), laraveltest.Env(testEnv), laraveltest.Env(env))
	c.Command("migrate --force").AssertSuccessful()

	return c
}

// Page checks a response is the Inertia page component. Module pages live outside
// resources/js/pages, where AssertInertia looks for the file, so it checks the component name only.
func Page(res *webtest.Response, component string) *webtest.Response {
	bare := *res
	bare.Request = nil
	bare.AssertInertia(component)

	return res
}

// Lab is a lab with one login and one site, Home. It returns the person who signs in.
func Lab(t testing.TB, c *laraveltest.Client) *models.User {
	t.Helper()

	user, err := actions.SetUp(c.Context(), actions.Setup{Name: "Sam Rivera", Email: "sam@rackhand.test", Password: "password1234", Site: "Home"})
	if err != nil {
		t.Fatal(err)
	}

	return &user
}

// Site is the lab's first site.
func Site(t testing.TB, c *laraveltest.Client) models.Site {
	t.Helper()

	sites, err := actions.Sites(c.Context())
	if err != nil || len(sites) == 0 {
		t.Fatal("no site", err)
	}

	return sites[0]
}

// All returns every row of T, oldest first.
func All[T any](t testing.TB, c *laraveltest.Client) []T {
	t.Helper()

	rows, err := model.Query[T]().OrderBy("id").Get(c.Context())
	if err != nil {
		t.Fatal(err)
	}

	return rows
}
