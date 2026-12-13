# Modules

A module connects Rackhand to one thing in the lab, such as Proxmox, TrueNAS or UniFi. Each one can be turned on or off under **Modules**, and while it's off its pages, tools and background work are gone. Rackhand ships with:

| Module | What it does |
| --- | --- |
| Status checks | Asks every service's address whether it answers, on an interval, and shows up or down on Home. |
| Proxmox | The cluster's nodes with their CPU and memory, every VM and container with its state, and start, shut down, reboot and stop. A node links to the device of the same name in the rack plan. An offline node shows on Home. |
| TrueNAS | Pools with their health, space and last scrub, periodic snapshot and replication tasks with their last run, and TrueNAS's own alerts, with scrub now and replicate now. An unhealthy pool or a failed task shows on Home. |
| UniFi | Every UniFi device with its state, load, ports and clients, and each cable in the rack plan checked against the switch port it plugs into. Restart a device or power-cycle a PoE port. An offline device or a cable with no link shows on Home. |
| Kubernetes | Nodes with their readiness, roles, Talos and Kubernetes versions; every Deployment, StatefulSet and DaemonSet with its ready pods; and Flux Kustomizations and HelmReleases with whether they applied. Restart a workload, or ask Flux to reconcile now. Nodes that aren't ready, failed Flux objects and workloads with no ready pods show on Home. |
| Backups | Each backup CronJob with when it last succeeded and how its latest run went, with run now. A failed or overdue backup shows on Home. Needs the Kubernetes module. |
| Alerts | What's firing in Alertmanager, critical first, on its own page and on Home, with silences for an hour, 4 hours, a day or a week. |

The Talos API and following Flux rollouts are next; see the [roadmap](roadmap.md).

## Setting up Proxmox

Rackhand talks to Proxmox with an API token. Make a user for it, such as `rackhand@pve`, then a token for that user with privilege separation off, and give the user a role on `/`:

- **PVEAuditor** to look only.
- **PVEAuditor** plus **PVEVMUser** to start, shut down, reboot and stop guests too.

Under **Modules**, enter any node's address (such as `https://pve1.lab.example:8006`), the token ID (`rackhand@pve!rackhand`) and its secret. Turn on **Accept a self-signed certificate** if Proxmox still serves the certificate it made for itself.

## Setting up TrueNAS

TrueNAS 25.04 and newer answer only over JSON-RPC, which Rackhand uses. Make a user for Rackhand, give it the Read-only Administrator role to look, or Full Admin to start scrubs and replication too, and make an API key for it under the user menu, **API Keys**. Under **Modules**, enter the address you open TrueNAS at, the user's name and the key. A device in the rack plan named like the NAS's host name (`nas` for `nas.lab.example`) links to it.

## Setting up UniFi

Rackhand uses the official Integration API in UniFi Network 9.0 and newer. In UniFi Network, open **Settings**, **Control Plane**, **Integrations** and make an API key. Under **Modules**, enter the console's address (such as `https://10.0.0.1`) and the key, and a site name if you don't want the default site.

A UniFi device links to the rack plan by having the same name or the same address. Then each cable whose end at that switch names a port, such as `8` or `Port 8`, is checked against what UniFi sees on that port: linked (with its speed), no link, or no such port. Planned cables are left out.

## Setting up Kubernetes and Backups

Running in the cluster, Rackhand uses its pod's service account, so leave the address and token blank. Give the service account these permissions:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: rackhand
rules:
  - apiGroups: [""]
    resources: [nodes]
    verbs: [get, list]
  - apiGroups: [apps]
    resources: [deployments, statefulsets, daemonsets]
    verbs: [get, list, patch]
  - apiGroups: [kustomize.toolkit.fluxcd.io]
    resources: [kustomizations]
    verbs: [get, list, patch]
  - apiGroups: [helm.toolkit.fluxcd.io]
    resources: [helmreleases]
    verbs: [get, list, patch]
  - apiGroups: [batch]
    resources: [cronjobs]
    verbs: [get, list]
  - apiGroups: [batch]
    resources: [jobs]
    verbs: [list, create]
```

`patch` is what a restart and a reconcile need; leave it out to look only. Outside the cluster, enter the API server's address and a token for a service account with the same role.

A restart sets `kubectl.kubernetes.io/restartedAt` on the pod template and a reconcile sets `reconcile.fluxcd.io/requestedAt`, which is what kubectl and the flux CLI do. Flux ignores both, so neither fights what Git says.

On a Talos cluster the node list shows each node's Talos version, and the page warns when nodes run different versions, as they do partway through an upgrade.

Backups lists the CronJobs labelled `app.kubernetes.io/name=backup` (change the selector under **Modules**), named by their `homelab.mcnees.me/backup-tag` label when they have one. A backup is overdue when nothing has succeeded for 26 hours, or the hours you set.

## Setting up Alerts

Enter Alertmanager's address, such as `http://alertmanager.monitoring.svc:9093` from inside a Kubernetes cluster. Alertmanager has no sign-in of its own, so keep it off the internet. A silence made from Rackhand matches the alert's exact labels, so other alerts with the same name keep firing, and Alertmanager shows who made it.

## Writing a module

A module is a Go package under `modules/<id>/` that implements `core.Module`:

- `Manifest()` gives its ID, name, one-line description and icon.
- `Fields()` lists its connection settings. A field marked `Secret` is stored encrypted with the app key and never sent back to the browser or an AI client; leaving it blank on save keeps what's stored.
- `Test(ctx, settings)` checks the settings work before the module turns on, such as by calling the API once. Return a `*actions.Problem` naming a field to show the error under it.
- `Tools()` returns its AI tools, named `<module id>_<verb>`. They're offered only while the module is on.
- `Navigation()` adds its pages to the sidebar.
- `Notices(ctx)`, if the module has it, puts what needs attention on Home, such as a node that's offline. Rackhand asks every module at once and waits up to 4 seconds for each.
- `Register(app)` adds routes, background ticks and services, as any Laravel for Go package does. Wrap routes in `core.RequireEnabled(ID)` and check `core.Enabled(ctx, ID)` in ticks.

Add the module to `bootstrap/modules.go`. Anything a person can do on a module's pages needs a tool too; `tests/feature/tool_coverage_test.go` fails when a route that changes something has none.

A module keeps its pages in `modules/<id>/resources/js/pages/`, next to its Go code; the app finds them by name. It reaches lab systems through `labnet.Client`, which allows private addresses and refuses link-local ones, where cloud metadata services answer.

A module reads its saved settings with `core.SettingsOf(ctx, ID)`. It never writes the lab's own tables directly: it calls `actions` like the pages and tools do, so every change is checked, audited and announced to open pages the same way.

## Changes Rackhand makes

Modules take runtime actions only, such as starting a VM, running a scrub or restarting a pod. Rackhand never edits configuration that lives in Git (OpenTofu, Ansible, Flux manifests). That will come through pull requests; see the [roadmap](roadmap.md).
