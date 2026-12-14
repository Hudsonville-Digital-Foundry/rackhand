package feature_test

import (
	"encoding/json"
	"encoding/json/jsontext"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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
			 "addresses":[{"type":"InternalIP","address":"10.0.5.11"}],"nodeInfo":{"kubeletVersion":"v1.34.2","osImage":"Talos (v1.11.5)"}}},
			{"metadata":{"name":"worker-1"},"spec":{"unschedulable":true},"status":{"conditions":[{"type":"Ready","status":"False"},{"type":"DiskPressure","status":"True"}],
			 "nodeInfo":{"kubeletVersion":"v1.34.2","osImage":"Talos (v1.11.3)"}}}]}`,
		"/apis/apps/v1/deployments": `{"items":[
			{"metadata":{"namespace":"apps","name":"photos"},"spec":{"replicas":1},"status":{"readyReplicas":0}},
			{"metadata":{"namespace":"apps","name":"immich"},"spec":{"replicas":2},"status":{"readyReplicas":2,"updatedReplicas":2}}]}`,
		"/apis/apps/v1/statefulsets": `{"items":[]}`,
		"/apis/apps/v1/daemonsets":   `{"items":[{"metadata":{"namespace":"kube-system","name":"cilium"},"status":{"desiredNumberScheduled":2,"numberReady":1}}]}`,
		"/apis/kustomize.toolkit.fluxcd.io/v1/kustomizations": `{"items":[
			{"metadata":{"namespace":"flux-system","name":"apps"},"status":{"lastAppliedRevision":"refs/heads/main@sha1:0123456789ab",
			 "conditions":[{"type":"Ready","status":"False","reason":"ReconciliationFailed","message":"Deployment/apps/photos dry-run failed"}]}},
			{"metadata":{"namespace":"flux-system","name":"infrastructure"},"status":{"conditions":[{"type":"Ready","status":"True","reason":"ReconciliationSucceeded"}]}}]}`,
		"/apis/batch/v1/cronjobs": `{"items":[
			{"metadata":{"namespace":"apps","name":"docs-restic","uid":"u-1","labels":{"app.kubernetes.io/name":"backup","example.com/backup-tag":"docs"},"creationTimestamp":"` + old + `"},
			 "spec":{"schedule":"5 3 * * *","jobTemplate":{"metadata":{"labels":{"app":"backup"}},"spec":{"template":{"spec":{"containers":[{"name":"restic","image":"restic"}]}}}}},
			 "status":{"lastSuccessfulTime":"` + recent + `"}},
			{"metadata":{"namespace":"apps","name":"photos-restic","uid":"u-2","labels":{"app.kubernetes.io/name":"backup"},"creationTimestamp":"` + old + `"},
			 "spec":{"schedule":"15 3 * * *","jobTemplate":{"spec":{}}},"status":{"lastSuccessfulTime":"` + old + `"}}]}`,
		"/apis/batch/v1/jobs": `{"items":[
			{"metadata":{"namespace":"apps","name":"photos-restic-1","creationTimestamp":"` + recent + `","ownerReferences":[{"kind":"CronJob","name":"photos-restic","uid":"u-2"}]},
			 "status":{"conditions":[{"type":"Failed","status":"True"}]}}]}`,
		"/apis/traefik.io/v1alpha1/ingressroutes": `{"items":[
			{"metadata":{"namespace":"apps","name":"immich"},"spec":{"routes":[{"match":"Host(` + "`photos.lab.test`" + `) || Host(` + "`immich.lab.test`" + `)","services":[{"name":"immich","port":2283}]}]}},
			{"metadata":{"namespace":"network","name":"pve"},"spec":{"routes":[{"match":"Host(` + "`pve.lab.test`" + `)","services":[{"name":"pve","port":8006}]}]}}]}`,
		"/apis/networking.k8s.io/v1/ingresses": `{"items":[
			{"metadata":{"namespace":"apps","name":"paperless"},"spec":{"rules":[{"host":"paperless.lab.test","http":{"paths":[{"backend":{"service":{"name":"paperless"}}}]}}]}}]}`,
		"/api/v1/services": `{"items":[
			{"metadata":{"namespace":"apps","name":"immich"},"spec":{"selector":{"app":"immich"}}},
			{"metadata":{"namespace":"apps","name":"paperless"},"spec":{"selector":{"app":"paperless"}}},
			{"metadata":{"namespace":"network","name":"pve"},"spec":{"type":"ExternalName","externalName":"pve-1.lab.test"}}]}`,
		"/api/v1/pods": `{"items":[
			{"metadata":{"namespace":"apps","name":"immich-6d8f7c9b5d-abcde","labels":{"app":"immich"},"ownerReferences":[{"kind":"ReplicaSet","name":"immich-6d8f7c9b5d"}]},
			 "spec":{"nodeName":"cp-1"},"status":{"phase":"Running","hostIP":"10.0.10.11","conditions":[{"type":"Ready","status":"True"}]}},
			{"metadata":{"namespace":"apps","name":"immich-6d8f7c9b5d-fghij","labels":{"app":"immich"},"ownerReferences":[{"kind":"ReplicaSet","name":"immich-6d8f7c9b5d"}]},
			 "spec":{"nodeName":"worker-1"},"status":{"phase":"Running","conditions":[{"type":"Ready","status":"True"}]}},
			{"metadata":{"namespace":"apps","name":"immich-migrate-x1","labels":{"app":"immich"}},"spec":{"nodeName":"worker-1"},"status":{"phase":"Succeeded"}},
			{"metadata":{"namespace":"apps","name":"paperless-0","labels":{"app":"paperless"},"ownerReferences":[{"kind":"StatefulSet","name":"paperless"}]},
			 "spec":{"nodeName":"worker-1"},"status":{"phase":"Running","conditions":[{"type":"Ready","status":"False"}]}}]}`,
		"/apis/batch/v1/namespaces/apps/cronjobs/docs-restic": `{"metadata":{"namespace":"apps","name":"docs-restic","uid":"u-1"},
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
		AssertSee("Node worker-1 isn").AssertSee("Flux Kustomization flux-system/apps failed").AssertSee("Deployment apps/photos has no ready pods").AssertDontSee("cilium has no")

	c.ActingAs(user).From("/kubernetes").PostJSON("/kubernetes/restarts", map[string]any{"kind": "Deployment", "namespace": "apps", "name": "photos"}).AssertRedirect("/kubernetes")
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
		"/apis/apps/v1/namespaces/apps/deployments/photos",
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
	c.AssertDatabaseHas("audit_events", db.Values{"action": "kubernetes.restart", "subject": "apps/photos"})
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
	c.ActingAs(user).From("/modules").PutJSON("/modules/backups", map[string]any{"enabled": true, "settings": map[string]any{"selector": "", "max_age_hours": "", "tag_label": "example.com/backup-tag"}}).AssertRedirect("/modules")

	page := tests.Page(c.ActingAs(user).Get("/backups"), "Backups/Index")
	type backup struct {
		Tag        string `json:"tag"`
		LastResult string `json:"last_result"`
		Overdue    bool   `json:"overdue"`
	}
	got := page.Prop[[]backup]("list.backups")
	want := []backup{{"docs", "", false}, {"photos-restic", "failed", true}}
	if !slices.Equal(got, want) {
		t.Fatalf("backups = %+v, want %+v", got, want)
	}
	tests.Page(c.ActingAs(user).Get("/"), "Home").AssertSee("Backup photos-restic failed").AssertDontSee("Backup docs")

	c.ActingAs(user).From("/backups").PostJSON("/backups/runs", map[string]any{"namespace": "apps", "name": "docs-restic"}).AssertRedirect("/backups")
	c.ActingAs(user).From("/backups").PostJSON("/backups/runs", map[string]any{"namespace": "apps", "name": "something-else"}).AssertInvalid("name")
	if len(calls) != 1 || calls[0].Method != http.MethodPost || calls[0].Path != "/apis/batch/v1/namespaces/apps/jobs" {
		t.Fatalf("calls = %+v", calls)
	}
	meta := calls[0].Body["metadata"].(map[string]any)
	if !strings.HasPrefix(meta["name"].(string), "docs-restic-manual-") || meta["ownerReferences"].([]any)[0].(map[string]any)["uid"] != "u-1" ||
		meta["annotations"].(map[string]any)["cronjob.kubernetes.io/instantiate"] != "manual" || calls[0].Body["spec"] == nil {
		t.Fatalf("job = %+v", calls[0].Body)
	}
	c.AssertDatabaseHas("audit_events", db.Values{"action": "backups.run", "subject": "apps/docs-restic"})

	// Backups reads the cluster through the Kubernetes module, so with that off the page says so.
	c.ActingAs(user).From("/modules").PutJSON("/modules/kubernetes", map[string]any{"enabled": false}).AssertRedirect("/modules")
	tests.Page(c.ActingAs(user).Get("/backups"), "Backups/Index").AssertSee("the Kubernetes module is off")
}

