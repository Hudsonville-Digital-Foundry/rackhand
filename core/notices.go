package core

import (
	"context"
	"sync"
	"time"
)

// Notice is something a module puts on Home, such as a firing alert or a node that's offline.
type Notice struct {
	Module string `json:"module"`
	// Level is "critical", "warning", or "info".
	Level  string `json:"level"`
	Title  string `json:"title"`
	Detail string `json:"detail,omitempty"`
	// Href is the module page that explains it.
	Href string `json:"href,omitempty"`
}

// Noticer is a module with notices for Home.
type Noticer interface {
	Notices(ctx context.Context) []Notice
}

// noticeWait bounds how long Home waits on a module, so one slow system doesn't hold up the page.
const noticeWait = 4 * time.Second

// Notices gathers the notices of every module that's on, in install order.
func Notices(ctx context.Context) []Notice {
	modules := RegistryFrom(ctx).Modules()
	found := make([][]Notice, len(modules))
	var wg sync.WaitGroup
	for i, module := range modules {
		noticer, ok := module.(Noticer)
		if !ok || !Enabled(ctx, module.Manifest().ID) {
			continue
		}
		wg.Go(func() {
			ctx, cancel := context.WithTimeout(ctx, noticeWait)
			defer cancel()
			found[i] = noticer.Notices(ctx)
		})
	}
	wg.Wait()

	all := []Notice{}
	for _, notices := range found {
		all = append(all, notices...)
	}

	return all
}
