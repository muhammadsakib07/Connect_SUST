# ConnectSUST — Current Architecture

This document describes the implementation currently in the repository, not a future-state design.

## System overview

ConnectSUST is a React single-page application backed by a Go REST API and PostgreSQL. The Go API is a single process; the browser communicates with it over JSON HTTP requests. Vite serves the frontend during local development and produces static build assets.

```mermaid
flowchart LR
    U[Student or visitor] --> F[React frontend]
    F -->|JSON REST API| A[Go net/http API]
    A --> H[Handlers and middleware]
    H --> D[(PostgreSQL)]
    F -->|Static public assets| P[Vite dev server or built assets]
```

## Repository structure

```text
backend/
  cmd/api/             API entry point
  internal/config/     Environment configuration
  internal/database/   PostgreSQL connection pool
  internal/handlers/   HTTP handlers and handler tests
  internal/middleware/ Authentication, logging, and rate limiting
  internal/routes/     HTTP route registration and CORS
  migrations/          Ordered SQL schema changes
frontend/
  public/images/       Static images, including the SUST campus photo
  src/
    components/        Landing page, feed, auth, profile, and interactions
    lib/api.js         Shared API client and token storage
    App.jsx            Application and dashboard state
    main.jsx           React application entry point
docs/                  Project documentation
scripts/check.sh       Repository verification script
dev.sh                 Starts the local API and frontend together
```

There are no implemented model, repository, or service layers in the tracked backend. Database queries are issued by handlers.

## Frontend

- `src/main.jsx` mounts the React application. `App.jsx` controls the public landing page, authentication view, and authenticated dashboard state.
- Components cover the feed, post creation, comments, likes, notifications, profile, and authentication.
- `src/lib/api.js` is the shared fetch client. It uses `VITE_API_URL` when set and otherwise calls `http://localhost:8080/api/v1`. Post descriptions are limited to 10,000 Unicode code points in the create and edit forms.
- The client stores the bearer token in browser `localStorage` and includes it on authenticated API requests.
- Styling is regular CSS. The current source does not use a React Router route tree or Tailwind directives.
- Files under `frontend/public/` are served as static assets. The landing page references `/images/sust-campus.png`.

Unauthenticated visitors see the public landing page. Feed browsing, search, category filtering, and paginated results are shown in the authenticated dashboard. The current UI also supports post creation and management, comments, likes, profile management, and notifications. The landing page uses a static campus image at `/images/sust-campus.png`. There is no image-upload endpoint or frontend upload flow. The database schema has a `post_images` table, but that table alone does not provide upload functionality.

## Backend

- `cmd/api/main.go` loads configuration, validates that `JWT_SECRET` is at least 32 characters, connects to PostgreSQL, and starts the HTTP server.
- The API uses Go's `net/http` server and route patterns. `internal/routes` registers endpoints and composes CORS, body-size limiting, and request logging middleware.
- Handlers in `internal/handlers` perform request handling and PostgreSQL queries through `pgx`.
- Middleware validates bearer JWTs, applies role checks, logs requests, and rate-limits registration and login.
- CORS allows `http://localhost:5173` and `http://localhost:5174` by default; `CORS_ORIGIN` can override the comma-separated allowed origins.

The API is rooted at `/api/v1`. Implemented endpoint groups include:

| Group | Examples |
|---|---|
| Health and authentication | `GET /health`, `POST /auth/register`, `POST /auth/login` |
| Users and profiles | `GET /me`, `/me/profile`, `/users/{username}` |
| Posts | Feed, individual posts, current-user posts, create/update/delete, status updates |
| Categories and discovery | Categories, category posts, search, type filtering |
| Engagement | Comments and likes |
| Notifications | List, unread count, mark one or all as read |
| Administration | `GET /admin/check` (admin role required) |

Feed, search, category-post, current-user-post, and type-filter endpoints accept `limit` and `offset` pagination parameters. The backend defaults to 20 results per page, allows a maximum page size of 50, and caps offsets at 10,000. Feed, search, and category-post responses include a `has_more` flag; current-user-post and type-filter responses currently do not.

Authentication uses signed JWT bearer tokens. The frontend stores the returned access token in `localStorage`; protected handlers validate the token and enforce role or ownership rules as implemented by the API.

## PostgreSQL and migrations

The schema is managed by SQL files in `backend/migrations/`, which must be applied in order:

1. `001_initial_schema.sql` creates users, categories, posts, post images, comments, likes, indexes, and initial categories.
2. `002_notifications.sql` creates notification records, indexes, and database triggers for post likes and comments.

The API does not include a migration runner. Apply these files once, in order, to a fresh PostgreSQL database before starting the API; the scripts are not idempotent.

## Configuration and local development

The backend loads `.env` from its current working directory through `godotenv`; `dev.sh` starts it from `backend/`.

| Variable | Component | Behavior |
|---|---|---|
| `DATABASE_URL` | Backend | Required PostgreSQL connection string |
| `JWT_SECRET` | Backend | Required signing secret; must contain at least 32 characters |
| `PORT` | Backend | Optional HTTP port; defaults to `8080` |
| `CORS_ORIGIN` | Backend | Optional comma-separated allowed origins; defaults to the two local Vite ports |
| `VITE_API_URL` | Frontend | Optional API base URL; defaults to `http://localhost:8080/api/v1` |

From the project root, `./dev.sh` starts the Go API and Vite development server. Frontend dependencies are described by `frontend/package.json` and `frontend/package-lock.json`. The frontend provides `dev`, `build`, `lint`, and `preview` scripts. Go tests are run with `go test ./...` from `backend/`; `scripts/check.sh` runs formatting, vet, build, tests, and the frontend build.

## Database-backed features and static assets

PostgreSQL stores user, category, post, comment, like, and notification data. The initial schema constrains user roles, post types, and post statuses, and seeds the initial category rows. The campus photograph is a static frontend asset; user-uploaded post images are not currently implemented.
