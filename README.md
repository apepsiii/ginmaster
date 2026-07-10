# Mastergin — Go-Gin-SQLite-GORM Boilerplate

A modular, AI-friendly web application boilerplate built with **Go**, **Gin**, **GORM**,
and **SQLite**, wrapped in the **Meridian** dashboard template. Designed for rapid
prototyping of small-to-medium server-side rendered apps without any frontend build step.

## Features

- **Gin** HTTP router with recovery + logger middleware
- **GORM** ORM with **pure-Go SQLite** (no CGO/GCC required)
- **JWT authentication** stored in HTTP-only cookies (bcrypt password hashing)
- **Meridian dashboard** UI — sidebar, navbar, auth pages, 404
- **Custom template engine** — true Go template inheritance via per-page template sets
- **Modular architecture** — drop-in feature modules under `modules/`
- **Auto-migrate** — database schema created automatically on startup
- **Auto-seeded admin** — ready to log in immediately

## Quick Start

```bash
# 1. Copy environment file
cp .env.example .env

# 2. Run the server
go run .
```

Open `http://localhost:8090` in your browser.

### Default Login

| Field  | Value                 |
|--------|-----------------------|
| Email  | admin@meridian.com    |
| Password | admin123            |

## Configuration

All settings live in `.env` (copy from `.env.example`):

| Variable     | Default              | Description                        |
|--------------|----------------------|------------------------------------|
| `APP_PORT`   | `8090`               | Server port                        |
| `APP_ENV`    | `debug`              | `debug` or `release`               |
| `JWT_SECRET` | `default-secret-...` | Secret key for signing JWT tokens  |
| `DB_NAME`    | `app.db`             | SQLite database file path          |

## Project Structure

```
mastergin/
├── main.go                     # Entry point
├── core/                       # Framework layer (no business logic)
│   ├── config.go               # .env → Config struct
│   ├── database.go             # GORM + SQLite init, AutoMigrate, PRAGMAs
│   ├── logger.go               # Logging configuration
│   ├── router.go               # Gin engine, middleware, static assets
│   └── template.go             # Custom multi-template renderer
├── middleware/
│   └── auth.go                 # RequireAuth (JWT cookie) + helpers
├── models/
│   └── user.go                 # User GORM model
├── modules/                    # Feature modules (add yours here)
│   └── auth/                   # Built-in auth module
│       ├── service.go          # Register, Login, SeedAdmin
│       ├── handler.go          # HTTP handlers
│       └── routes.go           # Route registration
├── template/meridian/
│   ├── layouts/
│   │   └── master.html         # Dashboard master layout (sidebar + navbar + content block)
│   ├── pages/
│   │   ├── dashboard.html      # Dashboard page (uses master layout)
│   │   ├── login.html          # Login page (standalone)
│   │   ├── register.html       # Register page (standalone)
│   │   └── 404.html            # 404 error page (standalone)
│   └── assets/                 # CSS, JS (served at /assets/)
├── BASE/                       # Blueprint docs (ABOUT.md, DEVGUIDE.md, original Meridian)
├── CONTEXT/                    # Project-specific requirements (empty — fill per project)
├── .env.example
├── .gitignore
├── go.mod
└── AGENTS.md                   # AI developer guide
```

## Template System

The boilerplate uses a custom multi-template renderer (`core/template.go`) that gives
each page its own isolated `*template.Template` set. This enables true Go template
inheritance — pages inject content into the master layout's `{{block "content"}}` —
without block-name conflicts across pages.

### Dashboard pages (with sidebar)

```html
{{define "myfeature"}}
{{template "master" .}}
{{end}}

{{define "content"}}
<!-- page content here -->
{{end}}
```

### Standalone pages (no sidebar)

Login, register, and 404 pages omit the `{{template "master" .}}` call and are
full HTML documents wrapped in `{{define "pagename"}}...{{end}}`.

### Rendering from a handler

```go
c.HTML(http.StatusOK, "myfeature", core.PageData{
    Title:    "My Feature",
    UserName: middleware.CurrentUserName(c),
})
```

## Adding a New Module

Follow the pattern in `modules/auth/`:

1. **`modules/yourmodule/model.go`** — GORM struct
2. **`modules/yourmodule/service.go`** — business logic (accepts `*gorm.DB`)
3. **`modules/yourmodule/handler.go`** — Gin HTTP handlers
4. **`modules/yourmodule/routes.go`** — `func RegisterRoutes(r *gin.Engine, db *gorm.DB, cfg *core.Config)`
5. Add model to `AutoMigrate` in `main.go`
6. Call `yourmodule.RegisterRoutes(r, db, cfg)` in `main.go`
7. Create page templates in `template/meridian/pages/`

## Routes

| Method | Path        | Auth  | Description               |
|--------|-------------|-------|---------------------------|
| GET    | `/`         | —     | Redirects to `/dashboard` |
| GET    | `/login`    | —     | Login form                |
| POST   | `/login`    | —     | Process login             |
| GET    | `/register` | —     | Register form             |
| POST   | `/register` | —     | Process registration      |
| GET    | `/dashboard`| Yes   | Dashboard                 |
| POST   | `/logout`   | Yes   | Clear session, redirect   |
| GET    | `/health`   | —     | Health check (JSON)       |

## Tech Stack

| Layer       | Technology                              |
|-------------|-----------------------------------------|
| Language    | Go 1.26+                                |
| Web framework | Gin                                |
| ORM         | GORM                                    |
| Database    | SQLite (pure-Go via `glebarez/sqlite`)  |
| Auth        | JWT (`golang-jwt/jwt/v5`) + bcrypt      |
| Config      | `godotenv`                              |
| UI          | Meridian dashboard template (Stisla)    |

## Credits

This boilerplate is built on top of several open-source projects:

- **[Stisla](https://stisla.dev/)** ([GitHub](https://github.com/stisla/stisla)) — Bootstrap-based
  admin template framework by [Nauval](https://nauv.al). The Meridian dashboard template included
  in this project is built on Stisla.
- **[Meridian](https://github.com/stisla/meridian)** — Dashboard template variant built on Stisla,
  designed by Nauval at Kredibel. See `BASE/meridian/NOTICE` for full attribution.
- **[Gin](https://gin-gonic.com/)** ([GitHub](https://github.com/gin-gonic/gin)) — HTTP web framework
  written in Go.
- **[GORM](https://gorm.io/)** ([GitHub](https://github.com/go-gorm/gorm)) — ORM library for Go.
- **[glebarez/sqlite](https://github.com/glebarez/sqlite)** — Pure-Go SQLite driver for GORM
  (no CGO required).
- **[golang-jwt](https://github.com/golang-jwt/jwt)** — JWT implementation for Go.
- **[godotenv](https://github.com/joho/godotenv)** — `.env` file loader for Go.
- Icons by [Solar](https://icon-sets.iconify.design/solar/) (480 Design), licensed under CC BY 4.0,
  baked inline as SVG.

## License

The Meridian template and Stisla framework retain their respective licenses
(see `BASE/meridian/NOTICE`). All other code in this boilerplate is provided as-is.
