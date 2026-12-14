package kubernetes

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync"

	"rackhand/actions"
	"rackhand/core"
	"rackhand/kube"
	"rackhand/models"
)

// Backend is a Kubernetes Service that an ingress sends a host's traffic to.
type Backend struct {
	Namespace string
	Name      string
}

// Route is what serves one host name in the cluster: the Services behind it and their pods.
type Route struct {
	Host      string   `json:"host"`
	Workloads []string `json:"workloads"`
	Pods      int      `json:"pods"`
	Ready     int      `json:"ready"`
	Nodes     []string `json:"nodes"`
	DeviceIDs []int64  `json:"device_ids"`
	// External is where a Service with no pods forwards to, such as a host outside the cluster.
	External string `json:"external,omitempty"`
}

var (
	hostRule = regexp.MustCompile(`Host\(([^)]*)\)`)
	quoted   = regexp.MustCompile("[`\"]([^`\"]+)[`\"]")
)

// routeHosts reads the host names out of a Traefik rule such as Host(`a.lab`) || Host(`b.lab`).
func routeHosts(match string) []string {
	hosts := []string{}
	for _, rule := range hostRule.FindAllStringSubmatch(match, -1) {
		for _, q := range quoted.FindAllStringSubmatch(rule[1], -1) {
			hosts = append(hosts, strings.ToLower(q[1]))
		}
	}
	return hosts
}

type ingressRouteItem struct {
	Metadata kube.Meta `json:"metadata"`
	Spec     struct {
		Routes []struct {
			Match    string `json:"match"`
			Services []struct {
				Name      string `json:"name"`
				Namespace string `json:"namespace"`
				Kind      string `json:"kind"`
			} `json:"services"`
		} `json:"routes"`
	} `json:"spec"`
}

type ingressItem struct {
	Metadata kube.Meta `json:"metadata"`
	Spec     struct {
		Rules []struct {
			Host string `json:"host"`
			HTTP struct {
				Paths []struct {
					Backend struct {
						Service struct {
							Name string `json:"name"`
						} `json:"service"`
					} `json:"backend"`
				} `json:"paths"`
			} `json:"http"`
		} `json:"rules"`
	} `json:"spec"`
}

type serviceItem struct {
	Metadata kube.Meta `json:"metadata"`
	Spec     struct {
		Type         string            `json:"type"`
		Selector     map[string]string `json:"selector"`
		ExternalName string            `json:"externalName"`
	} `json:"spec"`
}

type podItem struct {
	Metadata kube.Meta `json:"metadata"`
	Spec     struct {
		NodeName string `json:"nodeName"`
	} `json:"spec"`
	Status struct {
		Phase      string           `json:"phase"`
		HostIP     string           `json:"hostIP"`
		Conditions []kube.Condition `json:"conditions"`
	} `json:"status"`
}

// ingressPaths are the ingress kinds Rackhand reads hosts from: Traefik's IngressRoute and the
// standard Ingress. A cluster without one of them just skips it.
var ingressPaths = []string{
	"/apis/traefik.io/v1alpha1/ingressroutes",
	"/apis/networking.k8s.io/v1/ingresses",
}

