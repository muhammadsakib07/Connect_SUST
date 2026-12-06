# ConnectSUST

ConnectSUST is a student community platform for Shahjalal University of Science and Technology. The frontend is a React application built with Vite; the API is written in Go and stores data in PostgreSQL.

## Prerequisites

- Node.js `^20.19.0` or `>=22.12.0` and npm (required by the installed Vite version).
- Go 1.26.8, as required by `backend/go.mod`.
- PostgreSQL and `psql`.

## Local setup

1. Create a PostgreSQL database for local development.
2. Ensure `backend/.env` contains the required local settings (add missing entries without replacing any existing local values):

   ```dotenv
   DATABASE_URL=your-postgresql-connection-string
   JWT_SECRET=your-secret-of-at-least-32-characters
   PORT=8080
   ```

   `DATABASE_URL` and `JWT_SECRET` are required. The API rejects a JWT secret shorter than 32 characters. `PORT` is optional and defaults to `8080`. Keep local environment files private and do not commit them.

3. Apply the SQL migrations to a fresh database, in order. They are not run automatically by the API and are not idempotent. For example, with `DATABASE_URL` exported in your shell:

   ```sh
   psql "$DATABASE_URL" -f backend/migrations/001_initial_schema.sql
   psql "$DATABASE_URL" -f backend/migrations/002_notifications.sql
   psql "$DATABASE_URL" -f backend/migrations/003_email_verification.sql
   psql "$DATABASE_URL" -f backend/migrations/004_chat.sql
   psql "$DATABASE_URL" -f backend/migrations/005_chat_ws_tickets.sql
   ```

   For an existing database, apply only migrations that have not already run. Migration 003 marks pre-OTP accounts unverified; users recover access through the existing-account option with their current username and password, then verify an accessible `@student.sust.edu` mailbox. No accounts are silently marked verified.

   Migrations 004 and 005 add student-to-student conversations, message history and read markers, plus short-lived one-use WebSocket tickets for live chat.

4. Configure backend SMTP delivery by adding `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, and `SMTP_FROM` to `backend/.env`. Use a provider that supports STARTTLS; registration and verification email delivery are unavailable until these values are configured.

5. To enable post photo uploads, configure `CLOUDINARY_CLOUD_NAME`, `CLOUDINARY_API_KEY`, and `CLOUDINARY_API_SECRET` in `backend/.env`. These are optional for text-only posts and must be kept server-side. Configure all three together; image uploads allow up to five JPEG, PNG, or WebP files (5 MiB each).

6. Install the frontend dependencies from the lockfile:

   ```sh
   npm --prefix frontend ci
   ```

7. From the project root, start the API and Vite development server together:

   ```sh
   ./dev.sh
   ```

   The API listens on `http://localhost:8080` and the frontend on `http://localhost:5173`. The development script checks that these ports are available and stops both processes when interrupted.

The frontend API client uses `http://localhost:8080/api/v1` by default. To use another API URL, add `VITE_API_URL` to the frontend environment without replacing existing local settings, before starting Vite. The API accepts local Vite origins on ports 5173 and 5174 by default; configure `CORS_ORIGIN` on the backend for other origins.

## Useful commands

```sh
npm --prefix frontend run dev
npm --prefix frontend run build
npm --prefix frontend run lint
go -C backend test ./...
go -C backend build ./...
./scripts/check.sh
```

`npm run preview` (with `--prefix frontend`) serves the latest production build locally. There is no frontend test script configured currently.

## API health check

Once the backend is running, the health endpoint is available at:

```text
http://localhost:8080/api/v1/health
```
