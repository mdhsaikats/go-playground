<div align="center">

# URL Shortener

**A fast, lightweight URL shortening service built with Go, Chi v5, and PostgreSQL.**

[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![Chi](https://img.shields.io/badge/Chi-v5-4B5563?style=for-the-badge)](https://github.com/go-chi/chi)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-pgx%20v5-336791?style=for-the-badge&logo=postgresql&logoColor=white)](https://www.postgresql.org/)

*Cryptographically secure short codes · Built-in URL deduplication · Atomic click tracking*

</div>

---

## ✨ Features

- **Idempotent Shortening (Deduplication)** — Submitting an already-shortened URL returns its existing short code instead of creating duplicate records.
- **Cryptographically Secure Codes** — Generates 10-character Base62 (`a-z`, `A-Z`, `0-9`) identifiers using Go's `crypto/rand`.
- **Atomic Click Tracking** — Increments the click counter and resolves the destination URL in a single PostgreSQL `UPDATE ... RETURNING` round-trip.
- **Pooled PostgreSQL Connections** — Uses `pgxpool` with startup health verification (`Ping` with a 5-second timeout) for reliable database connectivity.
- **Minimal HTTP Stack** — Powered by `chi/v5` with built-in request logging (`middleware.Logger`) and panic recovery (`middleware.Recoverer`).

---

## 🧭 Architecture

```mermaid
flowchart LR
    Client([Client]) -->|"POST /url"| Router[Chi v5 Router]
    Client -->|"GET /{code}"| Router
    Router -->|"1. Check / Insert"| DB[(PostgreSQL)]
    Router -->|"2. UPDATE clicks + 1 RETURNING original_url"| DB
    DB -->|"Short Code (200 / 201)"| Client
    DB -->|"302 Redirect"| Client
```

---

## 📁 Project Structure

```text
url-shortner/
├── database/
│   └── db.go          # pgxpool initialization & connection health check
├── handler/
│   ├── server.go      # Health check endpoint (GET /)
│   └── url.go         # URL shortening (POST /url) & redirect (GET /{code})
├── middleware/        # Custom middleware directory
├── model/
│   └── url.go         # Request & query data models
├── utils/
│   └── shortner.go    # crypto/rand Base62 short code generator
├── .env               # Local environment variables (not committed)
├── go.mod             # Go module & dependency definitions
└── main.go            # Application entrypoint & route registration
```

---

## 🚀 Getting Started

### Prerequisites

- **Go** `1.27+`
- **PostgreSQL** `14+`

### 1. Clone & Install Dependencies

```bash
git clone <your-repo-url>
cd url-shortner
go mod download
```

### 2. Set Up PostgreSQL

Create the database and the `url` table:

```sql
CREATE DATABASE urldb;
```

Connect to `urldb` and run:

```sql
CREATE TABLE IF NOT EXISTS url (
    id           BIGSERIAL PRIMARY KEY,
    short_code   VARCHAR(16) NOT NULL UNIQUE,
    original_url TEXT        NOT NULL UNIQUE,
    clicks       BIGINT      NOT NULL DEFAULT 0,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

### 3. Configure Environment Variables

Create a `.env` file in the project root:

```env
DATABASE_URL=postgres://postgres:your_password@localhost:5432/urldb?sslmode=disable
```

> **Note:** Make sure `.env` is listed in your `.gitignore` so database credentials are never committed to version control.

### 4. Run the Server

```bash
go run .
```

The server starts on **`http://localhost:3030`**:

```text
Connected to PostgreSQL!
server started at port 3030
```

---

## 📡 API Reference

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/` | Server health check |
| `POST` | `/url` | Shorten a URL (or return its existing short code) |
| `GET` | `/{code}` | Increment click count and redirect to the original URL |

---

### Health Check

```http
GET /
```

**Example**

```bash
curl http://localhost:3030/
```

**Response — `200 OK`**

```text
Server is healty
```

---

### Shorten a URL

```http
POST /url
Content-Type: application/json
```

**Request Body**

```json
{
  "original_url": "https://golang.org/doc/"
}
```

**Example**

```bash
curl -X POST http://localhost:3030/url \
  -H "Content-Type: application/json" \
  -d '{"original_url": "https://golang.org/doc/"}'
```

**Responses**

- **`201 Created`** — New short code generated and saved.
- **`200 OK`** — `original_url` already existed; existing short code returned.

```json
{
  "status": true,
  "short_url": "aB3kP9xQz1"
}
```

- **`400 Bad Request`** — Invalid JSON payload.
- **`500 Internal Server Error`** — Code generation or database error.

---

### Redirect by Short Code

```http
GET /{code}
```

**Example**

```bash
curl -i http://localhost:3030/aB3kP9xQz1
```

**Responses**

- **`302 Found`** — Redirects to the `original_url` via the `Location` header and atomically increments `clicks` by `1`.
- **`404 Not Found`** — No URL matches the provided short code.
- **`500 Internal Server Error`** — Database error.

---

## 🛠️ Tech Stack

| Layer | Technology |
| :--- | :--- |
| **Language** | Go |
| **HTTP Router** | [`go-chi/chi/v5`](https://github.com/go-chi/chi) |
| **Database** | PostgreSQL |
| **DB Driver & Pool** | [`jackc/pgx/v5`](https://github.com/jackc/pgx) (`pgxpool`) |
| **Configuration** | [`joho/godotenv`](https://github.com/joho/godotenv) |

---

## 🗺️ Roadmap Ideas

- [ ] Validate `original_url` format (non-empty `http://` / `https://` URLs)
- [ ] Add a `GET /stats/{code}` endpoint to inspect click counts and metadata
- [ ] Support custom aliases and optional link expiration (`expires_at`)
- [ ] Add rate limiting in `middleware/` and graceful shutdown on `SIGINT`/`SIGTERM`
- [ ] Add `Dockerfile` and `docker-compose.yml` for one-command local setup
