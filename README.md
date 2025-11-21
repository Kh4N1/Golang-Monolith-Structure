Here is a comprehensive `README.md` based on your project structure, source code, and documentation files. It consolidates the architecture, setup, and feature set into a single, professional document suitable for GitHub.

---

# 🏗️ Golang Modular Monolith Foundation

![Go Version](https://img.shields.io/badge/Go-1.23+-00ADD8?style=flat&logo=go)
![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?style=flat&logo=docker)
![Architecture](https://img.shields.io/badge/Architecture-Modular%20Monolith-orange)
![License](https://img.shields.io/badge/License-MIT-green)

A production-ready, enterprise-grade foundation for building scalable Go applications. This project implements a clean **Modular Monolith** architecture, pre-configured with a full suite of infrastructure services (Keycloak, Redis, MinIO) to jumpstart development.

It bridges the gap between simple microservices examples and real-world complex applications by providing robust Authentication (OIDC + Guest), Authorization (RBAC), and Real-time capabilities out of the box.

---

## 🌟 Key Features

- **🔐 Hybrid Authentication System**
  - **OIDC/OAuth2:** Full integration with **Keycloak** for registered users.
  - **Guest Sessions:** Custom ephemeral JWT system for tracking unauthenticated users (IP, User-Agent, Activity) with conversion flows to registered accounts.
- **🛡️ Granular Authorization (RBAC)**
  - Role-based access control (Admin, User, Manager).
  - Fine-grained Permission-based access checks (e.g., `users:read`, `files:upload`).
- **⚡ Real-Time Engine**
  - Scalable WebSocket Hub.
  - **Redis Pub/Sub** synchronization for horizontal scaling across multiple instances.
  - Chat rooms, presence tracking, and connection history.
- **📂 Distributed Storage**
  - **MinIO** integration (S3 compatible) for file uploads.
  - Presigned URLs and bucket policy management.
- **🚀 Multi-Protocol API**
  - **REST API** (Gin) with auto-generated Swagger docs.
  - **gRPC** services with Protobuf generation.
- **🐳 DevOps & Infrastructure**
  - **Traefik** Reverse Proxy with domain routing (`api.localhost`, `auth.localhost`).
  - **Hot-Reload** development environment.
  - Multi-stage Docker builds for production.
  - Automated Keycloak realm/client initialization scripts.

---

## 🏗️ Architecture

The project follows a strict **Layered Modular Architecture**.

```
┌─────────────────────────────────────────┐
│  HTTP Request                           │
└──────────────┬──────────────────────────┘
               │
┌──────────────▼──────────────────────────┐
│  routes.go                              │
│  • Register endpoints                   │
│  • Apply middleware                     │
│  • Delegate to handler                  │
└──────────────┬──────────────────────────┘
               │
┌──────────────▼──────────────────────────┐
│  handler.go (THIN LAYER)                │
│  • Parse request                        │
│  • Call service                         │
│  • Format response                      │
│  • NO business logic                    │
└──────────────┬──────────────────────────┘
               │
┌──────────────▼──────────────────────────┐
│  service.go (THICK LAYER)               │
│  • Business logic                       │
│  • Validation                           │
│  • Orchestration                        │
│  • Call store for data                  │
└──────────────┬──────────────────────────┘
               │
┌──────────────▼──────────────────────────┐
│  store.go (DATA LAYER)                  │
│  • GORM queries                         │
│  • Database operations                  │
│  • NO business logic                    │
└──────────────┬──────────────────────────┘
               │
┌──────────────▼──────────────────────────┐
│  PostgreSQL Database                    │
└─────────────────────────────────────────┘
```

### Directory Structure

```bash
├── cmd/api/            # Application entry point
├── internal/
│   ├── modules/        # Domain logic (The "Monolith" parts)
│   │   ├── admin/      # User/Role/Permission management
│   │   ├── auth/       # Login/Register flows
│   │   ├── guest/      # Guest session management
│   │   ├── user/       # Profile & Avatar management
│   │   └── fakews/     # WebSocket implementation
│   └── platform/       # Infrastructure & Shared Services
│       ├── auth/       # Middleware, JWT, Keycloak Client
│       ├── cache/      # Redis setup
│       ├── database/   # GORM/Postgres setup
│       ├── filestore/  # MinIO client
│       └── router/     # Centralized Gin router
├── pkg/                # Public shared utilities (JSON, HTTP Errors)
├── migrations/         # Database migrations
└── docker-compose.yml  # Orchestration
```

---

## 🛠️ Tech Stack

| Category          | Technology        | Description                         |
| :---------------- | :---------------- | :---------------------------------- |
| **Language**      | **Go 1.23**       | Core application logic              |
| **Web Framework** | **Gin**           | High-performance HTTP web framework |
| **Database**      | **PostgreSQL 15** | Primary persistent storage          |
| **ORM**           | **GORM**          | Data mapping and migrations         |
| **Cache/PubSub**  | **Redis 7**       | Caching, Sessions, and WS sync      |
| **Auth Provider** | **Keycloak**      | Identity and Access Management      |
| **Storage**       | **MinIO**         | Object storage (S3 Compatible)      |
| **Proxy**         | **Traefik**       | Edge router and load balancer       |
| **Docs**          | **Swagger**       | API Documentation                   |

---

## 🚀 Getting Started

### Prerequisites

- Docker & Docker Compose
- Make (Optional, scripts provided)

### 1. Clone and Configure

```bash
git clone https://github.com/Kh4N1/Golang-Monolith-Structure.git
cd Golang-Monolith-Structure

# Create environment file
cp .env.example .env
```

### 2. Start Development Environment

This profile enables **Hot-Reload**. Changes to `.go` files will automatically rebuild the server.

```bash
docker-compose --profile dev up --build
```

> **Note:** On the first run, the `keycloak-init` container will automatically configure the Realm, Client, Roles, and Test Users in Keycloak. Wait for the logs to say "Keycloak Initialization Complete".

### 3. Access Services

| Service            | URL                                       | Credentials (Default)          |
| :----------------- | :---------------------------------------- | :----------------------------- |
| **API Endpoint**   | `http://api.localhost`                    | -                              |
| **Swagger UI**     | `http://api.localhost/swagger/index.html` | -                              |
| **Keycloak Admin** | `http://auth.localhost`                   | `admin` / `admin`              |
| **MinIO Console**  | `http://localhost:9001`                   | `minioadmin` / `minioadmin123` |
| **Traefik Dash**   | `http://localhost:8080`                   | -                              |

---

## 📖 API Usage

### Authentication & Users

The system comes pre-seeded with test users:

- **Admin:** `admin` / `Admin123!`
- **User:** `john` / `User123!`

#### 1. Guest Access (No Login)

Generate a temporary session token without credentials.

```bash
POST /api/v1/guest/token
```

#### 2. User Login (OIDC)

Exchange credentials for a Keycloak Access Token.

```bash
POST /api/v1/auth/login
{
  "username": "admin",
  "password": "Admin123!"
}
```

#### 3. User Profile (Protected)

```bash
GET /api/v1/users/me
Authorization: Bearer <access_token>
```

### Admin Module

Full CRUD operations for system management (Requires `admin` role).

- **Dashboard:** `GET /api/v1/admin/dashboard`
- **Users:** `GET /api/v1/admin/users`
- **Roles:** `GET /api/v1/admin/roles`
- **Permissions:** `GET /api/v1/admin/permissions`

---

## ⚙️ Configuration

Configuration is managed via `config.yml` and overridden by environment variables in `.env`.

| Env Variable       | Description                                                        |
| :----------------- | :----------------------------------------------------------------- |
| `KEYCLOAK_URL`     | URL for the auth server                                            |
| `MINIO_PUBLIC_URL` | Public DNS address for file access (e.g., `http://localhost:9000`) |
| `DB_HOST`          | Database hostname                                                  |
| `REDIS_ADDR`       | Redis address                                                      |

---

## 🧪 Development Workflow

**Adding a New Module:**

1.  Create `internal/modules/newmod/`.
2.  Create `routes.go`, `handler.go`, `service.go`, `store.go`.
3.  Register routes in `internal/platform/router/router.go`.

**Updating Documentation:**
Swagger docs are auto-generated on save in Dev mode.

```go
// Add annotations to your handlers
// @Summary Get Item
// @Router /api/v1/items [get]
```

---

## 🤝 Contributing

1.  Fork the repository
2.  Create your feature branch (`git checkout -b feature/amazing-feature`)
3.  Commit your changes (`git commit -m 'Add some amazing feature'`)
4.  Push to the branch (`git push origin feature/amazing-feature`)
5.  Open a Pull Request

---

## 📄 License

Distributed under the MIT License. See `LICENSE` for more information.
