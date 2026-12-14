# Rackhand

One place to see and run your homelab. Rackhand puts every service you open each day on one page with whether it's up, plans your racks unit by unit with their power, services and cabling, and connects to the systems you run (Proxmox, TrueNAS, UniFi, Kubernetes) through modules you turn on only if you use them.

![The Rackhand rack planner: a 25U main rack and a planned 10-inch mini rack, with power and space per rack and how many services each device runs](docs/screenshots/racks.png)

Self-hosted with Docker, SQLite by default. Open source under the AGPL-3.0.

## Features

- **Home.** Every service as a tile, grouped, with search (press `/`) and up or down from the status checks. Paste your Homepage `services.yaml` to bring your links over, or run `rackhand services:import services.yaml`. Homepage icon names such as `grafana.png` and `mdi-server` carry over.
- **Rack planner.** Enter a rack's height in units and its width (19-inch or 10-inch), then click a unit to add a device or drag one to move it. Racks are drawn to scale on a surface you can scroll and zoom, and each device can get a faceplate: cloud-managed switches and gateways, patch and brush panels, servers with mesh or slatted bezels or open drive bays, switches, UPS and power strips. Front, rear and full-depth devices, power per rack, and which services run on which device. Mark racks, devices and cables as planned to lay out what you haven't bought yet.
- **Ports and wiring.** Each device records its ports (a faceplate brings its own), and every cable joins a port to a port with its kind and color. Click a port on a faceplate to cable it. The Wiring view draws every cable between the ports it joins.
- **Print sheets.** From the planner, print or save as PDF a landscape sheet per rack, with its front and rear drawn to scale, every device with its address and services, each device's ports and where they go, and a cable list with labels and a tick box for moving day. Letter or A4.
- **Sites.** Keep the main rack and a mini rack somewhere else apart.
- **Modules.** Turn integrations on and off. Their keys are stored encrypted and never shown again. Status checks, Proxmox, TrueNAS, UniFi, Kubernetes with Flux and Talos versions, backups and Alertmanager alerts ship now; the Talos API and pull-request changes are next ([roadmap](docs/roadmap.md)).
- **On your phone.** Install Rackhand to your Home Screen as an app, and turn on phone notifications to hear when a node, backup or service needs a look.
- **Works with Claude.** Every action is an MCP tool, so you can ask Claude where a new server fits or have it lay out the mini rack. Changes show in the audit log.
- **Yours to style.** Single sign-on with Pocket ID or any OpenID Connect provider, live updates on every open page, and themes that restyle everything from one CSS file.

Read [self-hosting](docs/self-hosting.md), [modules](docs/modules.md), [themes](docs/themes.md), and [AI connections](docs/ai.md).

## Quick start

```sh
docker compose up -d
```

Then open http://localhost:8000 and make the first login. Rackhand uses SQLite by default and PostgreSQL if you point `DATABASE_URL` at it.

## Development

Rackhand is built on [Laravel for Go](https://laravel.com/go) with Inertia, React, and Tailwind.

```sh
cp .env.example .env && go run . key:generate
npm install && npm run build
go run . migrate && go run . db:seed   # optional sample lab: demo@rackhand.test / password1234
go run . serve
```

Tests: `DATABASE_URL=sqlite:storage/test.sqlite go test ./...` (CI also runs them on PostgreSQL), `npm run types:check`, `npm run check`.

## How it's built

Rackhand is written with a lot of help from AI coding agents, mostly [Claude Code](https://claude.com/claude-code). A person decides what gets built, tries each change, and merges every pull request. CI runs the full test suite on SQLite and PostgreSQL for each pull request. If something in the code looks odd, a pull request that fixes it is welcome.

## Contributing and security

Send a pull request for bugs and small changes, written by you or your agent, and start a [discussion](https://github.com/Hudsonville-Digital-Foundry/rackhand/discussions) for anything big enough to talk over first, such as a new module. [CONTRIBUTING.md](CONTRIBUTING.md) explains how. Report a vulnerability privately as [SECURITY.md](SECURITY.md) describes, never in a public pull request.

## License

Rackhand is open source under the [GNU Affero General Public License v3.0](LICENSE) (AGPL-3.0). Copyright 2026 [Hudsonville Digital Foundry](https://hudsonvilledigital.com).

You can use, copy, change, and host it. If you change it and let people use your changed copy over a network, offer them its source code under the same license.
