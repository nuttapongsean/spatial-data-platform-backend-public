# Spatial Data Platform Backend

A backend system for managing spatial data (Spatial Data Management) built with **Go**, **Echo Framework**, and **MongoDB**.

## 🚀 Key Features

- **User Management**: Core systems for user handling (Registration, Profile).
- **Authentication & Authorization**: JWT-based login system with token management (Refresh/Revocation).
- **Spatial Data Support**: Handles spatial data points using GeoJSON formats.
- **API Documentation**: Integrated OpenAPI/Swagger (Redoc) documentation accessible via browser.
- **Clean Architecture**: Decoupled code structure (Repository, UseCase, Handler) for better testability and scalability.

## 🛠️ Technology Stack

- **Language**: Go 1.24+
- **Web Framework**: [Echo (v4)](https://echo.labstack.com/)
- **Database**: [MongoDB](https://www.mongodb.com/) (via mongo-driver)
- **Authentication**: [JWT5](https://github.com/golang-jwt/jwt)
- **Documentation**: OpenAPI 3.0 + Redocly
- **Live Reload**: [Air](https://github.com/cosmtrek/air)

## 📁 Project Structure

```text
├── api/                # OpenAPI definitions (.yaml) per module
├── cmd/                # Application entry point (main.go)
├── docs/               # Generated Swagger UI and HTML Documentation
├── internal/           # Private application logic
│   ├── app/           # Application setup (Routes, Middleware)
│   ├── auth/          # Authentication module (Login, Password Reset)
│   ├── location/      # Spatial data management module (GeoJSON)
│   ├── user/          # User management module
│   ├── infrastructure/# Database/Config connections (MongoDB, Config)
│   └── shared/        # Shared code (Middleware, Utilities, JWT)
├── .air.toml           # Hot reload configuration for development
├── Makefile            # Commands for Build, Generate, and Run
└── go.mod              # Dependency management
```

## ⚙️ Getting Started

### 1. Configuration File (.env)

Create a `.env` file in the root directory and define the following variables:
```env
APP_PORT=8080
MONGO_URI=mongodb://localhost:27017
DB_NAME=spatial_platform
JWT_SECRET=your_jwt_secret_key
JWT_EXPIRE_TIME=24h
ALLOW_ORIGINS=http://localhost:3000
```

### 2. Install Dependencies

```bash
go mod tidy
```

### 3. Running the Application

**Development Mode (Hot Reload):**
```bash
make run
# or run air directly
```

**Standard Mode:**
```bash
go run cmd/main.go
```

**Docker Mode (Container):**
```bash
docker build -t spatial-backend .
docker run -p 8080:3000 --env-file .env spatial-backend
```

## 📖 API Documentation

Once the server is running, you can access the API documentation at:
- **Redoc UI**: `http://localhost:8080/docs` (or your configured port)
- **Swagger File**: `api/openapi.yaml`

## 🔨 Useful Commands (Makefile)

- `make generate`: Bundle OpenAPI files and prepare code.
- `make docs`: Generate fresh HTML API documentation.
- `make build`: Compile the project into a binary.
- `make test`: Run all unit tests.

---
Developed by **Nuttapong Saen**
# spatial-data-platform-backend-public
