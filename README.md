# API Gateway Dashboard

A unified interface for discovering, exploring, and testing APIs from the PLATFORMX platform microservices. Provides both web GUI and CLI tools for seamless API interaction.

## Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                   API Gateway Dashboard                         │
├──────────────────┬─────────────────────┬───────────────────────┤
│  Web GUI (React) │  CLI Tool (cobra)   │  REST API Server      │
│  - Dashboard     │  - Command line     │  - Discovery          │
│  - API Explorer  │  - Interactive mode │  - Proxy              │
│  - Playground    │  - Scripting        │  - Auth handling      │
└────────────────┬─┴──────────────────┬──┴──────────┬────────────┘
                 │                    │             │
          ┌──────▼───────┬───────────┬┴─────────────▼──────────┐
          │              │           │                         │
          ▼              ▼           ▼                         ▼
    ┌──────────┐  ┌────────────┐ ┌────────────┐    ┌──────────────┐
    │ User Mgmt│  │   Logger   │ │  Kafka     │    │ API Templates│
    │ (8080)   │  │  Manager   │ │  (if any)  │    │ & Docs       │
    │          │  │  (8090)    │ │            │    │              │
    └──────────┘  └────────────┘ └────────────┘    └──────────────┘
```

## Features

| Feature | Description |
|---------|-------------|
| **Authentication** | Login via user-management service; JWT token management |
| **API Discovery** | Auto-discover and catalog all exposed APIs |
| **API Explorer** | Browse API endpoints with methods, parameters, responses |
| **Playground** | Test APIs with pre-built request templates |
| **Web Dashboard** | React-based UI for interactive exploration |
| **CLI Tool** | Command-line interface for scripting and automation |
| **API Documentation** | Built-in docs with examples and schemas |
| **Request History** | Track and replay previous API requests |
| **API Templates** | Pre-configured templates for common operations |

## Project Structure

```
api-gateway/
├── cmd/
│   ├── server/
│   │   └── main.go                      # API server entry point
│   └── cli/
│       └── main.go                      # CLI tool entry point
├── internal/
│   ├── auth/
│   │   └── auth.go                      # JWT token handling, login
│   ├── config/
│   │   └── config.go                    # Environment configuration
│   ├── discovery/
│   │   └── discovery.go                 # API discovery from services
│   ├── handler/
│   │   ├── auth_handler.go              # Login/logout endpoints
│   │   ├── api_handler.go               # API exploration endpoints
│   │   ├── proxy_handler.go             # Request proxy to services
│   │   ├── template_handler.go          # API template endpoints
│   │   └── health_handler.go            # Health check
│   ├── models/
│   │   ├── api.go                       # API endpoint models
│   │   ├── request.go                   # Request/response models
│   │   └── template.go                  # Template models
│   ├── proxy/
│   │   └── proxy.go                     # HTTP request routing
│   ├── templates/
│   │   └── templates.go                 # Pre-built API templates
│   └── router/
│       └── router.go                    # Route wiring
├── web/                                 # React frontend
│   ├── public/
│   ├── src/
│   │   ├── components/
│   │   ├── pages/
│   │   └── App.tsx
│   └── package.json
├── cli/                                 # CLI tool code
│   ├── cmd/
│   ├── config.go
│   └── interactive.go
├── Dockerfile
├── docker-compose.yml
├── Makefile
├── go.mod
└── README.md
```

## Quick Start

### Prerequisites
- Go 1.21+
- Node.js 16+ (for web frontend)
- Running instances of user-management and logger-manager services

### Running the Server

```bash
# Build
make build

# Run with environment variables
export USER_MGT_URL=http://localhost:8080
export LOGGER_URL=http://localhost:8090
export API_GATEWAY_PORT=8000

make run

# Or with Docker
docker-compose up
```

### Running the CLI

```bash
# Build CLI
make build-cli

# Interactive mode
./api-gateway-cli interactive

# Command mode
./api-gateway-cli auth login --username admin --password password
./api-gateway-cli api list
./api-gateway-cli api call user-management GET /api/v1/users
```

## API Reference

### Authentication

| Method | Path | Description |
|--------|------|-------------|
| POST | /api/v1/auth/login | Login with credentials |
| POST | /api/v1/auth/logout | Logout (clear session) |
| GET | /api/v1/auth/me | Get current user info |
| POST | /api/v1/auth/refresh | Refresh JWT token |

### API Discovery & Exploration

| Method | Path | Description |
|--------|------|-------------|
| GET | /api/v1/services | List all discovered services |
| GET | /api/v1/services/{name}/endpoints | Get endpoints for a service |
| GET | /api/v1/apis | List all available APIs |
| GET | /api/v1/apis/{id} | Get API details |

### API Playground

| Method | Path | Description |
|--------|------|-------------|
| POST | /api/v1/playground/request | Execute API request |
| GET | /api/v1/playground/history | Get request history |
| GET | /api/v1/playground/templates | List request templates |

### Proxy

| Method | Path | Description |
|--------|------|-------------|
| Any | /proxy/{service}/{path} | Route request to service |

## Environment Variables

```env
# Core
API_GATEWAY_PORT=8000

# Services
USER_MGT_URL=http://localhost:8080
LOGGER_URL=http://localhost:8090

# JWT Config
JWT_SECRET=your-secret-key-change-in-production

# CORS
ALLOWED_ORIGINS=http://localhost:3000,http://localhost:8000
```

## Web Dashboard

Access the web dashboard at `http://localhost:8000` after running the server. Features:
- Login page with user credentials
- Service overview showing all discovered services
- Detailed API explorer with endpoint browsing
- Interactive playground for testing APIs
- Request/response history

## Development

### Web Frontend Development

```bash
cd web
npm install
npm start  # Runs on http://localhost:3000
```

### Building Docker Image

```bash
make docker-build
```

## Contributing

Follow the existing code structure and patterns. All new features should include corresponding handler tests.
