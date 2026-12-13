// Package liveupdates streams what an open page follows, as server-sent events, for the Inertia
// live transport in resources/js/lib/live.ts.
package liveupdates

import (
	"slices"
	"strconv"
	"time"

	"go.laravel.com/broadcast"
	"go.laravel.com/web"

	"rackhand/live"
	"rackhand/models"
)

const (
	// checkEvery is how often a stream looks for changes and for who's here.
	checkEvery = time.Second
	// streamFor is how long one stream stays open before the page opens a fresh one, so proxies
	// and server timeouts never cut one off part way.
	streamFor = 5 * time.Minute
)

// Show streams the changes on the channels the page asked for that the person may follow. A page
// resumes after the last one it saw with ?after= or the Last-Event-ID header, so a dropped stream
// misses nothing.
func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	channels := allowed(user, r.URL.Query()["channel"])

	after, err := resumeFrom(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.StreamEvents(func(send func(web.Event) error) error {
		ticker := time.NewTicker(checkEvery)
		defer ticker.Stop()
		deadline := time.After(streamFor)

		for {
			select {
			case <-r.Done():
				return nil
			case <-deadline:
				return nil
			case <-ticker.C:
			}

			broadcasts, err := live.Since(r, channels, after)
			if err != nil {
				return err
			}
			for _, b := range broadcasts {
				after = b.ID
				if err := send(web.Event{Name: "live", ID: strconv.FormatInt(b.ID, 10), Data: b}); err != nil {
					return err
				}
			}
		}
	})
}

// allowed keeps the asked-for channels this person may follow.
func allowed(user *models.User, asked []string) []string {
	mine := []string{}
	for _, channel := range live.Channels(user) {
		mine = append(mine, channel.String())
	}

	channels := []string{}
	for _, name := range asked {
		var channel broadcast.Channel
		if err := channel.UnmarshalText([]byte(name)); err == nil && slices.Contains(mine, channel.String()) {
			channels = append(channels, channel.String())
		}
	}

	return channels
}

// resumeFrom is the change the page saw last, or live.Start for a page that just loaded.
func resumeFrom(r *web.Request) (int64, error) {
	for _, given := range []string{r.Header.Get("Last-Event-ID"), r.URL.Query().Get("after")} {
		if id, err := strconv.ParseInt(given, 10, 64); err == nil && id > 0 {
			return id, nil
		}
	}

	return live.Start(r)
}
