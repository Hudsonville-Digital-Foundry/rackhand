package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"rackhand/live"
	"rackhand/tests"
)

const labListener = `{"channel":{"name":"lab","type":"private"},"events":["LabChanged"]}`

func TestPagesFollowTheLab(t *testing.T) {
	c := tests.New(t)
	user := tests.Lab(t, c)

	for _, path := range []string{"/", "/racks", "/devices", "/cables", "/services", "/modules", "/settings", "/audit"} {
		c.ActingAs(user).Get(path).AssertOK().AssertSee(labListener)
	}
}

func TestAChangeTellsTheOthersWhoMadeIt(t *testing.T) {
	c := tests.New(t)
	user := tests.Lab(t, c)
	site := tests.Site(t, c)

	c.ActingAs(user).From("/racks").PostJSON("/racks", map[string]any{"site_id": site.ID, "name": "Main", "units": 42, "width": "19"}).AssertRedirect("/racks")
	c.AssertDatabaseHas("live_events", db.Values{"channel": "private-lab", "event": "LabChanged", "by_user_id": user.ID, "by_name": "Sam", "note": "added the rack Main"})

	changes, err := live.Since(c.Context(), []string{"private-lab"}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if last := changes[len(changes)-1]; last.Note != "added the rack Main" {
		t.Fatalf("last change = %+v", last)
	}
}

func TestOldChangesArePruned(t *testing.T) {
	c := tests.New(t)
	old := date.Now(c.Context()).Add(-2 * time.Hour)
	if err := db.Table("live_events").Insert(c.Context(), db.Values{"channel": "private-lab", "event": "LabChanged", "created_at": old}); err != nil {
		t.Fatal(err)
	}
	if err := live.Prune(c.Context()); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseCount("live_events", 0)
}
