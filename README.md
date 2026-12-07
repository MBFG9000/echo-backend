# Echo

Echo is an open-source anonymous microblogging platform: short posts, replies, reactions, realtime feeds, and moderation — without email, phone, or legal identity.

| Part | Repository |
|---|---|
| Backend API (this repo) | [MBFG9000/echo-backend](https://github.com/MBFG9000/echo-backend) |
| Web client | [ranzai32/echo-frontend](https://github.com/ranzai32/echo-frontend) |

Stack: Go API, PostgreSQL, Redis, JWT anonymous sessions, Angular frontend. Layering: handler → service → repository.

## Problem and solution

**Problem.** Public discussion often forces a trade-off: speak with a real identity and risk harassment or retaliation, or stay silent. Commercial social networks collect identity and network data; many “anonymous” apps still log IPs, lack moderation, or are closed-source and hard to audit or self-host.

**Solution.** Echo issues a pseudonym and a short-lived session token on first use. People can publish, reply, react, and report harmful content. Operators get moderation tools (dismiss / hide / ban). The codebase refuses identity fields and strips client IP headers in the request path — see [docs/PRIVACY.md](docs/PRIVACY.md).

## Target users and value proposition

| Audience | Value |
|---|---|
| Students, journalists, activists, and residents who need a low-friction voice | Publish without creating an identity account |
| Communities and NGOs that want a self-hosted discussion space | Deploy under their own policy and moderation |
| Developers and digital-public-goods contributors | Inspect, fork, and improve a documented MIT-licensed stack |

**Value proposition:** safe-enough anonymity for public speech, with open code, privacy constraints, and moderation — not a black-box app store product.

## SDG alignment

| SDG | How Echo connects |
|---|---|
| **[SDG 16](https://sdgs.un.org/goals/goal16)** — Peace, justice and strong institutions | Supports free expression and access to information with pseudonymity; report/moderation flows support accountable community governance; privacy-by-design reduces unnecessary surveillance |
| **[SDG 9](https://sdgs.un.org/goals/goal9)** — Industry, innovation and infrastructure | Open, self-hostable digital infrastructure; reusable API + client for innovation in civic and educational deployments |

## DPG justification

Echo is designed toward [Digital Public Goods](https://digitalpublicgoods.net/) expectations:

| Principle | Echo |
|---|---|
| Relevance to SDGs | SDG 16 and SDG 9 (above) |
| Open source | MIT — [LICENSE](LICENSE) |
| Do no harm | [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md); product reports + admin actions; privacy rules in CONTRIBUTING |
| Privacy & security | No name/email/phone; IP forwarding headers removed; documented in [docs/PRIVACY.md](docs/PRIVACY.md) |
| Documentation | This README, [docs/USER_GUIDE.md](docs/USER_GUIDE.md), Swagger, CONTRIBUTING |
| Clear ownership | [OWNERS.md](OWNERS.md) |
| Scalability / reuse | Docker Compose, migrations, CI; anyone can deploy an instance |

This repository is a student open-source / DPG-oriented project: eligible patterns are implemented in code and docs; formal DPG Registry listing is a possible next step, not a claim of current certification.

## Market and competitor analysis

### Positioning

Echo sits between heavyweight federated networks and disposable anonymous apps:

```text
Identity-heavy          Lightweight anonymity         Closed anonymous apps
Mastodon / Bluesky  →   Echo (open, self-host)    →   Whisper-like / random chat
(account, federate)     (pseudonym session, MIT)      (opaque, often no self-host)
```

| Product | Relation to Echo |
|---|---|
| Twitter/X, Instagram | Strong identity/network graph; not privacy-first |
| Mastodon / ActivityPub | Open and self-hostable, but identity and federation complexity |
| Reddit (throwaways) | Pseudonyms exist, but email/phone and commercial tracking remain |
| Closed “anonymous” apps | Similar UX promise, weak auditability and portability |

Echo’s niche: **open-source, self-hostable, identity-minimal microblogging with moderation**, for education and civic use — not a global ad network.

### SWOT

| | Helpful | Harmful |
|---|---|---|
| **Internal** | **S:** Privacy-first design, MIT, Docker, moderation API, realtime feed, documented API | **W:** Small team; no federation yet; anonymity can be abused without active moderation |
| **External** | **O:** DPG / civic tech interest; university and NGO self-hosting; contributor roadmap | **T:** Spam/abuse at scale; comparison to large social networks on features; legal pressure on anonymous speech platforms |

## Prerequisites

- Go 1.25
- Docker

## Quick start (local `go run`)

Recommended for day-to-day development: DB/Redis in Docker, API on the host.

```bash
git clone https://github.com/MBFG9000/echo-backend
cd echo-backend
cp .env.example.localhost .env
cp docker-compose.override.example.yml docker-compose.override.yml
docker compose up -d postgres redis
docker compose run --rm migrate
go run ./cmd/server
```

API base URL: http://localhost:8080

Check health:

```bash
curl http://localhost:8080/health
```

If the service does not respond: confirm Docker is running, run `docker compose ps` and `docker compose logs`, and verify `.env`.

Optional Swagger UI (expects the server above on :8080):

```bash
docker compose up -d swagger-ui
```

Swagger UI: http://localhost:8081

## Quick start (full Docker stack)

Runs the API in a container instead of `go run`:

```bash
cp .env.example .env
docker compose up -d
docker compose run --rm migrate
```

API base URL: http://localhost:8080  
Swagger UI: http://localhost:8081

Do not run `go run` and `docker compose up app` at the same time — both use port 8080.

Set `APP_PUBLIC_URL` in `.env` to your public frontend origin (no trailing slash). It is used for `GET /posts/:id/share` links and must match the URL users open in the browser (e.g. `http://your-host:8081` on VPS).

Admin panel credentials (required for `/auth/admin/login` and the frontend `/admin` UI):

- `ADMIN_USERNAME` — login name (default `admin`)
- `ADMIN_PASSWORD` — set a strong value in production; login fails if empty
- `ADMIN_USER_ID` — stable UUID for the admin user row (default `00000000-0000-0000-0000-000000000001`)

## Swagger docs

The API serves the OpenAPI spec at `GET /swagger/doc.json`; the `swagger-ui` service renders it on port 8081. Regenerate the spec after changing handler annotations:

```bash
go install github.com/swaggo/swag/cmd/swag@v1.16.3
swag init -g cmd/server/main.go -o docs
```

## Frontend (web UI)

See [echo-frontend](https://github.com/ranzai32/echo-frontend):

```bash
git clone https://github.com/ranzai32/echo-frontend
cd echo-frontend
npm install
npm start
```

Point the client at the API (`environment.ts` / production env). Admin UI: `/admin/login` (credentials from backend `ADMIN_USERNAME` / `ADMIN_PASSWORD`).

End-user flows (session, feed, posts, reports, notifications): [docs/USER_GUIDE.md](docs/USER_GUIDE.md).

## Production-oriented features

| Feature | Endpoint / header | Notes |
|---|---|---|
| Prometheus metrics | `GET /metrics` | `http_requests_total`, latency histogram, `ws_connections_active`, `rate_limit_hits_total` |
| Request tracing | `X-Request-ID` | Echoed in response; included in structured logs |
| Idempotent creates | `Idempotency-Key: <uuid>` | `POST /posts`, `POST /posts/:id/replies` — 24h Redis cache |
| Full-text search | `POST /posts/search` | PostgreSQL `tsvector` + GIN (migration `000005`) |
| Transactional outbox | internal | New posts → `outbox_events` → worker → WebSocket broadcast |
| Feed caching | `GET /feed/latest` | `ETag` / `If-None-Match` → `304` when unchanged |

```bash
curl -s http://localhost:8080/metrics | head
curl -sI -H 'If-None-Match: W/"abc"' 'http://localhost:8080/feed/latest?limit=20'
```

## Architecture

```text
Client (Angular)
    |
    v
Gin Router
    |
    +--> Middleware (CORS, request ID, request log, metrics, auth, rate limit, idempotency, no-IP)
    |
    v
Handlers → Services → Repositories → PostgreSQL
                |            |
                |            +--> outbox_events → worker → WebSocket hub
                +--> Redis (sessions, feed cache, rate limit, idempotency)
```

## API endpoints

| Method | Path | Auth | Description |
|---|---|---|---|
| GET | /metrics | No | Prometheus metrics |
| GET | /health | No | Service health with DB and Redis checks |
| GET | /swagger/doc.json | No | OpenAPI spec |
| POST | /auth/register | No | Create anonymous session and return JWT + pseudonym |
| POST | /auth/refresh | No | Rotate JWT (Bearer header or token in body) |
| POST | /auth/admin/login | No | Admin login with username/password; returns admin JWT |
| POST | /posts | Yes | Create post (JSON or multipart with optional file) |
| GET | /posts/:id | No | Get post by ID |
| POST | /posts/get | No | Get post by ID (legacy JSON body: `id`) |
| GET | /posts/:id/share | No | Get canonical share URL for a post |
| GET | /posts/attachments/:id | No | Download post attachment |
| POST | /posts/search | No | Search posts by content or pseudonym |
| DELETE | /posts/:id | Yes | Delete own post |
| POST | /posts/delete | Yes | Delete own post (legacy JSON body: `id`) |
| GET | /posts/:id/replies | No | List post replies |
| POST | /posts/:id/replies | Yes | Create reply to post |
| POST | /posts/replies/create | Yes | Create reply (legacy; optional `parentReplyId`) |
| POST | /posts/replies/list | No | List post replies (legacy JSON body: `postId`) |
| POST | /posts/replies/update | Yes | Edit own reply |
| POST | /posts/replies/delete | Yes | Delete own reply |
| POST | /posts/:id/react | Yes | Upvote or downvote post |
| DELETE | /posts/:id/react | Yes | Remove own reaction on post |
| POST | /posts/replies/:replyId/react | Yes | Upvote or downvote reply |
| DELETE | /posts/replies/:replyId/react | Yes | Remove own reaction on reply |
| POST | /posts/replies/react | Yes | Upvote or downvote reply (legacy JSON body) |
| POST | /posts/react | Yes | Upvote or downvote post (legacy JSON body: `postId`) |
| POST | /posts/:id/report | Yes | Report post for moderation |
| POST | /posts/report | Yes | Report post (legacy JSON body: `postId`) |
| GET | /feed/latest | No | Latest feed with cursor pagination (`ETag` / `304`) |
| POST | /feed/latest | No | Latest feed (legacy JSON body) |
| GET | /feed/trending | No | Trending feed |
| POST | /feed/trending | No | Trending feed (legacy JSON body) |
| GET | /notifications | Yes | List your activity, newest first |
| GET | /notifications/unread-count | Yes | Count your unread notifications |
| POST | /notifications/read | Yes | Mark one of your notifications as read |
| POST | /notifications/read-all | Yes | Mark all your notifications as read |
| GET | /ws/feed | No | Realtime feed websocket |
| POST | /admin/reports/list | Admin | List open moderation reports |
| POST | /admin/reports/action | Admin | Resolve report with dismiss/hide/ban |

See the [Activity notifications API guide](docs/USER_GUIDE.md#activity-notifications) for pagination and request formats.

## Migrations

```bash
docker compose run --rm migrate
```

## How to contribute

Contributions follow [CONTRIBUTING.md](CONTRIBUTING.md) and [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

- Use the [GitHub issue templates](https://github.com/MBFG9000/echo-backend/issues/new/choose) to report bugs or request features.
- Follow the [security policy](SECURITY.md) to report vulnerabilities privately.
- Dependabot checks Go modules and GitHub Actions dependencies weekly.

1. Fork or branch from `main`.
2. Keep handler → service → repository boundaries.
3. Do not add identity fields or client IP logging ([docs/PRIVACY.md](docs/PRIVACY.md)).
4. Run `go vet`, `staticcheck`, and `go test` (see CI).
5. Open a pull request describing the user-visible effect.

Suggested starter work (open for any contributor):

- Profile API (`/users/me/posts`) instead of client-side feed filtering
- Edit own posts; content-warning flags
- i18n (EN / RU / KK) on the frontend
- Accessibility pass (ARIA, focus states)
- Playwright smoke tests (register → post → reply → report)

## Diagrams (draw.io)

Editable diagrams for architecture, product logic, and course framing. Open in [diagrams.net](https://app.diagrams.net/) or the VS Code / Cursor Draw.io extension.

| Diagram | File |
|---|---|
| System architecture | [docs/diagrams/architecture.drawio](docs/diagrams/architecture.drawio) |
| End-user flow | [docs/diagrams/user-flow.drawio](docs/diagrams/user-flow.drawio) |
| Anonymous session lifecycle | [docs/diagrams/auth-session.drawio](docs/diagrams/auth-session.drawio) |
| Report & moderation | [docs/diagrams/moderation-flow.drawio](docs/diagrams/moderation-flow.drawio) |
| Privacy: stored vs refused | [docs/diagrams/privacy-data.drawio](docs/diagrams/privacy-data.drawio) |
| Deployment (Compose / VPS) | [docs/diagrams/deployment.drawio](docs/diagrams/deployment.drawio) |
| Market positioning | [docs/diagrams/market-positioning.drawio](docs/diagrams/market-positioning.drawio) |
| SWOT | [docs/diagrams/swot.drawio](docs/diagrams/swot.drawio) |
| SDG 16 + 9 & DPG principles | [docs/diagrams/sdg-dpg.drawio](docs/diagrams/sdg-dpg.drawio) |

For the written report, export any diagram as PNG/SVG from diagrams.net (File → Export).

## Documentation

- [User guide](docs/USER_GUIDE.md)
- [Privacy and data security](docs/PRIVACY.md)
- [Diagrams](docs/diagrams/)
- [Contributing](CONTRIBUTING.md)
- [Code of Conduct](CODE_OF_CONDUCT.md)
- [Ownership](OWNERS.md)

## License

Echo is released under the [MIT License](LICENSE).

MIT allows use, copy, modification, distribution, and sublicense, commercial or private, provided the copyright and permission notice are kept. The software is provided without warranty. Copyright is held by the Echo student team — see [OWNERS.md](OWNERS.md). Choosing MIT keeps the project easy to adopt as a digital public good while remaining clearly open source.

## Team members and roles

### Course team (SIS final project)

| Name | GitHub | Role |
|---|---|---|
| Alikhan Makymov | [ranzai32](https://github.com/ranzai32) | Frontend lead / product |
| Aldiyar Bakhtiyaruly | [aldiyarbakhtiyaruly](https://github.com/aldiyarbakhtiyaruly) | Fullstack |

### Additional contributors

People who contributed in related coursework / earlier semester work on the same codebase (not the SIS final-project grading team):

| Name / identity | GitHub |
|---|---|
| Mirkhat Kuljatayev | [MBFG9000](https://github.com/MBFG9000) |
| t0len | [t0len](https://github.com/t0len) |
| Estiyar | — |

Maintainers listed for stewardship of this repository: [OWNERS.md](OWNERS.md).

## AI usage disclosure

[Claude](https://claude.ai/) was used as a supporting tool for:

- structuring and drafting README / documentation wording aligned with DPG and SDG framing;
- clarifying open-source and licensing explanations;
- coding assistance and refactor hints during development.

Project concept, architecture choices, implementation, analysis (problem, SWOT, positioning), and final editorial decisions were made by the team. AI output was reviewed and adapted; it was not submitted as an unedited final answer.
