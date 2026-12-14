# Self-hosting

Rackhand is one Go binary with its pages compiled in. It stores everything in SQLite by default, so a single container and a volume are enough. It can run in the cluster it watches, but keep your outage alerts somewhere else: when the cluster is down, so is Rackhand.

## Docker

```sh
docker compose up -d
```

Open http://localhost:8000. The first visit makes the first login and the first site. After that, the setup screen is closed and new logins are added under **Settings**.

The image is `ghcr.io/hudsonville-digital-foundry/rackhand:main`, rebuilt on every push to `main`. The container keeps its database and app key in `/app/storage`, so keep that volume.

The container runs as an unprivileged user, ID 10001 in group 10001. A volume made by an older image is owned by root, so give it to that user once: `docker compose run --rm --user root --entrypoint chown app -R 10001:10001 /app/storage`. In Kubernetes, set `runAsNonRoot: true` and `fsGroup: 10001` in the pod's security context so the volume is writable.

To bring your links over from Homepage, run the import inside the container: `docker compose exec -T app rackhand services:import - < services.yaml`, or in Kubernetes `kubectl exec -i deploy/rackhand -- rackhand services:import - < services.yaml`. Services already on Home are skipped, so running it twice is safe.

## Settings

| Variable | Default | What it does |
| --- | --- | --- |
| `APP_URL` | `http://localhost:8000` | The address people use. Links and OAuth for AI connections use it. |
| `APP_KEY` | generated into the volume | Encrypts sessions and module keys. Commands run with `docker exec` or `kubectl exec` use the saved key too. Set it yourself if the volume might not survive a redeploy. |
| `DATABASE_URL` | `sqlite:storage/app/rackhand.sqlite` | A SQLite file, or `postgres://user:password@host/rackhand` for PostgreSQL. |
| `TRUSTED_PROXIES` | empty | The reverse proxy's addresses or networks, so the app sees https. |
| `RACKHAND_MCP_URL` | empty | A second address that serves only the AI connection endpoints. See [AI connections](ai.md). |
| `RACKHAND_OIDC_ISSUER` | empty | Turns on single sign-on. See below. |
| `RACKHAND_THEME_CSS` | empty | A CSS file that restyles Rackhand. See [Themes](themes.md). |
| `RACKHAND_THEME_ASSETS` | empty | A folder of fonts and images the theme uses, served at `/theme/assets/`. |
| `MAIL_MAILER` | `log` | `smtp` sends password reset links. |
| `SEED_DEMO_DATA` | `false` | Loads a sample lab on first start (`demo@rackhand.test`, password `password1234`). |

## Single sign-on with Pocket ID

Rackhand can sign people in through [Pocket ID](https://pocket-id.org) or any other OpenID Connect provider.

1. In Pocket ID, add an OIDC client named Rackhand with the callback URL `https://<your Rackhand address>/login/sso/callback`. Leave PKCE on.
2. Set `RACKHAND_OIDC_NAME` (such as `Pocket ID`), `RACKHAND_OIDC_ISSUER`, `RACKHAND_OIDC_CLIENT_ID` and `RACKHAND_OIDC_CLIENT_SECRET`, and restart.

Single sign-on only signs in logins that already exist. The first time, it matches by email address when the provider says the address is verified; anyone can also link their login from **Settings**.

Keep a password on at least one login. If Rackhand runs in the same cluster as your identity provider, the password is how you get in while that provider is down.

## Behind a reverse proxy

Terminate TLS at the proxy, point it at port 8000, and set `APP_URL` to the https address and `TRUSTED_PROXIES` to the proxy's network. Health checks can use `/up`.

## Backups

On SQLite, `rackhand backup /path/to/copy.sqlite` writes a complete copy while the app runs, for your backup tool to pick up. Back up the copy and the app key, never the live database file. On PostgreSQL, use `pg_dump`.

## Running from source

```sh
cp .env.example .env
go run . key:generate
npm install && npm run build
go run . migrate
go run . serve
```
