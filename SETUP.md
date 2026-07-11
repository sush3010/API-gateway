# API Gateway Dashboard - Quick Start Guide

## Overview
The API Gateway Dashboard is a unified interface for discovering, exploring, and testing APIs from your PLATFORMX microservices. It provides:
- **Web GUI**: A modern React-based dashboard for visual API exploration
- **CLI Tool**: Command-line interface for scripting and automation
- **API Playground**: Interactive environment to test API endpoints
- **API Discovery**: Auto-discovery of all available microservice endpoints
- **Request Templates**: Pre-built templates for common operations
- **Request History**: Track and replay previous API requests

## Prerequisites
- Go 1.21 or higher
- Node.js 16+ (for web frontend)
- User-management microservice running on port 8080
- Logger-manager microservice running on port 8090

## Installation & Setup

### 1. Clone and Navigate
```bash
cd /Users/sushantkumar/go/src/api-gateway
```

### 2. Setup Environment
```bash
cp .env.example .env
```

Edit `.env` and update if needed:
```env
API_GATEWAY_PORT=8000
USER_MGT_URL=http://localhost:8080
LOGGER_URL=http://localhost:8090
JWT_SECRET=your-secret-key-change-in-production
```

### 3. Build the Server
```bash
make build
```

This creates `bin/api-gateway-server`

### 4. Build the CLI Tool
```bash
make build-cli
```

This creates `bin/api-gateway-cli`

### 5. Setup Web Frontend (Optional)
```bash
make web-install
make web-build
```

Or for development with hot reload:
```bash
make web-dev  # Runs on http://localhost:3000
```

## Running the Application

### Option 1: Run Locally (Recommended for Development)

**Terminal 1 - Start the API Server:**
```bash
make run
# Server will start on http://localhost:8000
```

**Terminal 2 (Optional) - Start web frontend dev server:**
```bash
make web-dev
# Runs on http://localhost:3000 with hot reload
```

### Option 2: Run with Docker Compose (Recommended for Integration Testing)

```bash
make docker-up
# This starts api-gateway, user-management, logger-manager, and infrastructure
# API Gateway: http://localhost:8000
```

Stop with:
```bash
make docker-down
```

## Using the Web Dashboard

1. **Open browser** and navigate to `http://localhost:8000`
2. **Login** with demo credentials:
   - Username: `admin`
   - Password: `password` (or your configured password)

3. **Explore Features:**
   - **Overview Tab**: See all discovered services and their health status
   - **API Explorer Tab**: Browse and view all available endpoints
   - **Playground Tab**: Test APIs with custom requests
   - **Templates Tab**: Use pre-built request templates

## Using the CLI Tool

### Interactive Mode
```bash
./bin/api-gateway-cli interactive
```

Then use commands like:
- `login` - Authenticate with credentials
- `list` - List all available APIs
- `call <service> <method> <path>` - Execute an API call
- `help` - Show available commands

### Command Mode Examples

```bash
# Login
./bin/api-gateway-cli auth login -u admin -p password

# List all APIs
./bin/api-gateway-cli api list

# Call user-management API
./bin/api-gateway-cli api call user-management GET /api/v1/users

# Call logger-manager API
./bin/api-gateway-cli api call logger-manager GET /api/v1/logs
```

## API Endpoints Reference

### Authentication
```
POST /api/v1/auth/login          - Login with credentials
POST /api/v1/auth/logout         - Logout
GET  /api/v1/auth/me             - Get current user
```

### API Discovery
```
GET  /api/v1/services                        - List all services
GET  /api/v1/services/{service}/endpoints    - Get endpoints for a service
GET  /api/v1/apis                            - List all APIs
```

### Playground & Testing
```
POST /api/v1/playground/request  - Execute an API request
GET  /api/v1/playground/history  - Get request history
```

### Templates
```
GET  /api/v1/templates                - List all templates
GET  /api/v1/templates/{templateId}   - Get template details
```

## Pre-built Templates

