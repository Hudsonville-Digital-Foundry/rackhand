// Package kubernetes is the Kubernetes module: the cluster's nodes with their Talos and kubelet
// versions, every Deployment, StatefulSet and DaemonSet with how many replicas are ready, and
// Flux's Kustomizations and HelmReleases with whether they applied. It can restart a workload or
// ask Flux to reconcile now. It changes nothing Git owns: a restart and a reconcile request are
// annotations Flux leaves alone.
package kubernetes

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"rackhand/actions"
	"rackhand/core"
	"rackhand/kube"
	"rackhand/live"
	"rackhand/tools"
)

const ID = "kubernetes"

type Module struct {
	core.Defaults
}

func New() *Module { return &Module{} }

func (*Module) Manifest() core.Manifest {
	return core.Manifest{
		ID: ID, Name: "Kubernetes", Icon: "container",
		Description: "Nodes with their Talos and Kubernetes versions, workloads, and Flux, with restart and reconcile.",
	}
}

func (*Module) Fields() []core.Field {
	return []core.Field{
		{Key: "url", Label: "API server", Kind: "url", Placeholder: "https://10.0.10.10:6443", Help: "Leave blank when Rackhand runs in the cluster; it uses its own service account."},
		{Key: "token", Label: "Token", Secret: true, Help: "A service account token, only when Rackhand runs outside the cluster."},
		{Key: "skip_tls_verify", Label: "Accept a certificate Rackhand can't check", Kind: "boolean"},
	}
}

func (*Module) Navigation() []core.NavItem {
	return []core.NavItem{{Label: "Kubernetes", Href: "/kubernetes", Icon: "container"}}
}

func (*Module) Test(ctx context.Context, settings core.Settings) error {
	c, err := kube.FromSettings(settings)
	if err != nil {
		return err
	}
	return c.Get(ctx, "/api/v1/nodes?limit=1", nil)
}

func (m *Module) Register(app *laravel.Registrar) error {
	app.Web(func(route *routing.Router, _ *config.Config) {
		route.Middleware(auth.Authenticate{}, core.RequireEnabled(ID)).Group(func(route *routing.Router) {
			route.Get("/kubernetes", Index)
			route.Post("/kubernetes/restarts", RestartStore).Middleware(middleware.ThrottlePerMinute(20).WithBucket("kubernetes-restarts"))
			route.Post("/kubernetes/reconciles", ReconcileStore).Middleware(middleware.ThrottlePerMinute(30).WithBucket("kubernetes-reconciles"))
		})
	})

	return nil
}

func (*Module) Tools() []tools.Tool { return moduleTools() }

// Client is the Kubernetes connection from this module's settings. The Backups module uses it too.
func Client(ctx context.Context) (*kube.Client, error) {
	settings, err := core.SettingsOf(ctx, ID)
	if err != nil {
		return nil, err
	}
	return kube.FromSettings(settings)
}

// Notices puts a node that isn't ready, a Flux object that failed, a workload with no ready
// replicas, or a cluster Rackhand can't reach on Home.
func (*Module) Notices(ctx context.Context) []core.Notice {
	cluster, err := Load(ctx)
	if err != nil {
		return []core.Notice{{Module: ID, Level: "warning", Title: "Rackhand can't reach Kubernetes", Detail: err.Error(), Href: "/kubernetes"}}
	}
	notices := []core.Notice{}
	for _, n := range cluster.Nodes {
		if !n.Ready {
			notices = append(notices, core.Notice{Module: ID, Level: "critical", Title: "Node " + n.Name + " isn't ready", Href: "/kubernetes"})
		}
	}
	for _, f := range cluster.Flux {
		if !f.Ready && !f.Suspended && f.Reason != "Progressing" && f.Reason != "DependencyNotReady" {
			notices = append(notices, core.Notice{Module: ID, Level: "warning", Title: fmt.Sprintf("Flux %s %s/%s failed", f.Kind, f.Namespace, f.Name), Detail: f.Message, Href: "/kubernetes"})
		}
	}
	for _, w := range cluster.Workloads {
		if w.Desired > 0 && w.Ready == 0 {
			notices = append(notices, core.Notice{Module: ID, Level: "warning", Title: fmt.Sprintf("%s %s/%s has no ready pods", w.Kind, w.Namespace, w.Name), Href: "/kubernetes"})
		}
	}

	return notices
}

