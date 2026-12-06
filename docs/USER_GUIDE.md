# Echo user guide

Echo is an anonymous microblogging API. A client creates a session, receives a pseudonym and a token, then publishes short posts, replies, and votes. No account form is required.

Base URL for a local run: `http://localhost:8080`.

Start the service with the steps in [README.md](../README.md).


## Getting started with the API

Follow these steps to interact with Echo:

1. Start the backend using the README instructions.
2. Check the server status with `GET /health`.
3. Create an anonymous session using `POST /auth/register`.
4. Copy the JWT token from the response.
5. Use the token in the `Authorization: Bearer <token>` header.
6. Create a post using `POST /posts`.
7. Read public posts using `POST /feed/latest`.

### Authentication notes

- Public endpoints do not require authentication.
- Protected endpoints require a valid bearer token.
- Sessions expire after the configured JWT lifetime.
- Refreshing a session invalidates the previous token.

See the examples below for request formats.


## Create a session

`POST /auth/register` takes an empty body. The response contains a bearer token and a generated pseudonym such as `lunar-fox-482`. Send the token on later requests as `Authorization: Bearer <token>`.

```bash
curl -s -X POST http://localhost:8080/auth/register
```

Refresh a live session with the current token. The previous token stops working after a successful refresh.

```bash
curl -s -X POST http://localhost:8080/auth/refresh \
  -H "Content-Type: application/json" \
  -d "{\"token\":\"<token>\"}"
```

Sessions expire. The default lifetime is 24 hours (`JWT_TTL`).

## Read the feed

Latest posts use cursor pagination. Trending posts are ordered by score.

```bash
curl -s -X POST http://localhost:8080/feed/latest \
  -H "Content-Type: application/json" \
  -d "{\"limit\":20}"

curl -s -X POST http://localhost:8080/feed/trending \
  -H "Content-Type: application/json" \
  -d "{\"limit\":20}"
```

Fetch one post or its replies without a token:

```bash
curl -s -X POST http://localhost:8080/posts/get \
  -H "Content-Type: application/json" \
  -d "{\"id\":\"<post-id>\"}"

curl -s -X POST http://localhost:8080/posts/replies/list \
  -H "Content-Type: application/json" \
  -d "{\"postId\":\"<post-id>\",\"limit\":20}"
```

`GET /ws/feed` is a WebSocket of new public posts. `GET /health` reports whether PostgreSQL and Redis respond.

## Write

These routes require the bearer token. Post and reply text must be 1 to 280 characters after trimming.

```bash
curl -s -X POST http://localhost:8080/posts \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d "{\"content\":\"Hello from Echo\"}"

curl -s -X POST http://localhost:8080/posts/replies/create \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d "{\"postId\":\"<post-id>\",\"content\":\"A reply\"}"

curl -s -X POST http://localhost:8080/posts/react \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d "{\"postId\":\"<post-id>\",\"kind\":\"upvote\"}"
```

`kind` is `upvote` or `downvote`. Delete only a post created by the same session:

```bash
curl -s -X POST http://localhost:8080/posts/delete \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d "{\"id\":\"<post-id>\"}"
```

## Activity notifications

Activity contains upvotes and replies from other anonymous sessions on your posts. You receive at most one upvote notification per actor and post, even if the actor changes their vote and upvotes again. Each reply creates its own notification. Activity starts with interactions made after the migration.

Send `Authorization: Bearer <token>` to all of these endpoints.

| Method | Path | Request | Response |
|---|---|---|---|
| GET | `/notifications` | Optional `limit` (1–100, default 20) and `cursor` query parameters | `{"notifications":[...],"nextCursor":"..."}` |
| GET | `/notifications/unread-count` | No body | `{"unreadCount":2}` |
| POST | `/notifications/read` | `{"id":"<notification-id>"}` | `{"ok":true}` |
| POST | `/notifications/read-all` | No body | `{"ok":true}` |

Pass `nextCursor` back as `cursor` to request older items. An empty cursor in the response means there are no more pages. Results are sorted newest first. The list and unread count exclude hidden and deleted posts.

Each item contains `id`, `type` (`upvote` or `reply`), `actorPseudonym`, `postId`, `postPreview` (up to 140 characters), `createdAt` (RFC 3339), and `read`. Use `postId` with `POST /posts/get` to open the related post.

Read operations are idempotent. An unknown notification ID or an ID belonging to another session returns HTTP 404. Requests without a valid session return HTTP 401.

Run `python3 scripts/check_notifications.py` against a disposable local server with migrations applied to exercise the API. Set `BASE_URL` to use a different local port.

## Report a post

Any signed-in session can file one report per post. The reason is 1 to 500 characters.

```bash
curl -s -X POST http://localhost:8080/posts/report \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d "{\"postId\":\"<post-id>\",\"reason\":\"Harassment\"}"
```

When distinct reporters reach `MODERATION_AUTO_HIDE_THRESHOLD` (default 3), the post is hidden from public reads.

## Moderation

Admin routes require a session whose user is marked admin. Actions are `dismiss`, `hide`, and `ban`. `hide` and `ban` hide the post. `ban` also deletes the author session in Redis.

```bash
curl -s -X POST http://localhost:8080/admin/reports/list \
  -H "Authorization: Bearer <admin-token>" \
  -H "Content-Type: application/json" \
  -d "{\"limit\":20,\"offset\":0}"

curl -s -X POST http://localhost:8080/admin/reports/action \
  -H "Authorization: Bearer <admin-token>" \
  -H "Content-Type: application/json" \
  -d "{\"reportId\":\"<report-id>\",\"action\":\"hide\",\"note\":\"Breaks the code of conduct\"}"
```

## Privacy expectations for users

The API does not ask who you are. It stores the pseudonym, the post text, and a session secret. Details of what is stored, and what operators must configure, are in [PRIVACY.md](PRIVACY.md).
