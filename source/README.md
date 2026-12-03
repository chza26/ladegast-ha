# Ladegast

Let guests charge their car at your home wallbox without giving them access to your [EVCC](https://evcc.io) instance.

<p align="center">
  <img src="docs/screenshots/guest-dashboard.png" alt="Guest dashboard with usage chart, sessions and settlements" width="62%">
  <img src="docs/screenshots/guest-mobile.png" alt="Guest dashboard on mobile" width="21%">
</p>
<p align="center">
  <img src="docs/screenshots/admin.png" alt="Admin panel: create and manage guests" width="86%">
</p>
<p align="center"><sub>Screenshots use demo data from the mock EVCC (<code>task evcc:mock</code>).</sub></p>

> **Disclaimer:** Ladegast is a hobby project. It comes with **no warranty** of any kind and no promise that it works, keeps working, or is secure for your setup. Use it at your own risk and check billing results yourself. It is not affiliated with EVCC.
>
> **Vibe-coded:** most of this code was written with AI assistance ("vibe coding") and only partly reviewed by hand. Read the code before you trust it with anything important.

## Roadmap

Current state: guests see their own sessions, energy (solar vs. grid), cost and settlements. Planned, roughly in order:

- [ ] **Charge mode switching for guests:** toggle between `smart` (solar surplus) and `now` (fast charge). The backend and UI component exist but the switch is disabled in the guest dashboard until the EVCC write call (`POST /api/vehicles/{name}/mode/{mode}`) is verified against a real EVCC setup.
- [ ] **Auto-reset to `smart`:** fast charge falls back to solar charging after a configurable time, so a forgotten `now` does not charge from the grid all week.
- [ ] **Admin login rate limit:** same lockout as the guest PIN. Less urgent now that [the admin area is local-only](#security).
- [ ] **Language:** the UI is German only today; add an English UI (language switch) and German versions of the new docs for the evcc docs listing.
- [ ] **Screenshot task:** one command (`task docs:screenshots`) to regenerate the README images from the mock EVCC.

Ideas and bug reports are welcome as GitHub issues.

## Goal

A home-wallbox owner runs EVCC. Guests occasionally charge there. Ladegast sits in front of EVCC and gives each guest a minimal, private view:

- **Usage insight:** sessions, energy (solar vs. grid), and cost over a selectable time range.
- **Battery-aware solar (optional):** with an InfluxDB v2 holding the battery SoC and a minimum SoC set in the admin area, PV energy charged while the house battery was below that level is billed at the grid rate.
- **Own tariffs:** cost is computed with per-guest solar/grid rates, not EVCC's tariff.

The owner (admin) manages guests and tariffs. Guests never see EVCC itself.

## How it works

1. Admin creates a guest: name, EVCC vehicle (picked from a suggestion list), rates, PIN.
2. Guest receives a personal one-time link plus PIN.
3. Guest opens the link, enters the PIN, and gets a dashboard for their own vehicle only.
4. Ladegast reads sessions live from EVCC, aggregates them, and applies the guest's rates.

**Vehicle suggestions:** the admin form suggests EVCC vehicles that are not yet assigned to a guest. They are derived from EVCC's charging sessions, so a vehicle only shows up in the admin panel after its first charging session. Before that, enter its EVCC name manually.

Admin can regenerate links, reset PINs, delete guests, and preview any guest's view.

## Architecture

```
Browser (Vue SPA) ──► Ladegast (Go binary, embeds SPA) ──► EVCC (REST API, API key)
                              │
                              └─► bbolt file (guests, admins, login rate limits)
```

| Part | Location | Role |
|---|---|---|
| HTTP server | `internal/httpserver` | Guest and admin APIs, sessions, SPA serving |
| EVCC client | `internal/evcc` | Fetch sessions, switch modes, aggregate |
| Store | `internal/store` | Persistent guests/admins, PIN rate limiting |
| Frontend | `web/` | Vue + Tailwind: guest dashboard, usage explorer, admin UI |
| Mock EVCC | `cmd/evccmock`, `dev/` | Fake EVCC with demo data for local development |

No charging data is stored; only Ladegast's own entities are persisted.

## Security

**Authentication**

- **Guest:** opens a personal link (`/public/l/<uuid>`) and enters a PIN. The PIN is stored as a bcrypt hash. Failed attempts are rate-limited per IP. On success a signed, `HttpOnly`, `SameSite=Strict` session cookie is issued; every further request is checked against that guest's ID. A guest can only see their own vehicle.
- **Admin:** username and password (bcrypt) via `/admin/login`, also cookie-based. Initial credentials come from environment variables on first start.
- **Revocation:** the admin can regenerate a link, reset a PIN, or delete a guest; the old link/PIN stops working immediately.

**Exposing the service**

The admin area is local-only by default: requests to `/admin/*` get a 404 unless they come directly from loopback, the LAN or Tailscale and carry no proxy headers (`X-Forwarded-For`, `CF-Connecting-IP`, ...). Traffic through a tunnel or reverse proxy therefore never reaches the admin area. `LADEGAST_ADMIN_ALLOW_REMOTE=true` disables this guard; then the infrastructure must block `/admin/*` itself.

```
Internet ──► reverse proxy ──► Ladegast
              /admin/* → 404      (admin only via LAN / VPN)
```

The proxy (Caddy, nginx, Traefik, ...) rejects the admin prefix and forwards everything else.

**Option: local service + cloud proxy**

Run Ladegast (and EVCC) at home, and a small cloud server as the public entry point, connected through a VPN such as Tailscale:

```
Guest ──► cloud server (reverse proxy, blocks /admin) ══ Tailscale ══► home: Ladegast ──► EVCC
Admin  ──► home network / Tailscale ──────────────────────────────────► Ladegast /admin
```

- No inbound ports opened at home; EVCC is never exposed.
- Only the cloud proxy can reach Ladegast over the VPN, and it only forwards the public part.
- The admin uses Ladegast directly from the home network or the VPN.

Details and a worked example: [DEPLOYMENT.md](DEPLOYMENT.md).

**No own server?** Not required. A tunnel such as Cloudflare Tunnel or Tailscale Funnel can publish Ladegast from your home network without router changes. Options, trade-offs and how to protect `/admin`: [HOSTING.md](HOSTING.md).

## Quick start

New to this? Follow the step-by-step guide: [GETTING-STARTED.md](GETTING-STARTED.md) (Docker, EVCC API key, public access, first guest). Developer setup:

```bash
cp .env.example .env     # fill in values, see schema/config.md
task web:install && task web:build
task run
```

For a demo without real EVCC: `task evcc:mock` and point `LADEGAST_EVCC_BASE_URL` at `http://localhost:7070` (see [dev/README.md](dev/README.md)).

Common tasks: `task test`, `task web:test`, `task check`, `task docker:build`.

## Further docs

- [GETTING-STARTED.md](GETTING-STARTED.md): setup guide for EVCC owners
- [HOSTING.md](HOSTING.md): making Ladegast reachable for guests (with or without own server)
- [DESIGN.md](DESIGN.md): architecture, data model, API routes, auth flow (German)
- [DEPLOYMENT.md](DEPLOYMENT.md): running the binary or Docker image (German)
- [schema/config.md](schema/config.md): environment variable reference

## License

[MIT](LICENSE). No warranty, see the disclaimer above.

## Versioning & releases

[Semantic Versioning](https://semver.org) driven by [Conventional Commits](https://www.conventionalcommits.org). Run `npm ci` once at the repo root to enable the `commit-msg` hook (husky + commitlint).

| Commit | Release |
| --- | --- |
| `fix: ...` | patch |
| `feat: ...` | minor |
| `feat!: ...` / `BREAKING CHANGE:` footer | major |
| `chore:` `docs:` `ci:` `test:` `refactor:` ... | none |

On every push to `main` CI runs [semantic-release](https://semantic-release.gitbook.io): it computes the next version from the commits since the last `v*` tag, updates `package.json`, `web/package.json` and `CHANGELOG.md` (committed back as `chore(release): x.y.z [skip ci]`), tags `vX.Y.Z`, creates the GitHub release and then builds the Docker image tagged `X.Y.Z`, `X.Y` and `latest`. No releasable commit, no new tag, no image. Use squash merges with a conventional PR title (PR titles are linted).

Preview locally: `npm run release:dry` (only meaningful on `main`).