// Node is one Kubernetes node. Talos is the Talos version when the node runs Talos.
type Node struct {
	Name        string   `json:"name"`
	Ready       bool     `json:"ready"`
	Schedulable bool     `json:"schedulable"`
	Roles       []string `json:"roles"`
	Address     string   `json:"address"`
	Kubelet     string   `json:"kubelet"`
	OS          string   `json:"os"`
	Talos       string   `json:"talos"`
	Kernel      string   `json:"kernel"`
	CPU         string   `json:"cpu"`
	Memory      string   `json:"memory"`
	ReadySince  string   `json:"ready_since"`
	DeviceID    *int64   `json:"device_id"`
	Pressure    []string `json:"pressure"`
	Runtime     string   `json:"runtime"`
}

// Workload is a Deployment, StatefulSet or DaemonSet and how many of its pods are ready.
type Workload struct {
	Kind      string `json:"kind"`
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	Desired   int    `json:"desired"`
	Ready     int    `json:"ready"`
	Updated   int    `json:"updated"`
}

// Flux is a Kustomization or HelmRelease and whether its last apply worked.
type Flux struct {
	Kind      string `json:"kind"`
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	Ready     bool   `json:"ready"`
	Suspended bool   `json:"suspended"`
	Reason    string `json:"reason"`
	Message   string `json:"message"`
	Revision  string `json:"revision"`
	Since     string `json:"since"`
}

type Cluster struct {
	Version   string     `json:"version"`
	Nodes     []Node     `json:"nodes"`
	Workloads []Workload `json:"workloads"`
	Flux      []Flux     `json:"flux"`
	HasFlux   bool       `json:"has_flux"`
}

var talosImage = regexp.MustCompile(`^Talos \((v[^)]+)\)`)

type workloadItem struct {
	Metadata kube.Meta `json:"metadata"`
	Spec     struct {
		Replicas *int `json:"replicas"`
	} `json:"spec"`
	Status struct {
		ReadyReplicas          int `json:"readyReplicas"`
		UpdatedReplicas        int `json:"updatedReplicas"`
		DesiredNumberScheduled int `json:"desiredNumberScheduled"`
		NumberReady            int `json:"numberReady"`
		UpdatedNumberScheduled int `json:"updatedNumberScheduled"`
	} `json:"status"`
}

type fluxItem struct {
	Metadata kube.Meta `json:"metadata"`
	Spec     struct {
		Suspend bool `json:"suspend"`
	} `json:"spec"`
	Status struct {
		Conditions          []kube.Condition `json:"conditions"`
		LastAppliedRevision string           `json:"lastAppliedRevision"`
		History             []struct {
			ChartVersion string `json:"chartVersion"`
		} `json:"history"`
	} `json:"status"`
}

// fluxKinds are the Flux objects Rackhand shows, with their API paths.
var fluxKinds = []struct{ Kind, Path string }{
	{"Kustomization", "/apis/kustomize.toolkit.fluxcd.io/v1/kustomizations"},
	{"HelmRelease", "/apis/helm.toolkit.fluxcd.io/v2/helmreleases"},
}

// workloadKinds are the workloads Rackhand shows and can restart.
var workloadKinds = []struct{ Kind, Path string }{
	{"Deployment", "/apis/apps/v1/deployments"},
	{"StatefulSet", "/apis/apps/v1/statefulsets"},
	{"DaemonSet", "/apis/apps/v1/daemonsets"},
}

