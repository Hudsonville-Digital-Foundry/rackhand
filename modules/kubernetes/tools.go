package kubernetes

import (
	"context"

	"rackhand/tools"
)

type objectInput struct {
	Kind      string `json:"kind"`
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
}

func objectSchema(kinds []string) map[string]any {
	return tools.Object(map[string]any{
		"kind":      map[string]any{"type": "string", "enum": kinds},
		"namespace": map[string]any{"type": "string"},
		"name":      map[string]any{"type": "string"},
	}, "kind", "namespace", "name")
}

func moduleTools() []tools.Tool {
	return []tools.Tool{
		{
			Name: "kubernetes_status", Title: "Kubernetes status",
			Description: "The Kubernetes cluster now: its version; each node's readiness, roles, address, kubelet version, Talos version (when it runs Talos), " +
				"kernel and any pressure; every Deployment, StatefulSet and DaemonSet with desired, ready and updated pods; and Flux Kustomizations and " +
				"HelmReleases with whether they're ready, why not, and the revision they applied. A node's device_id is its device in the rack plan.",
			Schema: tools.Object(map[string]any{}), Effect: tools.Read,
			Run: func(ctx context.Context, _ tools.Call) (any, error) { return Load(ctx) },
		},
		{
			Name: "kubernetes_list_routes", Title: "List host routes",
			Description: "Which host names the cluster's ingresses (Traefik IngressRoutes and Ingresses) route, keyed by host: the workloads behind each, " +
				"how many of their pods are ready, the nodes they run on with their rack plan device IDs, or where a Service with no pods forwards to. " +
				"Home matches a service's address to these hosts.",
			Schema: tools.Object(map[string]any{}), Effect: tools.Read,
			Run: func(ctx context.Context, _ tools.Call) (any, error) { return Routes(ctx) },
		},
		{
			Name: "kubernetes_restart", Title: "Restart a workload",
			Description: "Restart a Deployment, StatefulSet or DaemonSet's pods, as kubectl rollout restart does. Pods are replaced one at a time, but a " +
				"workload with one replica is down while its new pod starts. Confirm with the user first.",
			Schema: objectSchema([]string{"Deployment", "StatefulSet", "DaemonSet"}),
			Effect: tools.Write, Destructive: true,
			Run: func(ctx context.Context, call tools.Call) (any, error) {
				in, err := tools.Input[objectInput](call)
				if err != nil {
					return nil, err
				}
				if err := Restart(ctx, in.Kind, in.Namespace, in.Name); err != nil {
					return nil, err
				}
				return map[string]any{"restarting": in.Namespace + "/" + in.Name}, nil
			},
		},
		{
			Name: "kubernetes_reconcile", Title: "Reconcile with Flux",
			Description: "Ask Flux to apply a Kustomization or HelmRelease now instead of at its next interval, as flux reconcile does. " +
				"It applies what's in Git; it doesn't change Git. Check kubernetes_status afterwards for the result.",
			Schema: objectSchema([]string{"Kustomization", "HelmRelease"}),
			Effect: tools.Write,
			Run: func(ctx context.Context, call tools.Call) (any, error) {
				in, err := tools.Input[objectInput](call)
				if err != nil {
					return nil, err
				}
				if err := Reconcile(ctx, in.Kind, in.Namespace, in.Name); err != nil {
					return nil, err
				}
				return map[string]any{"reconciling": in.Namespace + "/" + in.Name}, nil
			},
		},
	}
}
