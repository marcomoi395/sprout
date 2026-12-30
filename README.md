# Sprout

Learn English vocabulary with spaced repetition. The interface is in Vietnamese.

- `backend/`: Go with pgx, scs (sessions stored in Postgres), golang-migrate, nosurf, alice, validator and go-fsrs.
- `frontend/`: Next.js. Every `/api/*` request is proxied to the backend.

## Run

You need Go, Node.js and Docker.

```sh
docker compose up -d --wait                  # Postgres on localhost:5433
cd backend && go run .                       # API on localhost:8080, runs migrations on start
cd frontend && npm install && npm run dev    # http://localhost:3000
```

The last two commands each need their own terminal.

## Test

```sh
cd backend && go test ./...                  # needs Postgres running
cd frontend && npm run lint && npm run build
```

## Configuration

| Environment variable | Default | Notes |
|---|---|---|
| `DATABASE_URL` | `postgres://sprout:sprout@localhost:5433/sprout` | |
| `APP_ORIGIN` | `http://localhost:3000` | Public URL of the frontend. With `https://`, cookies are marked `Secure`. |
| `APP_TIMEZONE` | `Asia/Ho_Chi_Minh` | Decides when a new study day starts. |
| `ADDR` | `localhost:8080` | Backend listen address. |
| `API_URL` (frontend) | `http://127.0.0.1:8080` | Read at `next build` time. |

The database password in `compose.yaml` is for local development only.

## Review queue

Cards are served in an Anki-like order:

1. Learning cards that are due
2. Review cards due today
3. New cards, up to 20 per day
4. Learning cards that are not due yet

FSRS schedules each card (`backend/review.go`). Press Space to show the answer and 1–4 to rate it.

## Migrations

Add a pair of files, `NNNNNN_name.up.sql` and `NNNNNN_name.down.sql`, to `backend/migrations/`.
They are embedded in the binary and applied when the server starts.