// Load reads the cluster now: nodes, workloads and Flux, side by side.
func Load(ctx context.Context) (Cluster, error) {
	c, err := Client(ctx)
	if err != nil {
		return Cluster{}, err
	}
	cluster := Cluster{Nodes: []Node{}, Workloads: []Workload{}, Flux: []Flux{}}

	var version struct {
		GitVersion string `json:"gitVersion"`
	}
	if err := c.Get(ctx, "/version", &version); err != nil {
		return Cluster{}, err
	}
	cluster.Version = version.GitVersion

	var nodes kube.List[struct {
		Metadata kube.Meta `json:"metadata"`
		Spec     struct {
			Unschedulable bool `json:"unschedulable"`
		} `json:"spec"`
		Status struct {
			Conditions []kube.Condition                 `json:"conditions"`
			Capacity   map[string]string                `json:"capacity"`
			Addresses  []struct{ Type, Address string } `json:"addresses"`
			NodeInfo   struct {
				KubeletVersion          string `json:"kubeletVersion"`
				OSImage                 string `json:"osImage"`
				KernelVersion           string `json:"kernelVersion"`
				ContainerRuntimeVersion string `json:"containerRuntimeVersion"`
			} `json:"nodeInfo"`
		} `json:"status"`
	}]
	if err := c.Get(ctx, "/api/v1/nodes", &nodes); err != nil {
		return Cluster{}, err
	}
	devices, err := actions.Devices(ctx, 0)
	if err != nil {
		return Cluster{}, err
	}
	for _, n := range nodes.Items {
		node := Node{
			Name: n.Metadata.Name, Schedulable: !n.Spec.Unschedulable, Roles: []string{}, Pressure: []string{},
			Kubelet: n.Status.NodeInfo.KubeletVersion, OS: n.Status.NodeInfo.OSImage, Kernel: n.Status.NodeInfo.KernelVersion,
			CPU: n.Status.Capacity["cpu"], Memory: n.Status.Capacity["memory"], Runtime: n.Status.NodeInfo.ContainerRuntimeVersion,
		}
		if m := talosImage.FindStringSubmatch(node.OS); m != nil {
			node.Talos = m[1]
		}
		for label := range n.Metadata.Labels {
			if role, ok := strings.CutPrefix(label, "node-role.kubernetes.io/"); ok && role != "" {
				node.Roles = append(node.Roles, role)
			}
		}
		slices.Sort(node.Roles)
		for _, a := range n.Status.Addresses {
			if a.Type == "InternalIP" && node.Address == "" {
				node.Address = a.Address
			}
		}
		for _, cond := range n.Status.Conditions {
			switch {
			case cond.Type == "Ready":
				node.Ready = cond.Status == "True"
				node.ReadySince = cond.LastTransitionTime.Format(time.RFC3339)
			case strings.HasSuffix(cond.Type, "Pressure") && cond.Status == "True":
				node.Pressure = append(node.Pressure, strings.TrimSuffix(cond.Type, "Pressure"))
			}
		}
		for _, d := range devices {
			if strings.EqualFold(d.Name, node.Name) || (d.Address != nil && node.Address != "" && strings.TrimSpace(*d.Address) == node.Address) {
				node.DeviceID = &d.ID
			}
		}
		cluster.Nodes = append(cluster.Nodes, node)
	}
	slices.SortFunc(cluster.Nodes, func(a, b Node) int { return strings.Compare(a.Name, b.Name) })

	var mu sync.Mutex
	var wg sync.WaitGroup
	var firstErr error
	for _, k := range workloadKinds {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var list kube.List[workloadItem]
			if err := c.Get(ctx, k.Path, &list); err != nil {
				mu.Lock()
				firstErr = err
				mu.Unlock()
				return
			}
			mu.Lock()
			defer mu.Unlock()
			for _, w := range list.Items {
				item := Workload{Kind: k.Kind, Namespace: w.Metadata.Namespace, Name: w.Metadata.Name}
				if k.Kind == "DaemonSet" {
					item.Desired, item.Ready, item.Updated = w.Status.DesiredNumberScheduled, w.Status.NumberReady, w.Status.UpdatedNumberScheduled
				} else {
					item.Desired, item.Ready, item.Updated = 1, w.Status.ReadyReplicas, w.Status.UpdatedReplicas
					if w.Spec.Replicas != nil {
						item.Desired = *w.Spec.Replicas
					}
				}
				cluster.Workloads = append(cluster.Workloads, item)
			}
		}()
	}
	for _, k := range fluxKinds {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var list kube.List[fluxItem]
			err := c.Get(ctx, k.Path, &list)
			mu.Lock()
			defer mu.Unlock()
			if err == kube.ErrNotFound {
				return
			}
			if err != nil {
				firstErr = err
				return
			}
			cluster.HasFlux = true
			for _, f := range list.Items {
				item := Flux{Kind: k.Kind, Namespace: f.Metadata.Namespace, Name: f.Metadata.Name, Suspended: f.Spec.Suspend, Revision: f.Status.LastAppliedRevision}
				if item.Revision == "" && len(f.Status.History) > 0 {
					item.Revision = f.Status.History[0].ChartVersion
				}
				if cond, ok := kube.Find(f.Status.Conditions, "Ready"); ok {
					item.Ready, item.Reason, item.Message = cond.Status == "True", cond.Reason, cond.Message
					item.Since = cond.LastTransitionTime.Format(time.RFC3339)
				}
				cluster.Flux = append(cluster.Flux, item)
			}
		}()
	}
	wg.Wait()
	if firstErr != nil {
		return Cluster{}, firstErr
	}
	slices.SortFunc(cluster.Workloads, func(a, b Workload) int {
		return strings.Compare(a.Namespace+"/"+a.Name+"/"+a.Kind, b.Namespace+"/"+b.Name+"/"+b.Kind)
	})
	slices.SortFunc(cluster.Flux, func(a, b Flux) int {
		return strings.Compare(a.Kind+"/"+a.Namespace+"/"+a.Name, b.Kind+"/"+b.Namespace+"/"+b.Name)
	})

	return cluster, nil
}