func TestKubernetesShowsWhatServesEachService(t *testing.T) {
	c := tests.New(t)
	user := tests.Lab(t, c)
	var calls []kubeCall
	server := fakeKube(t, &calls)
	file := filepath.Join(t.TempDir(), "services.yaml")
	yaml := `
- Lab:
    - Immich:
        href: https://Photos.lab.test/
    - Paperless:
        href: https://paperless.lab.test
    - Proxmox:
        href: https://pve.lab.test:8006
    - Router:
        href: https://router.lab.test
`
	if err := os.WriteFile(file, []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}
	c.CommandArgs([]string{"services:import", file}).AssertSuccessful()
	c.ActingAs(user).From("/devices").PostJSON("/devices", map[string]any{"site_id": tests.Site(t, c).ID, "name": "cp-1", "kind": "mini-pc", "height": 1, "face": "front"}).AssertRedirect("/devices")

	tests.Page(c.ActingAs(user).Get("/"), "Home").AssertDontSee("pods on")

	c.CommandArgs([]string{"modules:configure", "kubernetes", "url=" + server.URL}).AssertFailed()
	c.CommandArgs([]string{"modules:configure", "kubernetes", "url=" + server.URL, "token=sa-token"}).AssertSuccessful()

	page := tests.Page(c.ActingAs(user).Get("/"), "Home").
		AssertSee("2/2 pods on cp-1, worker-1").AssertSee("0/1 pods on worker-1").AssertSee("Forwarded to pve-1.lab.test")
	type fact struct {
		Level     string  `json:"level"`
		Text      string  `json:"text"`
		DeviceIDs []int64 `json:"device_ids"`
	}
	facts := page.Prop[map[string][]fact]("facts")
	if len(facts) != 3 {
		t.Fatalf("facts = %+v", facts)
	}
	levels := map[string]string{}
	for _, list := range facts {
		levels[list[0].Text] = list[0].Level
		if strings.HasPrefix(list[0].Text, "2/2") && len(list[0].DeviceIDs) != 1 {
			t.Fatalf("immich should run on the cp-1 device: %+v", list[0])
		}
	}
	if levels["2/2 pods on cp-1, worker-1"] != "ok" || levels["0/1 pods on worker-1"] != "critical" {
		t.Fatalf("levels = %+v", levels)
	}

	type route struct {
		Workloads []string `json:"workloads"`
	}
	result, err := tools.Run(c.Context(), user, toolNamed(t, core.Tools(c.Context()), "kubernetes_list_routes"), jsontext.Value(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(result)
	var routes map[string]route
	if err := json.Unmarshal(raw, &routes); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(routes["immich.lab.test"].Workloads, []string{"apps/immich"}) || !slices.Equal(routes["paperless.lab.test"].Workloads, []string{"apps/paperless"}) {
		t.Fatalf("routes = %+v", routes)
	}
}
