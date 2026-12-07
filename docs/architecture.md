# ConnectSUST — Current Architecture

This document describes the implementation currently in the repository, not a future-state design.

## System overview

ConnectSUST is a React single-page application backed by a Go REST API and PostgreSQL. The Go API is a single process; the browser communicates over JSON HTTP requests and an authenticated WebSocket for live chat. Vite serves the frontend during local development and produces static build assets.

```mermaid
flowchart LR
    U[Student or visitor] --> F[React frontend]
    F -->|JSON REST API| A[Go net/http API]
    F -->|Ticket-authenticated WebSocket| A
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
- Components cover the feed, post creation, comments, likes, notifications, chat, profile, and authentication.
- `src/lib/api.js` is the shared fetch client. It uses `VITE_API_URL` when set and otherwise calls `http://localhost:8080/api/v1`. Post descriptions are limited to 10,000 Unicode code points in the create and edit forms.
- The client stores the bearer token in browser `localStorage` and includes it on authenticated API requests.
- Styling is regular CSS. The current source does not use a React Router route tree or Tailwind directives.
- Files under `frontend/public/` are served as static assets. The landing page references `/images/sust-campus.png`.

Unauthenticated visitors see the public landing page. Feed browsing, search, category filtering, and paginated results are shown in the authenticated dashboard. The UI also supports post creation and management, comments, likes, profile management, notifications, and student-to-student chat. Chat history is paginated, read markers update per conversation, and live messages use a short-lived one-use WebSocket ticket. The landing page uses a static campus image at `/images/sust-campus.png`. Post creation accepts up to five JPEG, PNG, or WebP images, each up to 5 MiB. Profile photos accept one JPEG, PNG, or WebP image up to 5 MiB. The Go API uploads both to Cloudinary and stores URLs in `post_images` or the existing `users.avatar_url` field; Cloudinary credentials are backend-only environment variables.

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
| Users and profiles | `GET /me`, `/me/profile`, `PUT /me/profile`, `POST`/`DELETE /me/profile/avatar`, `/users/{username}` |
| Posts | Feed, individual posts, current-user posts, create/update/delete, status updates; multipart image uploads on post creation |
| Categories and discovery | Categories, category posts, search, type filtering |
| Engagement | Comments and likes |
| Notifications | List, unread count, mark one or all as read |
| Chat | Conversation list/create, paginated message history, send/read endpoints, `POST /chat/ws-ticket`, and `GET /chat/ws` WebSocket |
| Administration | `GET /admin/check`, `/admin/overview`, `/admin/users`, `/admin/posts`, `/admin/posts/{id}`, `DELETE /admin/posts/{id}` (authenticated admin role required) |

Feed, search, category-post, current-user-post, and type-filter endpoints accept `limit` and `offset` pagination parameters. The backend defaults to 20 results per page, allows a maximum page size of 50, and caps offsets at 10,000. Feed, search, and category-post responses include a `has_more` flag; current-user-post and type-filter responses currently do not.

Authentication uses signed JWT bearer tokens. The frontend stores the returned access token in `localStorage`; protected handlers validate the token and check the user's current email, verification state, and role against PostgreSQL before enforcing role or ownership rules.

The admin dashboard provides platform counts, searchable user and post lists, post details, post hiding, and a view of existing categories. User suspension and announcements are not supported by the current schema and are not exposed as admin controls. Public registration always creates a student account; administrator roles are not self-selectable.

New registrations are restricted to normalized `@student.sust.edu` addresses. The API sends a cryptographically generated six-digit OTP, stores only its bcrypt hash, expires it after five minutes, and allows at most five verification attempts. Resending is limited to once per minute per account. Student login requires both `is_verified = true` and a SUST student email address. The only non-SUST login exception is the exact normalized Gmail address configured as `ADMIN_EMAIL`, and only when its database account is verified and has the `admin` role. Other Gmail addresses cannot register or log in. Existing accounts are not automatically trusted: users with an unverified legacy account can confirm their existing username and password, change the email to an accessible SUST student mailbox, and then complete OTP verification.

Authentication endpoints also include `POST /auth/verify-email`, `POST /auth/resend-otp`, and `POST /auth/migrate-email`. OTP values are delivered only through the configured SMTP connection and are never included in API responses or application logs.