var name = regexp.MustCompile(`^[a-z0-9]([-a-z0-9.]*[a-z0-9])?$`)

func objectPath(kinds []struct{ Kind, Path string }, kind, namespace, object string) (string, error) {
	i := slices.IndexFunc(kinds, func(k struct{ Kind, Path string }) bool { return strings.EqualFold(k.Kind, kind) })
	if i < 0 {
		names := []string{}
		for _, k := range kinds {
			names = append(names, k.Kind)
		}
		return "", &actions.Problem{Field: "kind", Message: "Choose " + strings.Join(names, " or ") + "."}
	}
	if !name.MatchString(namespace) || !name.MatchString(object) {
		return "", &actions.Problem{Field: "name", Message: "That isn't a Kubernetes name."}
	}
	cut := strings.LastIndex(kinds[i].Path, "/")

	return kinds[i].Path[:cut] + "/namespaces/" + namespace + kinds[i].Path[cut:] + "/" + object, nil
}

// Restart rolls a Deployment, StatefulSet or DaemonSet's pods, as kubectl rollout restart does.
func Restart(ctx context.Context, kind, namespace, object string) error {
	path, err := objectPath(workloadKinds, kind, namespace, object)
	if err != nil {
		return err
	}
	c, err := Client(ctx)
	if err != nil {
		return err
	}
	patch := map[string]any{"spec": map[string]any{"template": map[string]any{"metadata": map[string]any{
		"annotations": map[string]string{"kubectl.kubernetes.io/restartedAt": date.Now(ctx).UTC().Format(time.RFC3339)},
	}}}}
	if err := c.MergePatch(ctx, path, patch); err != nil {
		if err == kube.ErrNotFound {
			return &actions.Problem{Field: "name", Message: fmt.Sprintf("There's no %s %s/%s.", kind, namespace, object)}
		}
		return &actions.Problem{Field: "kubernetes", Message: "Kubernetes didn't restart it: " + err.Error() + "."}
	}
	label := namespace + "/" + object
	actions.Audit(ctx, "kubernetes.restart", label, map[string]any{"kind": kind})
	live.Changed(ctx, "restarted "+label)

	return nil
}

// Reconcile asks Flux to apply a Kustomization or HelmRelease now instead of at its next interval,
// as flux reconcile does.
func Reconcile(ctx context.Context, kind, namespace, object string) error {
	path, err := objectPath(fluxKinds, kind, namespace, object)
	if err != nil {
		return err
	}
	c, err := Client(ctx)
	if err != nil {
		return err
	}
	patch := map[string]any{"metadata": map[string]any{"annotations": map[string]string{
		"reconcile.fluxcd.io/requestedAt": date.Now(ctx).UTC().Format(time.RFC3339Nano),
	}}}
	if err := c.MergePatch(ctx, path, patch); err != nil {
		if err == kube.ErrNotFound {
			return &actions.Problem{Field: "name", Message: fmt.Sprintf("There's no %s %s/%s.", kind, namespace, object)}
		}
		return &actions.Problem{Field: "kubernetes", Message: "Flux didn't take the request: " + err.Error() + "."}
	}
	label := namespace + "/" + object
	actions.Audit(ctx, "kubernetes.reconcile", label, map[string]any{"kind": kind})
	live.Changed(ctx, "asked Flux to reconcile "+label)

	return nil
}
