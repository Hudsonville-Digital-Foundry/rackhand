package core

import (
	"context"
	"sync"

	"rackhand/models"
)

// Fact is something a module knows about one service on Home, such as the pods that serve it and
// the nodes they run on.
type Fact struct {
	Module string `json:"module"`
	// Level is "ok", "warning", or "critical".
	Level string `json:"level"`
	Text  string `json:"text"`
	// Href is the module page that shows more.
	Href string `json:"href,omitempty"`
	// DeviceIDs are the rack plan devices the service runs on, when the module can tell.
	DeviceIDs []int64 `json:"device_ids,omitempty"`
}

// FactFinder is a module that can say something about services, keyed by service ID. It leaves
// out services it knows nothing about.
type FactFinder interface {
	ServiceFacts(ctx context.Context, services []models.Service) map[int64][]Fact
}

// ServiceFacts gathers what every module that's on knows about these services, in install order.
// A module that is slow or can't reach its system adds nothing, so Home still loads.
func ServiceFacts(ctx context.Context, services []models.Service) map[int64][]Fact {
	modules := RegistryFrom(ctx).Modules()
	found := make([]map[int64][]Fact, len(modules))
	var wg sync.WaitGroup
	for i, module := range modules {
		finder, ok := module.(FactFinder)
		if !ok || !Enabled(ctx, module.Manifest().ID) {
			continue
		}
		wg.Go(func() {
			ctx, cancel := context.WithTimeout(ctx, noticeWait)
			defer cancel()
			found[i] = finder.ServiceFacts(ctx, services)
		})
	}
	wg.Wait()

	all := map[int64][]Fact{}
	for _, facts := range found {
		for id, list := range facts {
			all[id] = append(all[id], list...)
		}
	}

	return all
}
