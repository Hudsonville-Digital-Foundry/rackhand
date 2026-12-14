package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"rackhand/core"
	"rackhand/tests"
)

func TestModulesConfigureFromTheCommandLine(t *testing.T) {
	c := tests.New(t)
	tests.Lab(t, c)

	c.CommandArgs([]string{"modules:list"}).AssertSuccessful().AssertOutputContains("checks")

	c.CommandArgs([]string{"modules:configure", "checks", "interval=120"}).AssertSuccessful().AssertErrorOutputContains("is on")
	if !core.Enabled(c.Context(), "checks") {
		t.Fatal("checks should be on")
	}
	c.AssertDatabaseHas("audit_events", db.Values{"action": "module.updated", "via": "console"})

	c.CommandArgs([]string{"modules:configure", "checks", "colour=blue"}).AssertFailed().AssertErrorOutputContains(`no setting "colour"`)
	c.CommandArgs([]string{"modules:configure", "nope"}).AssertFailed().AssertErrorOutputContains(`no module "nope"`)
	c.CommandArgs([]string{"modules:configure", "alerts"}).AssertFailed().AssertErrorOutputContains("url")

	c.CommandArgs([]string{"modules:configure", "--off", "checks"}).AssertSuccessful().AssertErrorOutputContains("is off")
	if core.Enabled(c.Context(), "checks") {
		t.Fatal("checks should be off")
	}
}
