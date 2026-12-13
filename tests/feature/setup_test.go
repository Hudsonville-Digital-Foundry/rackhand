package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"rackhand/tests"
)

func TestTheFirstVisitGoesStraightToSetup(t *testing.T) {
	c := tests.New(t)

	c.Get("/login").AssertRedirect("/start")
	tests.Page(c.Get("/start"), "Setup/Start")
}

func TestSetupCreatesTheFirstLoginAndSite(t *testing.T) {
	c := tests.New(t)

	c.PostJSON("/start", map[string]any{"name": "Sam Rivera", "email": "Sam@Lab.test", "password": "short", "site": "Basement"}).AssertInvalid("password")
	c.PostJSON("/start", map[string]any{"name": "Sam Rivera", "email": "Sam@Lab.test", "password": "a-long-password", "site": "Basement"}).AssertRedirect("/")
	c.AssertDatabaseHas("users", db.Values{"email": "sam@lab.test"})
	c.AssertDatabaseHas("sites", db.Values{"name": "Basement"})
}

func TestSetupClosesOnceSomeoneCanSignIn(t *testing.T) {
	c := tests.New(t)
	tests.Lab(t, c)

	c.Get("/start").AssertRedirect("/login")
	c.PostJSON("/start", map[string]any{"name": "Pat", "email": "pat@lab.test", "password": "a-long-password"}).AssertRedirect("/login")
	c.AssertDatabaseMissing("users", db.Values{"email": "pat@lab.test"})
	tests.Page(c.Get("/login"), "Auth/Login")
}
