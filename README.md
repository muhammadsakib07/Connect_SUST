# 🎓 ConnectSUST

### *One community. One feed. Every SUST student.*

<p>
  <img alt="Go" src="https://img.shields.io/badge/Go-backend-00ADD8?logo=go&logoColor=white">
  <img alt="React" src="https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=black">
  <img alt="Vite" src="https://img.shields.io/badge/Vite-frontend-646CFF?logo=vite&logoColor=white">
  <img alt="PostgreSQL" src="https://img.shields.io/badge/PostgreSQL-database-4169E1?logo=postgresql&logoColor=white">
  <img alt="CSS" src="https://img.shields.io/badge/CSS-custom_styles-663399?logo=css3&logoColor=white">
</p>

A community platform for students of **Shahjalal University of Science and Technology (SUST)**, Sylhet, Bangladesh.
Share posts, find lost items, list things for sale or rent, message other verified students, and stay connected, all in one place.

**Quick links:**
[About](#-about) · [Features](#-features) · [Screenshots](#-screenshots) · [Tech Stack](#️-tech-stack) · [Installation](#-installation) · [API](#-api-endpoints) · [Roadmap](#️-roadmap) · [Team](#-team)

---

## 📑 Table of Contents

- [📖 About](#-about)
- [⭐ Key Highlights](#-key-highlights)
- [✨ Features](#-features)
- [🎬 Demo](#-demo)
- [📸 Screenshots](#-screenshots)
- [🛠️ Tech Stack](#️-tech-stack)
- [🏗️ System Architecture](#️-system-architecture)
- [🚀 Installation](#-installation)
- [⚙️ Environment Variables](#️-environment-variables)
- [📁 Project Structure](#-project-structure)
- [🔌 API Endpoints](#-api-endpoints)
- [🔐 Authentication](#-authentication)
- [💬 Real-time Messaging](#-real-time-messaging)
- [🗄️ Database and Migrations](#️-database-and-migrations)
- [🧪 Testing](#-testing)
- [🌐 Deployment](#-deployment)
- [🗺️ Roadmap](#️-roadmap)
- [🤝 Contributing](#-contributing)
- [📄 License](#-license)
- [👥 Team](#-team)
- [🙏 Acknowledgments](#-acknowledgments)

---

## 📖 About

**ConnectSUST** is a full-stack web application built as a university project for the SUST community.
It gives students one shared feed where they can post, browse by category, comment, like, and get notified when others interact with their posts.

The project follows a **modular monolith** approach: one Go API, one React single-page app, and one PostgreSQL database.
Design notes live in [`docs/requirements.md`](docs/requirements.md) and [`docs/architecture.md`](docs/architecture.md).

---

## ⭐ Key Highlights

- 🧱 **Go REST API** built on the standard library `net/http` router
- ⚛️ **React + Vite** frontend with custom CSS
- 🐘 **PostgreSQL** with `pgx` and plain SQL migrations
- 🔑 **JWT authentication** with bcrypt password hashing and SUST email verification
- 🛡️ **Hardening built in**: rate-limited authentication endpoints, request body size limits, CORS allow-list
- 🔔 **Database-driven notifications** created by PostgreSQL triggers on likes and comments
- 💬 **One-to-one messaging** with REST history and ticket-authenticated WebSockets
- ✅ **One-command dev setup** with `./dev.sh` and repository checks with `./scripts/check.sh`

---

## ✨ Features

### 🔐 Authentication
- Register with full name, username, SUST student email, and password; verify the email with a one-time code
- Log in with either **username or email**; configured admin Gmail accounts are also supported
- JWT sessions (24-hour expiry) and protected endpoints that check the account's current verification and role
- Role support: `student` and `admin`; chat is limited to verified students

### 👤 Student Profiles
- View and edit your own profile (full name, bio)
- Upload or remove a profile avatar when Cloudinary is configured
- Public profile pages by username
- "My posts" listing for the signed-in user

### 📰 Community Feed and Posts
- Paginated public feed (`limit` / `offset`)
- Create, edit, and delete your own posts
- Post types: `general`, `lost_found`, `marketplace`, `to_let`, `giveaway`, `service`
- Optional title, price, location, and contact phone
- Attach up to five images when creating a post, when Cloudinary is configured
- Owners can set a post status: `active`, `closed`, `sold`, `hidden`
- Search by keyword and filter by post type

### 🗂️ Categories
- Seeded categories: General, Lost & Found, Marketplace, To-Let, Give Away, Services
- Browse posts by category

### 💬 Comments and Likes
- Public comment threads; sign in to comment
- Like and unlike posts, with like counts and per-user like status

### 🔔 Notifications
- Post owners are notified when someone likes or comments on their post
- Unread count, mark one as read, mark all as read

### 🧰 Admin Role
- Role-based middleware protects the admin dashboard and API
- Overview statistics, user search, post search and status filters, post details, and post hiding
- Admin endpoints are listed in [API Endpoints](#-api-endpoints)

### 💬 One-to-one Messaging
- Verified students can start and list conversations, view message history, send messages, and mark conversations as read
- Live events use WebSockets authenticated with a short-lived, one-use ticket

---

## 🎬 Demo

> ConnectSUST is not deployed yet, so there is no live URL.
> Run it locally with the [Installation](#-installation) steps below.

---

## 📸 Screenshots

> Screenshots are not in the repository yet. To add them:
> 1. Create a `docs/screenshots/` folder.
> 2. Save your images there (for example `feed.png`).
> 3. Replace the placeholders below with `![Feed](docs/screenshots/feed.png)`.

| 🏠 Home Feed | ✍️ Create Post |
|:---:|:---:|
| *Screenshot coming soon* | *Screenshot coming soon* |

| 👤 Profile | 🔔 Notifications |
|:---:|:---:|
| *Screenshot coming soon* | *Screenshot coming soon* |

---

## 🛠️ Tech Stack

| Layer | Technology | Purpose |
|---|---|---|
| Frontend | React 19, Vite | Single-page app and dev/build tooling |
| Styling | CSS | Application and component styles |
| Backend | Go (`net/http`) | REST API |
| Database | PostgreSQL, `pgx/v5` | Persistent storage and connection pool |
| Auth | `golang-jwt/jwt/v5`, `bcrypt` | Tokens and password hashing |
| Config | `godotenv` | Loads `.env` for the backend |
| Linting | ESLint, `gofmt`, `go vet` | Code quality |

---

## 🏗️ System Architecture

```mermaid
flowchart LR
    U[👤 Student Browser] -->|HTTP + JSON| F[⚛️ React + Vite SPA]
    F -->|REST /api/v1 + JWT| B[🧱 Go API]
    B -->|pgx pool| D[(🐘 PostgreSQL)]
    D -.->|triggers| N[🔔 notifications table]
```

Request flow in the backend: **Logger → CORS → body-size limit → router → (auth / role middleware) → handler → PostgreSQL**.

---

## 🚀 Installation

### Prerequisites

- Go (version in [`backend/go.mod`](backend/go.mod))
- Node.js and npm
- PostgreSQL

### 1️⃣ Clone

```bash
git clone https://github.com/muhammadsakib07/Connect_SUST.git
cd Connect_SUST
```

### 2️⃣ Create the database and apply migrations

> **Existing database warning:** migration 003 clears `is_verified` for every currently verified user. If you are upgrading a database with accounts, review the implications in [Database and Migrations](#️-database-and-migrations) before running these commands.

```bash
createdb connectsust
psql connectsust -f backend/migrations/001_initial_schema.sql
psql connectsust -f backend/migrations/002_notifications.sql
psql connectsust -f backend/migrations/003_email_verification.sql
psql connectsust -f backend/migrations/004_chat.sql
psql connectsust -f backend/migrations/005_chat_ws_tickets.sql
```

### 3️⃣ Configure the backend

Create `backend/.env` (see [Environment Variables](#️-environment-variables)):

```env
DATABASE_URL=postgres://USER:PASSWORD@localhost:5432/connectsust
JWT_SECRET=replace-with-a-random-string-of-at-least-32-characters
```

Email verification requires SMTP settings. Configure Cloudinary if you want post and avatar image uploads; all three Cloudinary values must be set together. `ADMIN_EMAIL` allow-lists one Gmail address for the admin account; the matching row in `users` must also have `role = 'admin'`. Setting this variable does not create or promote an admin user.

### 4️⃣ Install frontend dependencies

```bash
cd frontend
npm install
cd ..
```

### 5️⃣ Run everything

```bash
./dev.sh
```

| Service | URL |
|---|---|
| Frontend | http://localhost:5173 |
| Backend | http://localhost:8080 |
| Health check | http://localhost:8080/api/v1/health |

Prefer two terminals?

```bash
# Terminal 1
cd backend && go run ./cmd/api

# Terminal 2
cd frontend && npm run dev
```

---

## ⚙️ Environment Variables

| Variable | Where | Required | Default | Description |
|---|---|:---:|---|---|
| `DATABASE_URL` | Backend | ✅ | none | PostgreSQL connection string |
| `JWT_SECRET` | Backend | ✅ | none | Signing key, **at least 32 characters** (the server refuses to start otherwise) |
| `PORT` | Backend | ❌ | `8080` | API port |
| `CORS_ORIGIN` | Backend | ❌ | `http://localhost:5173,http://localhost:5174` | Comma-separated allowed origins |
| `ADMIN_EMAIL` | Backend | ❌ | none | Allow-listed Gmail address for the admin account; normalized to lowercase. The matching user must already have `role = 'admin'`. |
| `SMTP_HOST` | Backend | For email verification | none | SMTP server host (STARTTLS required) |
| `SMTP_PORT` | Backend | For email verification | none | SMTP server port |
| `SMTP_USERNAME` | Backend | For email verification | none | SMTP authentication username |
| `SMTP_PASSWORD` | Backend | For email verification | none | SMTP authentication password |
| `SMTP_FROM` | Backend | For email verification | none | Valid sender email address |
| `CLOUDINARY_CLOUD_NAME` | Backend | ❌ | none | Cloudinary cloud name; set together with API key and secret to enable image uploads |
| `CLOUDINARY_API_KEY` | Backend | ❌ | none | Cloudinary API key |
| `CLOUDINARY_API_SECRET` | Backend | ❌ | none | Cloudinary API secret |
| `VITE_API_URL` | Frontend | ❌ | `http://localhost:8080/api/v1` | API base URL used by the React app |
| `BACKEND_PORT` / `FRONTEND_PORT` | `dev.sh` | ❌ | `8080` / `5173` | Ports used for preflight checks and displayed URLs only; set `PORT` for the backend, and use Vite's `--port` option to change the frontend port |

> 🔒 Never commit `.env` files. They are listed in `.gitignore`.

---

## 📁 Project Structure

```text
Connect_SUST/
├── backend/
│   ├── cmd/api/main.go          # Entry point and graceful shutdown
│   ├── internal/
│   │   ├── config/              # Environment loading
│   │   ├── database/            # PostgreSQL connection
│   │   ├── handlers/            # Auth, posts, profiles, admin, notifications, chat
│   │   ├── middleware/          # Auth, role check, logging, rate limiting
│   │   ├── email/               # SUST address and SMTP verification support
│   │   ├── cloudinary/          # Optional image storage integration
│   │   ├── images/              # Image storage interfaces and limits
│   │   └── routes/              # Router, CORS, body-size limits
│   └── migrations/              # SQL migrations
├── frontend/
│   ├── src/
│   │   ├── components/          # Auth, Feed, Chat, AdminDashboard, Profile, ...
│   │   ├── lib/api.js           # API client and token storage
│   │   ├── App.jsx
│   │   └── main.jsx
│   └── package.json
├── docs/                        # Requirements and architecture notes
├── scripts/check.sh             # Quality gate
└── dev.sh                       # Start backend + frontend together
```

---

## 🔌 API Endpoints

Base path: `/api/v1` · 🔓 public · 🔒 requires `Authorization: Bearer <token>`

### Auth and Users

| Method | Endpoint | Access | Description |
|---|---|:---:|---|
| `GET` | `/health` | 🔓 | Service and database health |
| `POST` | `/auth/register` | 🔓 | Create an account (rate limited; SMTP required) |
| `POST` | `/auth/login` | 🔓 | Log in with username or email (rate limited) |
| `GET` | `/me` | 🔒 | Current user |
| `POST` | `/auth/verify-email` | 🔓 | Verify a SUST email with the emailed code (rate limited) |
| `POST` | `/auth/resend-otp` | 🔓 | Resend an email verification code (rate limited; SMTP required) |
| `POST` | `/auth/migrate-email` | 🔓 | Move an existing account to a SUST email and verify it (rate limited; SMTP required) |
| `GET` | `/me/profile` | 🔒 | Own profile |
| `PUT` | `/me/profile` | 🔒 | Update own profile |
| `POST` | `/me/profile/avatar` | 🔒 | Upload a profile avatar (Cloudinary required) |
| `DELETE` | `/me/profile/avatar` | 🔒 | Remove your profile avatar (Cloudinary required) |
| `GET` | `/me/posts` | 🔒 | Own posts |
| `GET` | `/users/{username}` | 🔓 | Public profile |
| `GET` | `/admin/check` | 🔒 admin | Verify admin access |
| `GET` | `/admin/overview` | 🔒 admin | Platform statistics |
| `GET` | `/admin/users` | 🔒 admin | Search and page through users |
| `GET` | `/admin/posts` | 🔒 admin | Search and filter posts |
| `GET` | `/admin/posts/{id}` | 🔒 admin | Post details |
| `DELETE` | `/admin/posts/{id}` | 🔒 admin | Hide a post (does not delete it) |

### Posts and Categories

| Method | Endpoint | Access | Description |
|---|---|:---:|---|
| `GET` | `/posts` | 🔓 | Feed (`limit`, `offset`) |
| `POST` | `/posts` | 🔒 | Create a post; optional images require Cloudinary |
| `GET` | `/posts/{id}` | 🔓 | Single post |
| `PUT` | `/posts/{id}` | 🔒 | Update own post |
| `DELETE` | `/posts/{id}` | 🔒 | Delete own post |
| `PATCH` | `/posts/{id}/status` | 🔒 | Set status: `active`, `closed`, `sold`, `hidden` (owner only) |
| `GET` | `/posts/search?q=` | 🔓 | Keyword search |
| `GET` | `/posts/filter?type=` | 🔓 | Filter by post type |
| `GET` | `/categories` | 🔓 | List categories |
| `GET` | `/categories/{id}/posts` | 🔓 | Posts in a category |

### Comments, Likes, Notifications

| Method | Endpoint | Access | Description |
|---|---|:---:|---|
| `GET` | `/posts/{id}/comments` | 🔓 | List comments |
| `POST` | `/posts/{id}/comments` | 🔒 | Add a comment |
| `GET` | `/posts/{id}/likes` | 🔓 | Like count |
| `POST` | `/posts/{id}/likes` | 🔒 | Like a post |
| `DELETE` | `/posts/{id}/likes` | 🔒 | Remove your like |
| `GET` | `/posts/{id}/likes/me` | 🔒 | Your like status |
| `GET` | `/notifications` | 🔒 | List notifications |
| `GET` | `/notifications/unread-count` | 🔒 | Unread count |
| `PATCH` | `/notifications/read-all` | 🔒 | Mark all as read |
| `PATCH` | `/notifications/{id}/read` | 🔒 | Mark one as read |

### Chat

| Method | Endpoint | Access | Description |
|---|---|:---:|---|
| `POST` | `/chat/conversations` | 🔒 verified student | Start or retrieve a one-to-one conversation |
| `GET` | `/chat/conversations` | 🔒 verified student | List conversations and unread counts |
| `GET` | `/chat/conversations/{id}/messages` | 🔒 participant | Read message history |
| `POST` | `/chat/conversations/{id}/messages` | 🔒 participant | Send a message |
| `PATCH` | `/chat/conversations/{id}/read` | 🔒 participant | Mark messages as read |
| `POST` | `/chat/ws-ticket` | 🔒 verified student | Issue a short-lived one-use WebSocket ticket |
| `GET` | `/chat/ws?ticket=…` | 🔒 ticket | Open the WebSocket connection |

---

## 🔐 Authentication

- Passwords are hashed with **bcrypt** (passwords must be 8–72 bytes).
- Usernames must be 3–30 lowercase letters, numbers, or underscores.
- SUST student accounts must verify their email using an emailed code; codes expire after five minutes.
- Login returns a **JWT** that expires after 24 hours; the frontend stores it in `localStorage`.
- Protected requests look up the current account verification and role in PostgreSQL; admin access also requires the configured admin Gmail address.
- Authentication endpoints share a limit of **10 attempts per minute per IP**.
- Request bodies are generally capped at **1 MB**; image upload endpoints use larger limits. CORS allows configured origins from `CORS_ORIGIN`.
- Post edit, delete, and status changes are restricted to the post owner in SQL.

---

## 💬 Real-time Messaging

Verified students can create one-to-one conversations, read paginated history, send messages, and mark conversations as read. The backend broadcasts new messages over WebSockets. The frontend obtains a short-lived one-use ticket from `POST /api/v1/chat/ws-ticket` before opening `/api/v1/chat/ws`.

---

## 🗄️ Database and Migrations

Migrations are plain SQL files, applied in this order:

| Order | File | Contents |
|:---:|---|---|
| 1 | `001_initial_schema.sql` | `users`, `categories`, `posts`, `post_images`, `comments`, `likes`, indexes, seed categories |
| 2 | `002_notifications.sql` | `notifications` table and triggers for likes and comments |
| 3 | `003_email_verification.sql` | `email_verifications` table; resets existing `users.is_verified` values to false |
| 4 | `004_chat.sql` | `chat_conversations`, `chat_participants`, `chat_messages`, indexes |
| 5 | `005_chat_ws_tickets.sql` | `chat_ws_tickets` table and expiry index |

There is no migration runner yet; apply the SQL files in order with `psql` as shown in [Installation](#-installation). **Migration 003 updates existing data:** it changes every currently verified user row (`is_verified = TRUE`) to `FALSE`; already-unverified rows are unchanged. Those users will no longer be able to log in or access protected endpoints until they complete email verification. Users whose account already has a SUST student email can request a code with `POST /api/v1/auth/resend-otp`. Users with a non-SUST email must use `POST /api/v1/auth/migrate-email` with their username, password, and a SUST student email, then verify the emailed code. Both flows require working SMTP settings. Review this impact and arrange account recovery before applying migration 003 to a database with users.

---

## 🧪 Testing

Run the repository quality script (tracked `.env` file check, `gofmt`, `go vet`, `go build`, `go test`, and frontend build):

```bash
./scripts/check.sh
```

Or run the pieces individually:

```bash
(cd backend && go test ./...)
(cd frontend && npm run lint)
(cd frontend && npm run build)
```

Go tests cover authentication, chat, pagination, posts, profiles, status updates, rate limiting, and Cloudinary behavior. There is no frontend test script; the frontend is checked with ESLint and a production build.

---

## 🌐 Deployment

No deployment is configured yet. For a production build:

```bash
(cd frontend && npm run build)       # outputs to frontend/dist
(cd backend && mkdir -p bin && go build -o bin/api ./cmd/api)
```

Set `DATABASE_URL` and `JWT_SECRET` for the API. Configure `CORS_ORIGIN`, SMTP, `ADMIN_EMAIL`, and Cloudinary as needed. Set `VITE_API_URL` at frontend build time. The application does not include deployment automation.

---

## 🗺️ Roadmap

**Done**
- [x] SUST email verification, login, JWT auth, and rate limiting
- [x] Profiles, public profiles, and optional Cloudinary avatar uploads
- [x] Feed, posts, categories, search, filtering, and optional post image uploads
- [x] Comments, likes, and notifications
- [x] Admin dashboard with user lookup and post moderation
- [x] One-to-one chat with REST history and WebSocket delivery

**Planned**
- [ ] Frontend automated tests
- [ ] Deployment and a live demo

---

## 🤝 Contributing

1. Fork the repository and create a branch: `git checkout -b feature/my-change`
2. Make your change and run `./scripts/check.sh`
3. Commit and push your branch
4. Open a pull request describing what changed and why

---

## 📄 License

No license file has been added to this repository yet. Until one is added, all rights are reserved by the author.

---

## 👥 Team

| Name | GitHub |
|---|---|
| MD. Jahidul Haque Sakib | [@muhammadsakib07](https://github.com/muhammadsakib07) |

---

## 🙏 Acknowledgments

- Shahjalal University of Science and Technology (SUST)
- The Go, React, Vite, CSS, and PostgreSQL communities
- [SUST-Connect](https://github.com/Sakin08/SUST-Connect) for README design inspiration
