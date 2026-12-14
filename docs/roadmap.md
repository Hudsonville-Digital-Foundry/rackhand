# Roadmap

Rackhand replaces a links dashboard and the handful of web UIs a homelab gets checked in every day, as one place to see and run the lab.

## Now

- Home: every service as a tile with search, grouped, with up or down from the Status checks module, and a Homepage `services.yaml` import.
- Sites, so a main rack and a mini rack somewhere else stay apart.
- The rack planner: racks by height in units and width (19-inch or 10-inch), devices placed by unit on the front, rear or full depth, drag to move, power and space per rack, which services run on which device, faceplates drawn to scale, ports on each device, and cables port to port with a wiring diagram. Planned racks, devices and cables let you lay out what you haven't bought yet.
- Modules that turn on and off, with secrets stored encrypted.
- **Proxmox**: nodes, VMs and containers with their state and load, and start, shut down, reboot and stop. Nodes link to their device in the rack plan.
- **Alerts**: firing Alertmanager alerts on Home and their own page, with silences.
- **TrueNAS**: pools, scrubs, snapshot tasks, replication and alerts, through its JSON-RPC API, with scrub and replicate now.
- **UniFi**: devices, clients and ports, restart and PoE power-cycle, and each cable checked against the switch port UniFi sees.
- **Kubernetes and Flux**: nodes with their Talos and Kubernetes versions, workloads with their ready pods, and Flux Kustomizations and HelmReleases, with restart and reconcile.
- **Backups**: each backup CronJob with its last success, failures and overdue jobs, with run now.
- **Installs as an app** on phones and computers, with an offline page when the lab can't be reached.
- **Phone notifications**: a push when something on Home turns critical, and when it clears.
- Every action as an AI tool over MCP, an audit log, live updates on every open page, single sign-on, and themes.

## Next

Each of these is a module, so a lab that doesn't run it never sees it.

- **Talos**: more than the versions Kubernetes reports: etcd members, Talos services, and upgrade progress, through the Talos API with a talosconfig.
- **Flux rollouts after a merge**: follow a pull request's revision until every Kustomization has applied it (see below).

## Later: changes through Git

Some of a lab's configuration lives in Git and is applied by tools such as OpenTofu, Ansible or Flux. Rackhand won't edit that in place, since the next apply would undo it. Instead:

1. A **GitHub** module connects to the repository that holds the configuration.
2. A change made in Rackhand, such as a new VLAN or a bigger volume, becomes a branch with the edited files and opens a pull request, linked from the page where you made it.
3. Rackhand follows the pull request: its checks and the plan its CI posts, review, and merge.
4. After the merge it follows the rollout: the OpenTofu apply run, then Flux reconciling the new revision, until what's running matches. A rollout that fails shows on Home like a service that's down.

Each module says which of its settings Git owns, so the page shows "change through a pull request" instead of a save button, and nothing Git owns is ever written directly.
