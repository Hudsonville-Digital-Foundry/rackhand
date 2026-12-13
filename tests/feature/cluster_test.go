package feature_test

import (
	"encoding/json"
	"encoding/json/jsontext"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"go.laravel.com/db"

	"rackhand/core"
	"rackhand/tests"
	"rackhand/tools"
)

type kubeCall struct {
	Method, Path, ContentType string
	Body                      map[string]any
}

// fakeKube answers like a three-node Talos cluster with Flux and two backup CronJobs, and records
// every change it's asked to make.
func fakeKube(t *testing.T, calls *[]kubeCall) *httptest.Server {
	t.Helper()
	var mu sync.Mutex
	old := time.Now().Add(-72 * time.Hour).UTC().Format(time.RFC3339)
	recent := time.Now().Add(-2 * time.Hour).UTC().Format(time.RFC3339)
	responses := map[string]string{
		"/version": `{"gitVersion":"v1.34.2"}`,
		"/api/v1/nodes": `{"items":[
			{"metadata":{"name":"cp-1","labels":{"node-role.kubernetes.io/control-plane":""}},"status":{"conditions":[{"type":"Ready","status":"True"}],
			 "addresses":[{"type":"InternalIP","address":"10.0.10.11"}],"nodeInfo":{"kubeletVersion":"v1.34.2","osImage":"Talos (v1.11.5)"}}},
			{"metadata":{"name":"worker-1"},"spec":{"unschedulable":true},"status":{"conditions":[{"type":"Ready","status":"False"},{"type":"DiskPressure","status":"True"}],
			 "nodeInfo":{"kubeletVersion":"v1.34.2","osImage":"Talos (v1.11.3)"}}}]}`,
		"/apis/apps/v1/deployments": `{"items":[
			{"metadata":{"namespace":"apps","name":"paperless"},"spec":{"replicas":1},"status":{"readyReplicas":0}},
			{"metadata":{"namespace":"apps","name":"immich"},"spec":{"replicas":2},"status":{"readyReplicas":2,"updatedReplicas":2}}]}`,
		"/apis/apps/v1/statefulsets": `{"items":[]}`,
		"/apis/apps/v1/daemonsets":   `{"items":[{"metadata":{"namespace":"kube-system","name":"cilium"},"status":{"desiredNumberScheduled":2,"numberReady":1}}]}`,
		"/apis/kustomize.toolkit.fluxcd.io/v1/kustomizations": `{"items":[
			{"metadata":{"namespace":"flux-system","name":"apps"},"status":{"lastAppliedRevision":"refs/heads/main@sha1:0123456789ab",
			 "conditions":[{"type":"Ready","status":"False","reason":"ReconciliationFailed","message":"Deployment/apps/paperless dry-run failed"}]}},
			{"metadata":{"namespace":"flux-system","name":"infrastructure"},"status":{"conditions":[{"type":"Ready","status":"True","reason":"ReconciliationSucceeded"}]}}]}`,
		"/apis/batch/v1/cronjobs": `{"items":[
			{"metadata":{"namespace":"apps","name":"autobudget-restic","uid":"u-1","labels":{"app.kubernetes.io/name":"backup","homelab.mcnees.me/backup-tag":"autobudget"},"creationTimestamp":"` + old + `"},
			 "spec":{"schedule":"5 3 * * *","jobTemplate":{"metadata":{"labels":{"app":"backup"}},"spec":{"template":{"spec":{"containers":[{"name":"restic","image":"restic"}]}}}}},
			 "status":{"lastSuccessfulTime":"` + recent + `"}},
			{"metadata":{"namespace":"apps","name":"paperless-restic","uid":"u-2","labels":{"app.kubernetes.io/name":"backup"},"creationTimestamp":"` + old + `"},
			 "spec":{"schedule":"15 3 * * *","jobTemplate":{"spec":{}}},"status":{"lastSuccessfulTime":"` + old + `"}}]}`,
		"/apis/batch/v1/jobs": `{"items":[
			{"metadata":{"namespace":"apps","name":"paperless-restic-1","creationTimestamp":"` + recent + `","ownerReferences":[{"kind":"CronJob","name":"paperless-restic","uid":"u-2"}]},
			 "status":{"conditions":[{"type":"Failed","status":"True"}]}}]}`,
		"/apis/batch/v1/namespaces/apps/cronjobs/autobudget-restic": `{"metadata":{"namespace":"apps","name":"autobudget-restic","uid":"u-1"},
			"spec":{"jobTemplate":{"metadata":{"labels":{"app":"backup"}},"spec":{"template":{"spec":{"containers":[{"name":"restic","image":"restic"}]}}}}}}`,
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer sa-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.Method != http.MethodGet {
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			mu.Lock()
			*calls = append(*calls, kubeCall{r.Method, r.URL.Path, r.Header.Get("Content-Type"), body})
			mu.Unlock()
			if strings.Contains(r.URL.Path, "/nope") {
				w.WriteHeader(http.StatusNotFound)
				io.WriteString(w, `{"message":"not found"}`)
				return
			}
			io.WriteString(w, `{}`)
			return
		}
		if r.URL.Path == "/apis/batch/v1/cronjobs" && r.URL.Query().Get("labelSelector") != "app.kubernetes.io/name=backup" {
			io.WriteString(w, `{"items":[]}`)
			return
		}
		if body, ok := responses[r.URL.Path]; ok {
			io.WriteString(w, body)
			return
		}
		w.WriteHeader(http.StatusNotFound)
		io.WriteString(w, `{"message":"the server could not find the requested resource"}`)
	}))
	t.Cleanup(server.Close)

	return server
}

