# Freelance Marketplace Backend

A backend service for a freelance marketplace connecting clients and freelancers with real-time chat, video, and audio calling capabilities using GetStream.

## Features

- **Authentication**: Email/password signup and login with JWT tokens
- **Projects**: Create and manage job posts (remote, on-site, hybrid)
- **Proposals**: Clients and freelancers can exchange proposals with status tracking
- **Milestones**: Break down projects into trackable milestones
- **Real-time Chat**: GetStream Chat integration for project communication
- **Video/Audio Calls**: GetStream Video integration for calls
- **Security**: Rate limiting, JWT authentication, permission-based access control
- **Soft Deletes**: All deletions are soft deletes (data preservation)

## Tech Stack

- **Language**: Go 1.21+
- **Framework**: Gin
- **Database**: PostgreSQL
- **Cache**: Redis (for rate limiting)
- **Real-time**: GetStream Chat & Video
- **Authentication**: JWT

## Prerequisites

- Go 1.21 or higher
- PostgreSQL 12+
- Redis 6+
- GetStream account with API keys

## Setup

### 1. Clone and Install Dependencies

```bash
cd /Users/chipchip/go/src/GetStream
go mod download
```

### 2. Database Setup

Create a PostgreSQL database:

```sql
CREATE DATABASE freelance_marketplace;
```

Run the schema:

```bash
psql -U postgres -d freelance_marketplace -f database/schema.sql
```

### 3. Environment Configuration

Copy `.env.example` to `.env` and configure:

```bash
cp .env.example .env
```

Edit `.env` with your settings:

```env
PORT=8080
ENV=development

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=freelance_marketplace
DB_SSLMODE=disable

JWT_SECRET=your-super-secret-jwt-key-change-in-production
JWT_EXPIRY=24h

STREAM_API_KEY=your-stream-api-key
STREAM_API_SECRET=your-stream-api-secret

REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0
```

### 4. Run the Server

```bash
go run main.go
```

The server will start on `http://localhost:8080`

## API Documentation

See [API_DOCUMENTATION.md](./API_DOCUMENTATION.md) for complete API reference.

## Database Schema

The database includes the following tables with soft delete support:

- `users` - User accounts (clients, freelancers, admins)
- `projects` - Job posts/projects
- `proposals` - Proposals from freelancers to clients
- `milestones` - Project milestones
- `chat_channels` - GetStream chat channel mappings

All tables include:
- `id` (UUID primary key)
- `created_at` (timestamp)
- `updated_at` (timestamp, auto-updated)
- `deleted_at` (timestamp, NULL for active records)

## Migrations from PocketBase

To migrate data from PocketBase:

1. Export your PocketBase data as JSON
2. Use the migration tool:

```bash
go run migrations/pocketbase_migration.go input.json output.sql
```

3. Review and apply the generated SQL:

```bash
psql -U postgres -d freelance_marketplace -f output.sql
```

## Project Structure

```
.
├── main.go                 # Application entry point
├── config/                 # Configuration management
├── models/                 # Data models
├── repository/             # Database access layer
├── handlers/               # HTTP request handlers
├── middleware/             # HTTP middleware (auth, rate limiting, logging)
├── services/               # Business logic (GetStream integration)
├── auth/                   # JWT authentication
├── database/               # Database schema and connection
├── migrations/             # Migration tools
└── API_DOCUMENTATION.md    # API documentation
```

## Security Features

- **JWT Authentication**: Secure token-based authentication
- **Rate Limiting**: 100 requests per minute per IP (Redis-backed)
- **Permission Checks**: Role-based access control (client/freelancer/admin)
- **Soft Deletes**: Data preservation with soft delete pattern
- **Input Validation**: Request validation using Gin's binding
- **SQL Injection Protection**: Parameterized queries

## GetStream Integration

### Chat

The service integrates GetStream Chat for real-time messaging:
- Automatic channel creation when proposals are accepted
- Token generation for frontend clients
- Message sending and retrieval

### Video/Audio Calls

GetStream Video integration for calls:
- Call token generation
- Call creation and management
- Support for both video and audio calls

## Testing

### Health Check

```bash
curl http://localhost:8080/health
```

### Example: Signup

```bash
curl -X POST http://localhost:8080/api/v1/auth/signup \
  -H "Content-Type: application/json" \
  -d '{
    "email": "client@example.com",
    "password": "password123",
    "first_name": "John",
    "last_name": "Doe",
    "role": "client"
  }'
```

### Example: Create Project

```bash
curl -X POST http://localhost:8080/api/v1/projects \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "title": "Build a REST API",
    "description": "Need a Go backend service",
    "location": "remote",
    "skills": ["Go", "PostgreSQL"]
  }'
```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | Server port | `8080` |
| `ENV` | Environment (development/production) | `development` |
| `DB_HOST` | PostgreSQL host | `localhost` |
| `DB_PORT` | PostgreSQL port | `5432` |
| `DB_USER` | Database user | `postgres` |
| `DB_PASSWORD` | Database password | `postgres` |
| `DB_NAME` | Database name | `freelance_marketplace` |
| `JWT_SECRET` | JWT signing secret | - |
| `JWT_EXPIRY` | JWT expiration | `24h` |
| `STREAM_API_KEY` | GetStream API key | - |
| `STREAM_API_SECRET` | GetStream API secret | - |
| `REDIS_HOST` | Redis host | `localhost` |
| `REDIS_PORT` | Redis port | `6379` |

## Production Deployment

1. Set `ENV=production` in `.env`
2. Use strong `JWT_SECRET`
3. Configure proper database credentials
4. Set up Redis for rate limiting
5. Configure GetStream API keys
6. Use reverse proxy (nginx) for HTTPS
7. Set up proper logging and monitoring

## License

MIT
