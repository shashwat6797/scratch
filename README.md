# Scratch Pad

A full-stack code snippets application built with [Laravel for Go](https://laravel.com/go/docs), Inertia.js, Vue 3, TypeScript, and Tailwind CSS.

## Tech Stack

- **Backend:** Go (`go.laravel.com`), PostgreSQL
- **Frontend:** Vue 3, Inertia.js, TypeScript, Tailwind CSS, Vite

## Prerequisites

- [Go](https://go.dev/) (1.27+)
- [Node.js](https://nodejs.org/) (22.18+ or 24.11+)
- [Docker](https://www.docker.com/) & Docker Compose

## Setup

### 1. Clone and configure environment

```bash
cp .env.example .env
```

### 2. Start PostgreSQL with Docker

The included `docker-compose.yml` runs a PostgreSQL 17 instance on port `5433` (user: `laravel`, password: `secret`, database: `laravel`).

```bash
docker compose up -d
```

Make sure your `.env` database settings match:

```env
DB_CONNECTION=pgsql
DB_HOST=127.0.0.1
DB_PORT=5433
DB_DATABASE=laravel
DB_USERNAME=laravel
DB_PASSWORD=secret
```

### 3. Install dependencies and run migrations

```bash
npm install
go run . migrate
```

*(If you have the `laravel` CLI installed, you can run `laravel migrate` instead.)*

### 4. Start the development server

```bash
npm run dev
```

This starts the Go server (with Air hot-reload), the queue worker, and the Vite dev server concurrently.

## Useful Commands

| Command | Description |
| --- | --- |
| `go test ./...` | Run backend tests |
| `go vet ./...` | Vet Go code |
| `npm run types:check` | Typecheck frontend TypeScript |
| `npm run check` | Lint and format check |
| `npm run build` | Build frontend assets for production |
| `docker compose down` | Stop the PostgreSQL container |

## License

Open-sourced software licensed under the [MIT license](LICENSE.md).