func TestKubernetesShowsTheClusterAndRestarts(t *testing.T) {
	c := tests.New(t)
	user := tests.Lab(t, c)
	var calls []kubeCall
	server := fakeKube(t, &calls)

	c.ActingAs(user).Get("/kubernetes").AssertNotFound()
	// Tests don't run in a cluster, so a blank address needs one.
	c.ActingAs(user).From("/modules").PutJSON("/modules/kubernetes", map[string]any{"enabled": true, "settings": map[string]any{"url": "", "token": ""}}).AssertInvalid("settings.url")
	c.ActingAs(user).From("/modules").PutJSON("/modules/kubernetes", map[string]any{"enabled": true, "settings": map[string]any{"url": server.URL, "token": "wrong"}}).AssertInvalid("settings")
	c.ActingAs(user).From("/modules").PutJSON("/modules/kubernetes", map[string]any{"enabled": true, "settings": map[string]any{"url": server.URL, "token": "sa-token"}}).AssertRedirect("/modules")

	c.ActingAs(user).From("/devices").PostJSON("/devices", map[string]any{"site_id": tests.Site(t, c).ID, "name": "CP-1", "kind": "mini-pc", "height": 1, "face": "front"}).AssertRedirect("/devices")
	page := tests.Page(c.ActingAs(user).Get("/kubernetes"), "Kubernetes/Index")
	type node struct {
		Name     string   `json:"name"`
		Ready    bool     `json:"ready"`
		Talos    string   `json:"talos"`
		Roles    []string `json:"roles"`
		Pressure []string `json:"pressure"`
		DeviceID *int64   `json:"device_id"`
	}
	nodes := page.Prop[[]node]("cluster.nodes")
	if len(nodes) != 2 || nodes[0].Talos != "v1.11.5" || nodes[0].DeviceID == nil || !slices.Equal(nodes[0].Roles, []string{"control-plane"}) ||
		nodes[1].Ready || !slices.Equal(nodes[1].Pressure, []string{"Disk"}) {
		t.Fatalf("nodes = %+v", nodes)
	}
	if !page.Prop[bool]("cluster.has_flux") || len(page.Prop[[]any]("cluster.workloads")) != 3 {
		t.Fatal("Flux or workloads missing")
	}
	tests.Page(c.ActingAs(user).Get("/"), "Home").
		AssertSee("Node worker-1 isn").AssertSee("Flux Kustomization flux-system/apps failed").AssertSee("Deployment apps/paperless has no ready pods").AssertDontSee("cilium has no")

	c.ActingAs(user).From("/kubernetes").PostJSON("/kubernetes/restarts", map[string]any{"kind": "Deployment", "namespace": "apps", "name": "paperless"}).AssertRedirect("/kubernetes")
	c.ActingAs(user).From("/kubernetes").PostJSON("/kubernetes/restarts", map[string]any{"kind": "Pod", "namespace": "apps", "name": "x"}).AssertInvalid("kind")
	c.ActingAs(user).From("/kubernetes").PostJSON("/kubernetes/restarts", map[string]any{"kind": "Deployment", "namespace": "apps", "name": "Bad Name"}).AssertInvalid("name")
	c.ActingAs(user).From("/kubernetes").PostJSON("/kubernetes/reconciles", map[string]any{"kind": "Kustomization", "namespace": "flux-system", "name": "nope"}).AssertInvalid("name")
	if _, err := tools.Run(c.Context(), user, toolNamed(t, core.Tools(c.Context()), "kubernetes_reconcile"), jsontext.Value(`{"kind":"Kustomization","namespace":"flux-system","name":"apps"}`)); err != nil {
		t.Fatal(err)
	}

	paths := []string{}
	for _, call := range calls {
		if call.Method != http.MethodPatch || call.ContentType != "application/merge-patch+json" {
			t.Fatalf("unexpected call %+v", call)
		}
		paths = append(paths, call.Path)
	}
	want := []string{
		"/apis/apps/v1/namespaces/apps/deployments/paperless",
		"/apis/kustomize.toolkit.fluxcd.io/v1/namespaces/flux-system/kustomizations/nope",
		"/apis/kustomize.toolkit.fluxcd.io/v1/namespaces/flux-system/kustomizations/apps",
	}
	if !slices.Equal(paths, want) {
		t.Fatalf("patched %v, want %v", paths, want)
	}
	restart, _ := json.Marshal(calls[0].Body)
	if !strings.Contains(string(restart), `"kubectl.kubernetes.io/restartedAt"`) {
		t.Fatalf("restart patch = %s", restart)
	}
	reconcile, _ := json.Marshal(calls[2].Body)
	if !strings.Contains(string(reconcile), `"reconcile.fluxcd.io/requestedAt"`) {
		t.Fatalf("reconcile patch = %s", reconcile)
	}
	c.AssertDatabaseHas("audit_events", db.Values{"action": "kubernetes.restart", "subject": "apps/paperless"})
	c.AssertDatabaseHas("audit_events", db.Values{"action": "kubernetes.reconcile", "subject": "flux-system/apps"})
}