## PostgreSQL and migrations

The schema is managed by SQL files in `backend/migrations/`, which must be applied in order:

1. `001_initial_schema.sql` creates users, categories, posts, post images, comments, likes, indexes, and initial categories.
2. `002_notifications.sql` creates notification records, indexes, and database triggers for post likes and comments.
3. `003_email_verification.sql` creates OTP storage and explicitly resets any pre-OTP `is_verified` flags. No existing user is silently grandfathered; use the existing-account recovery flow described above.
4. `004_chat.sql` creates canonical two-student conversations, participant read cursors, message history, and indexes.
5. `005_chat_ws_tickets.sql` creates hashed storage for short-lived, one-use WebSocket tickets.

The API does not include a migration runner. Apply these files once, in order, to a fresh PostgreSQL database before starting the API; the scripts are not idempotent. For an existing database, apply only migrations that have not already run, in order.

## Configuration and local development

The backend loads `.env` from its current working directory through `godotenv`; `dev.sh` starts it from `backend/`.

| Variable | Component | Behavior |
|---|---|---|
| `DATABASE_URL` | Backend | Required PostgreSQL connection string |
| `JWT_SECRET` | Backend | Required signing secret; must contain at least 32 characters |
| `PORT` | Backend | Optional HTTP port; defaults to `8080` |
| `CORS_ORIGIN` | Backend | Optional comma-separated allowed origins; defaults to the two local Vite ports |
| `ADMIN_EMAIL` | Backend | Optional exact personal Gmail address for the manually provisioned admin account |
| `SMTP_HOST` | Backend | SMTP server hostname (STARTTLS is required) |
| `SMTP_PORT` | Backend | SMTP server TCP port |
| `SMTP_USERNAME` | Backend | SMTP authentication username |
| `SMTP_PASSWORD` | Backend | SMTP authentication password |
| `SMTP_FROM` | Backend | Valid sender email address |
| `CLOUDINARY_CLOUD_NAME` | Backend | Cloudinary cloud name; configure together with the API key and secret to enable post image and profile photo uploads |
| `CLOUDINARY_API_KEY` | Backend | Cloudinary API key; never expose it to the frontend |
| `CLOUDINARY_API_SECRET` | Backend | Cloudinary API secret; keep it private and never expose it to the frontend |
| `VITE_API_URL` | Frontend | Optional API base URL; defaults to `http://localhost:8080/api/v1` |

All five SMTP variables are required for registration, verification-code resend, and legacy-account email migration. The sender requires STARTTLS and does not report delivery success unless the SMTP server accepts the message. From the project root, `./dev.sh` starts the Go API and Vite development server. Frontend dependencies are described by `frontend/package.json` and `frontend/package-lock.json`. The frontend provides `dev`, `build`, `lint`, and `preview` scripts. Go tests are run with `go test ./...` from `backend/`; `scripts/check.sh` runs formatting, vet, build, tests, and the frontend build.

### Dedicated admin account setup

Set `ADMIN_EMAIL` to the exact personal Gmail address that will be used by the dedicated admin account. The backend trims and lowercases the value before exact comparison; it does not permit any other Gmail address. Restart the backend after changing the variable. Leaving it unset disables Gmail admin login.

Admin provisioning is an explicit operator task; the application does not create or promote an account. First confirm ownership of the mailbox and generate a bcrypt password hash locally (Go's bcrypt default cost is 10). Then execute this insert once, replacing both placeholder strings with the normalized admin email and generated hash:

```sql
INSERT INTO users (full_name, username, email, password_hash, role, is_verified)
VALUES (
    'ConnectSUST Admin',
    'connectsust_admin',
    lower(trim('<ADMIN_EMAIL>')),
    '<BCRYPT_HASH>',
    'admin',
    TRUE
);
```

Do not use an upsert or change an existing user's role automatically. If this insert reports a uniqueness conflict, stop and inspect the existing record through the normal administrative process before taking any action. Keep the password out of SQL history and logs; store only its bcrypt hash.

## Database-backed features and static assets

PostgreSQL stores user, category, post, comment, like, notification, and post-image URL data. The initial schema constrains user roles, post types, and post statuses, and seeds the initial category rows. Image binaries are hosted by Cloudinary and are never stored in PostgreSQL.