// Routes reads which Services serve each host name, and the pods behind them, keyed by host.
func Routes(ctx context.Context) (map[string]Route, error) {
	c, err := Client(ctx)
	if err != nil {
		return nil, err
	}

	var (
		mu       sync.Mutex
		wg       sync.WaitGroup
		firstErr error
		routes   kube.List[ingressRouteItem]
		ingress  kube.List[ingressItem]
		services kube.List[serviceItem]
		pods     kube.List[podItem]
	)
	fetch := func(path string, into any, optional bool) {
		wg.Go(func() {
			err := c.Get(ctx, path, into)
			if err == nil || (optional && err == kube.ErrNotFound) {
				return
			}
			mu.Lock()
			firstErr = err
			mu.Unlock()
		})
	}
	fetch(ingressPaths[0], &routes, true)
	fetch(ingressPaths[1], &ingress, true)
	fetch("/api/v1/services", &services, false)
	fetch("/api/v1/pods", &pods, false)
	wg.Wait()
	if firstErr != nil {
		return nil, firstErr
	}

	backends := map[string]map[Backend]bool{}
	add := func(host string, b Backend) {
		if host == "" || b.Name == "" {
			return
		}
		if backends[host] == nil {
			backends[host] = map[Backend]bool{}
		}
		backends[host][b] = true
	}
	for _, r := range routes.Items {
		for _, route := range r.Spec.Routes {
			for _, host := range routeHosts(route.Match) {
				for _, s := range route.Services {
					if s.Kind != "" && s.Kind != "Service" {
						continue
					}
					ns := cmp.Or(s.Namespace, r.Metadata.Namespace)
					add(host, Backend{ns, s.Name})
				}
			}
		}
	}
	for _, i := range ingress.Items {
		for _, rule := range i.Spec.Rules {
			for _, p := range rule.HTTP.Paths {
				add(strings.ToLower(rule.Host), Backend{i.Metadata.Namespace, p.Backend.Service.Name})
			}
		}
	}

	byService := map[Backend]serviceItem{}
	for _, s := range services.Items {
		byService[Backend{s.Metadata.Namespace, s.Metadata.Name}] = s
	}
	devices, err := actions.Devices(ctx, 0)
	if err != nil {
		return nil, err
	}

	found := map[string]Route{}
	for host, set := range backends {
		route := Route{Host: host, Workloads: []string{}, Nodes: []string{}, DeviceIDs: []int64{}}
		workloads, nodes, deviceIDs := map[string]bool{}, map[string]bool{}, map[int64]bool{}
		for b := range set {
			svc, ok := byService[b]
			if !ok {
				continue
			}
			if len(svc.Spec.Selector) == 0 {
				if svc.Spec.ExternalName != "" {
					route.External = svc.Spec.ExternalName
					if id, ok := deviceFor(devices, svc.Spec.ExternalName, svc.Spec.ExternalName); ok {
						deviceIDs[id] = true
					}
				}
				continue
			}
			for _, pod := range pods.Items {
				if pod.Metadata.Namespace != b.Namespace || !selects(svc.Spec.Selector, pod.Metadata.Labels) {
					continue
				}
				if pod.Status.Phase == "Succeeded" || pod.Status.Phase == "Failed" {
					continue
				}
				route.Pods++
				if cond, ok := kube.Find(pod.Status.Conditions, "Ready"); ok && cond.Status == "True" {
					route.Ready++
				}
				if w := owner(pod.Metadata); w != "" {
					workloads[b.Namespace+"/"+w] = true
				}
				if pod.Spec.NodeName != "" {
					nodes[pod.Spec.NodeName] = true
					if id, ok := deviceFor(devices, pod.Spec.NodeName, pod.Status.HostIP); ok {
						deviceIDs[id] = true
					}
				}
			}
		}
		route.Workloads = slices.Sorted(maps.Keys(workloads))
		route.Nodes = slices.Sorted(maps.Keys(nodes))
		route.DeviceIDs = slices.Sorted(maps.Keys(deviceIDs))
		found[host] = route
	}

	return found, nil
}

// ServiceFacts says which pods serve each service on Home, how many are ready, and which nodes
// they run on, matching a service's address to the host an ingress routes.
func (*Module) ServiceFacts(ctx context.Context, services []models.Service) map[int64][]core.Fact {
	routes, err := Routes(ctx)
	if err != nil {
		return nil
	}
	facts := map[int64][]core.Fact{}
	for _, s := range services {
		route, ok := routes[hostOf(s.URL)]
		if !ok {
			continue
		}
		if fact, ok := route.Fact(); ok {
			facts[s.ID] = []core.Fact{fact}
		}
	}

	return facts
}

// Fact is how Home shows a route on a service's tile.
func (r Route) Fact() (core.Fact, bool) {
	fact := core.Fact{Module: ID, Level: "ok", Href: "/kubernetes", DeviceIDs: r.DeviceIDs}
	switch {
	case r.Pods > 0:
		fact.Text = fmt.Sprintf("%d/%d pods", r.Ready, r.Pods)
		if len(r.Nodes) > 0 {
			fact.Text += " on " + strings.Join(r.Nodes, ", ")
		}
		if r.Ready == 0 {
			fact.Level = "critical"
		} else if r.Ready < r.Pods {
			fact.Level = "warning"
		}
	case r.External != "":
		fact.Text = "Forwarded to " + r.External
	case len(r.Workloads) == 0:
		return core.Fact{}, false
	}

	return fact, true
}

func hostOf(address *string) string {
	if address == nil {
		return ""
	}
	u, err := url.Parse(strings.TrimSpace(*address))
	if err != nil {
		return ""
	}
	return strings.ToLower(u.Hostname())
}

func selects(selector, labels map[string]string) bool {
	for k, v := range selector {
		if labels[k] != v {
			return false
		}
	}
	return true
}

var replicaSetHash = regexp.MustCompile(`-[a-z0-9]{5,10}$`)

// owner names the workload behind a pod: a ReplicaSet's Deployment, or the StatefulSet or
// DaemonSet itself.
func owner(meta kube.Meta) string {
	for _, ref := range meta.OwnerReferences {
		switch ref.Kind {
		case "ReplicaSet":
			return replicaSetHash.ReplaceAllString(ref.Name, "")
		case "StatefulSet", "DaemonSet", "Job":
			return ref.Name
		}
	}
	return ""
}

// deviceFor finds the rack plan device with this name or address.
func deviceFor(devices []models.Device, name, address string) (int64, bool) {
	for _, d := range devices {
		if strings.EqualFold(d.Name, name) || (d.Address != nil && address != "" && strings.EqualFold(strings.TrimSpace(*d.Address), address)) {
			return d.ID, true
		}
	}
	return 0, false
}