func TestBackupsShowLastRunsAndRunNow(t *testing.T) {
	c := tests.New(t)
	user := tests.Lab(t, c)
	var calls []kubeCall
	server := fakeKube(t, &calls)

	c.ActingAs(user).From("/modules").PutJSON("/modules/backups", map[string]any{"enabled": true, "settings": map[string]any{}}).AssertInvalid("settings")
	c.ActingAs(user).From("/modules").PutJSON("/modules/kubernetes", map[string]any{"enabled": true, "settings": map[string]any{"url": server.URL, "token": "sa-token"}}).AssertRedirect("/modules")
	c.ActingAs(user).From("/modules").PutJSON("/modules/backups", map[string]any{"enabled": true, "settings": map[string]any{"max_age_hours": "0"}}).AssertInvalid("settings.max_age_hours")
	c.ActingAs(user).From("/modules").PutJSON("/modules/backups", map[string]any{"enabled": true, "settings": map[string]any{"selector": "", "max_age_hours": ""}}).AssertRedirect("/modules")

	page := tests.Page(c.ActingAs(user).Get("/backups"), "Backups/Index")
	type backup struct {
		Tag        string `json:"tag"`
		LastResult string `json:"last_result"`
		Overdue    bool   `json:"overdue"`
	}
	got := page.Prop[[]backup]("list.backups")
	want := []backup{{"autobudget", "", false}, {"paperless-restic", "failed", true}}
	if !slices.Equal(got, want) {
		t.Fatalf("backups = %+v, want %+v", got, want)
	}
	tests.Page(c.ActingAs(user).Get("/"), "Home").AssertSee("Backup paperless-restic failed").AssertDontSee("Backup autobudget")

	c.ActingAs(user).From("/backups").PostJSON("/backups/runs", map[string]any{"namespace": "apps", "name": "autobudget-restic"}).AssertRedirect("/backups")
	c.ActingAs(user).From("/backups").PostJSON("/backups/runs", map[string]any{"namespace": "apps", "name": "something-else"}).AssertInvalid("name")
	if len(calls) != 1 || calls[0].Method != http.MethodPost || calls[0].Path != "/apis/batch/v1/namespaces/apps/jobs" {
		t.Fatalf("calls = %+v", calls)
	}
	meta := calls[0].Body["metadata"].(map[string]any)
	if !strings.HasPrefix(meta["name"].(string), "autobudget-restic-manual-") || meta["ownerReferences"].([]any)[0].(map[string]any)["uid"] != "u-1" ||
		meta["annotations"].(map[string]any)["cronjob.kubernetes.io/instantiate"] != "manual" || calls[0].Body["spec"] == nil {
		t.Fatalf("job = %+v", calls[0].Body)
	}
	c.AssertDatabaseHas("audit_events", db.Values{"action": "backups.run", "subject": "apps/autobudget-restic"})

	// Backups reads the cluster through the Kubernetes module, so with that off the page says so.
	c.ActingAs(user).From("/modules").PutJSON("/modules/kubernetes", map[string]any{"enabled": false}).AssertRedirect("/modules")
	tests.Page(c.ActingAs(user).Get("/backups"), "Backups/Index").AssertSee("the Kubernetes module is off")
}
