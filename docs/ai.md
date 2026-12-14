# AI connections

Rackhand is an MCP server, so Claude or another MCP client can read the lab and plan changes with you: "where does a 2U NAS fit in the main rack?", "which host runs the most services?", "add the mini rack and move the edge switch into it". The tools act as the person who connected them.

## Connecting Claude

Open **Settings**, then **AI connections**, and copy the MCP server address (your Rackhand address plus `/mcp`). In Claude, add a custom connector with that address and sign in when asked. Clients that take a header instead, such as Claude Code, can use a personal token from the same page, sent as `Authorization: Bearer <token>`.

## Keeping Rackhand private

claude.ai and the Claude apps reach MCP servers from Anthropic's servers, so they need an address on the internet. To connect them without making the whole app public, set `RACKHAND_MCP_URL` to a second https address that reaches the same Rackhand through a tunnel or proxy. At that address Rackhand answers only `/mcp`, the OAuth metadata under `/.well-known/`, `/oauth/register` and `/oauth/token`; everything else is a 404. People still sign in and approve the connection at `APP_URL`, so add the connector from a browser that can reach it.

## Tools

| Tool | What it does |
| --- | --- |
| `sites_list`, `sites_create`, `sites_update`, `sites_delete` | Places with their own racks. |
| `racks_list`, `racks_get`, `racks_create`, `racks_update`, `racks_delete` | Racks with their height in units and width. `racks_get` draws the layout: every device by unit, and the free units. |
| `devices_list`, `devices_create`, `devices_update`, `devices_delete` | Hardware, where it's mounted, its power draw and ports. Rackhand refuses a device that overlaps another. |
| `devices_list_faceplates` | The faceplates a device can be drawn with, and the ports each comes with. Pass a key as `faceplate` to `devices_create` or `devices_update`. |
| `ports_list`, `ports_create`, `ports_add_from_faceplate`, `ports_update`, `ports_delete` | The ports on each device. `ports_list` is the wiring diagram: every port with the cable in it and the device and port at the other end. `ports_create` adds one port, or a numbered run such as eth0 to eth3. |
| `cables_list`, `cables_create`, `cables_update`, `cables_delete` | Cables from port to port. On a device with recorded ports, a cable's port has to be one of them. |
| `services_list`, `services_create`, `services_update`, `services_delete`, `services_import` | What the lab runs, the device each runs on, and a Homepage `services.yaml` import. |
| `checks_run` | Checks every service now (with the Status checks module on). |
| `proxmox_status`, `proxmox_power` | Proxmox nodes and guests with their state and load, and start, shut down, reboot or stop a guest (with the Proxmox module on). |
| `truenas_status`, `truenas_scrub`, `truenas_replicate` | TrueNAS pools, snapshot and replication tasks and alerts, and starting a scrub or a replication now (with the TrueNAS module on). |
| `unifi_status`, `unifi_restart`, `unifi_power_cycle` | UniFi devices, ports, clients and the cable check, and restarting a device or power-cycling a PoE port (with the UniFi module on). |
| `kubernetes_status`, `kubernetes_restart`, `kubernetes_reconcile` | Nodes with Talos versions, workloads and Flux, and restarting a workload or reconciling a Kustomization or HelmRelease (with the Kubernetes module on). |
| `backups_list`, `backups_run` | Backup CronJobs with their last success and result, and running one now (with the Backups module on). |
| `alerts_list`, `alerts_silence` | What's firing in Alertmanager, and silencing one alert for a while (with the Alerts module on). |
| `notifications_status`, `notifications_send_test`, `notifications_remove_device` | Your devices with phone notifications on and the problems already sent, a test push, and stopping pushes to a device (with the Phone notifications module on). Turning a device on happens in its own browser. |
| `modules_list`, `modules_update` | Turn modules on or off and save their settings. Secrets are never read back. |
| `theme_get`, `theme_update`, `audit_list` | The title and custom CSS, and who changed what. |

Every change through a tool shows in the **Audit log** marked as AI, and open pages update right away.