The dashboard includes templates for common operations:

1. **User Login** - Authenticate and get tokens
2. **List Users** - View all users with pagination
3. **Create User** - Create a new user account
4. **List Log Configs** - View log configurations
5. **Create Log Config** - Create a new log configuration
6. **Query Logs** - Query logs with filters

## Architecture

```
┌─────────────────────────────────────────┐
│     Web Browser (http://localhost:3000) │
│     React Dashboard UI                   │
└──────────────────┬──────────────────────┘
                   │ (HTTPS API calls)
┌──────────────────▼──────────────────────┐
│    API Gateway (http://localhost:8000)  │
│  - Authentication Handler                │
│  - API Discovery Service                 │
│  - Request Proxy & Execution             │
│  - Template Management                   │
└────┬────────────────────────┬────────────┘
     │                        │
┌────▼──────────────┐  ┌──────▼──────────────┐
│ User Management   │  │  Logger Manager     │
│ (http://8080)     │  │  (http://8090)      │
│ - Authentication  │  │  - Log Management   │
│ - User CRUD       │  │  - Config CRUD      │
│ - Roles & Policies│  │  - Log Query        │
└───────────────────┘  └────────────────────┘
```

## Project Structure

```
api-gateway/
├── cmd/
│   ├── server/main.go          - API server entry point
│   └── cli/main.go             - CLI tool entry point
├── internal/
│   ├── auth/                   - Authentication service
│   ├── config/                 - Configuration management
│   ├── discovery/              - API discovery service
│   ├── handler/                - HTTP handlers
│   ├── models/                 - Data models
│   ├── router/                 - Route setup
│   └── proxy/                  - HTTP proxy logic
├── web/                        - React frontend
│   ├── public/                 - Static files
│   └── src/
│       ├── pages/              - React pages (Login, Dashboard)
│       ├── components/         - Reusable components
│       ├── App.tsx            - Main app component
│       └── App.css            - Global styles
├── Makefile                    - Build commands
├── Dockerfile                  - Docker image definition
├── docker-compose.yml          - Multi-container setup
├── go.mod                      - Go dependencies
└── README.md                   - This file
```

## Development

### Adding a New API Endpoint

1. **Update Discovery Service** (`internal/discovery/discovery.go`):
   ```go
   {
       ID:           "unique-id",
       Service:      "service-name",
       Path:         "/api/v1/endpoint",
       Method:       "GET",
       Description:  "What this endpoint does",
       RequiresAuth: true,
       Tags:         []string{"tag1", "tag2"},
   }
   ```

2. **Update Handler** (`internal/handler/*.go`):
   Add new handler methods as needed

3. **Update Router** (`internal/router/router.go`):
   Add new routes to the router

### Adding a New Template

Edit `internal/handler/template_handler.go` and add to the templates map:
```go
"template-id": map[string]interface{}{
    "name":        "Template Name",
    "description": "What this template does",
    "service":     "service-name",
    "method":      "GET",
    "path":        "/api/v1/endpoint",
    "body":        map[string]interface{}{ /* request body */ },
}
```

## Troubleshooting

### Connection Issues
- Ensure user-management is running on 8080
- Ensure logger-manager is running on 8090
- Check `.env` file for correct service URLs

### Login Issues
- Verify user-management service is responding to health check
- Check credentials match those in user-management
- Look at service logs for authentication errors

### API Discovery Not Working
- Verify service URLs are correct in `.env`
- Check that services are healthy
- Review discovery service logs

## Next Steps

1. **Customize Templates** - Add templates for your specific use cases
2. **Add Request Validation** - Enhance playground with schema validation
3. **Implement Caching** - Cache API metadata for better performance
4. **Add Analytics** - Track which APIs are used most frequently
5. **Deploy to Kubernetes** - Use the provided Helm charts

## Contributing

- Follow the existing code structure
- Add tests for new features
- Update documentation for API changes
- Use meaningful commit messages

## License

Same as the PLATFORMX platform project
