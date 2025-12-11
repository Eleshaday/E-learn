# E-Learning Go Backend

A Go-based REST API backend for an e-learning platform, built with clean architecture principles.

## Features

- **Authentication**: JWT-based auth with signup, login, password reset
- **Health Checks**: Liveness and readiness probes
- **Clean Architecture**: Service and repository layers for maintainability
- **MongoDB**: Document-based data persistence
- **Graceful Shutdown**: Proper signal handling and resource cleanup

## Tech Stack

- **Go 1.23+**
- **Gin**: HTTP web framework
- **MongoDB**: Database
- **JWT**: Authentication tokens
- **Zap**: Structured logging
- **Viper**: Configuration management

## Prerequisites

- Go 1.23 or higher
- MongoDB (local or remote)
- Environment variables configured (see `.env.example`)

## Setup

1. Clone the repository:
```bash
git clone https://github.com/Eleshaday/E-learn.git
cd E-learn
```

2. Install dependencies:
```bash
go mod download
```

3. Configure environment variables:
```bash
cp .env.example .env
# Edit .env with your configuration
```

4. Run the server:
```bash
go run cmd/server/main.go
```

## Environment Variables

Required environment variables:

- `JWT_SECRET`: Secret key for JWT token signing (required)
- `MONGODB_URL` or `MONGO_URI`: MongoDB connection string
- `MONGODB_DB`: Database name (default: `elearn`)
- `PORT`: Server port (default: `8080`)
- `HOST`: Server host (default: `0.0.0.0`)
- `NODE_ENV`: Environment (`development` or `production`)

Optional:
- `MONGO_TIMEOUT_SECONDS`: MongoDB connection timeout (default: `15`)
- `JWT_EXPIRATION_HOURS`: JWT token expiration in hours (default: `24`)
- `FRONTEND_URL`: Frontend URL for CORS (default: `http://localhost:5173`)

## API Endpoints

### Health
- `GET /healthz` - Health check
- `GET /readyz` - Readiness check (includes MongoDB connectivity)

### Authentication
- `POST /api/v1/auth/sendotp` - Send OTP to email
- `POST /api/v1/auth/signup` - Create new user account
- `POST /api/v1/auth/login` - Login and get JWT token
- `POST /api/v1/auth/changepassword` - Change password (protected)
- `POST /api/v1/auth/reset-password-token` - Request password reset token
- `POST /api/v1/auth/reset-password` - Reset password with token

## Project Structure

```
.
├── cmd/
│   └── server/          # Application entry point
├── internal/
│   ├── config/         # Configuration management
│   ├── database/       # Database connection
│   ├── di/             # Dependency injection container
│   ├── domain/         # Domain models and interfaces
│   ├── http/
│   │   ├── handlers/    # HTTP request handlers
│   │   └── middleware/ # HTTP middleware
│   ├── integrations/   # External service clients
│   ├── logger/         # Logging utilities
│   ├── repository/     # Data access layer
│   ├── server/         # HTTP server setup
│   ├── service/        # Business logic layer
│   └── utils/          # Utility functions
└── test/               # Test files
```

## Development

Run tests:
```bash
go test ./...
```

Build:
```bash
go build -o bin/server cmd/server/main.go
```

Run with specific port:
```bash
PORT=3000 go run cmd/server/main.go
```

## License

[Your License Here]

