# 🎬 BookMyShow

A high-performance, concurrent cinema reservation system built with **Go (Golang)**. This project follows a domain-driven, modular architecture designed for scalability, type safety, and maintainable database migrations.

## 🚀 Key Features

- **API Versioning:** Structured routing under `/api/v1` using Gin RouterGroups.
- **Manual SQL Migrations:** Versioned schema management using **Goose** for 100% control over database integrity.
- **Robust Config:** Environment-aware configuration via `cleanenv` and YAML with "Fail-Fast" validation.
- **Type-Safe Constants:** Centralized error and status management using the **Namespace Struct** pattern.

---

## 🛠️ Tech Stack

- **Framework:** [Gin Gonic](https://gin-gonic.com/)
- **ORM:** [GORM](https://gorm.io/) (Data interaction only)
- **Migrations:** [Goose](https://github.com/pressly/goose) (Schema management)
- **Config:** [Cleanenv](https://github.com/ilyakaznacheev/cleanenv)
- **Database:** PostgreSQL

## 📁 Folder Structure

```
├── 📁 cmd
│   ├── 📁 bookmyshow
│   │   └── 🐹 main.go
│   └── 📁 migrate
│       └── 🐹 main.go
├── 📁 config
│   ├── ⚙️ config.template.yaml
├── 📁 controllers
│   └── 🐹 base.go
├── 📁 database
│   ├── 📁 migrations
│   ├── 🐹 errors.go
│   └── 🐹 postgres.go
├── 📁 internal
│   ├── 📁 api
│   │   └── 📁 v1
│   │       ├── 📁 base
│   │       │   ├── 🐹 constant.go
│   │       │   └── 🐹 routes.go
│   │       ├── 🐹 constant.go
│   │       └── 🐹 routes.go
│   ├── 📁 config
│   │   └── 🐹 config.go
│   └── 📁 service
│       └── 🐹 auth_service.go
├── 📁 middleware
│   └── 🐹 auth.go
├── 📁 models
├── 📁 utils
│   └── 🐹 response.go
├── ⚙️ .env.template
├── ⚙️ .gitignore
├── 📄 Makefile
├── 📄 go.mod
├── 📄 go.sum
└── 📝 readme.md
```
