# echo-backend

Echo backend is an anonymous microblogging API for posts, replies, reactions, realtime feed updates, and moderation workflows. It uses JWT-based anonymous sessions, PostgreSQL for persistence, and Redis for sessions, caching, and rate limiting. The codebase follows handler → service → repository layering for clear boundaries.

## Prerequisites

- Go 1.22
- Docker

## Quick start

```bash
git clone https://github.com/MBFG9000/echo-backend
cd echo-backend
cp .env.example .env
docker compose up -d
go run ./cmd/server
```

API base URL: http://localhost:8080


## Verify the server

After starting the application, open another terminal and check the health endpoint:

```bash
curl http://localhost:8080/health
```

This endpoint checks the availability of PostgreSQL and Redis.

If the service is not responding:
1. Make sure Docker is running.
2. Check the containers with `docker compose ps`.
3. Review container logs with `docker compose logs`.
4. Check that your `.env` file contains the required configuration.


## Architecture (ASCII)

```text
Client
    |
    v
Gin Router
    |
    +--> Middleware (CORS, request log, auth, rate limit)
    |
    v
Handlers
    |
    v
Services
    |
    +--> Redis (sessions, feed cache, rate limit)
    |
    v
Repositories
    |
    v
PostgreSQL
```

## API endpoints

| Method | Path | Auth | Description |
|---|---|---|---|
| GET | /health | No | Service health with DB and Redis checks |
| POST | /auth/register | No | Create anonymous session and return JWT + pseudonym |
| POST | /auth/refresh | No | Rotate JWT for current session (token in body) |
| POST | /posts | Yes | Create post (max 280 chars) |
| POST | /posts/get | No | Get post by ID |
| POST | /posts/delete | Yes | Delete own post |
| POST | /posts/replies/create | Yes | Create reply to post |
| POST | /posts/replies/list | No | List post replies |
| POST | /posts/react | Yes | Upvote or downvote post |
| POST | /posts/report | Yes | Report post for moderation |
| POST | /feed/latest | No | Latest feed with cursor pagination |
| POST | /feed/trending | No | Trending feed |
| GET | /ws/feed | No | Realtime feed websocket |
| POST | /admin/reports/list | Admin | List open moderation reports |
| POST | /admin/reports/action | Admin | Resolve report with dismiss/hide/ban |

## Migrations

```bash
docker compose run --rm migrate
```

## Documentation

- [User guide](docs/USER_GUIDE.md) — sessions, feeds, posts, reports, and moderation
- [Privacy and data security](docs/PRIVACY.md) — stored data, IP handling, and operator duties
- [Contributing](CONTRIBUTING.md) — setup, checks, and review rules
- [Code of Conduct](CODE_OF_CONDUCT.md)
- [Ownership](OWNERS.md)

## License

Echo is released under the [MIT License](LICENSE). Copyright is held by the Echo student team. See [OWNERS.md](OWNERS.md).
