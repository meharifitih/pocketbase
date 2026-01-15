# Quick Start Guide

## Prerequisites

- Go 1.21+
- PostgreSQL 12+
- Redis 6+
- GetStream account (for chat and video)

## Setup Steps

### 1. Install Dependencies

```bash
go mod download
```

### 2. Set Up Database

```bash
# Create database
createdb freelance_marketplace

# Run schema
psql -U postgres -d freelance_marketplace -f database/schema.sql
```

### 3. Configure Environment

```bash
cp .env.example .env
# Edit .env with your settings
```

Required environment variables:
- `DB_*` - PostgreSQL connection
- `JWT_SECRET` - Secret for JWT signing
- `STREAM_API_KEY` - GetStream API key
- `STREAM_API_SECRET` - GetStream API secret
- `REDIS_*` - Redis connection (for rate limiting)

### 4. Start Services

```bash
# Start Redis (if not running)
redis-server

# Start PostgreSQL (if not running)
# macOS: brew services start postgresql
# Linux: sudo systemctl start postgresql
```

### 5. Run the Server

```bash
go run main.go
```

Server will start on `http://localhost:8080`

## Test the API

### 1. Create a Client Account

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

Save the `token` from the response.

### 2. Create a Project

```bash
curl -X POST http://localhost:8080/api/v1/projects \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "title": "Build REST API",
    "description": "Need a Go backend service",
    "location": "remote",
    "status": "open",
    "skills": ["Go", "PostgreSQL"]
  }'
```

### 3. Create a Freelancer Account

```bash
curl -X POST http://localhost:8080/api/v1/auth/signup \
  -H "Content-Type: application/json" \
  -d '{
    "email": "freelancer@example.com",
    "password": "password123",
    "first_name": "Jane",
    "last_name": "Smith",
    "role": "freelancer"
  }'
```

### 4. Create a Proposal

```bash
curl -X POST http://localhost:8080/api/v1/proposals \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <freelancer_token>" \
  -d '{
    "project_id": "<project_id_from_step_2>",
    "message": "I can help with this project",
    "proposed_rate": 50.00,
    "estimated_hours": 40
  }'
```

### 5. Accept Proposal

```bash
curl -X PUT http://localhost:8080/api/v1/proposals/<proposal_id>/status \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <client_token>" \
  -d '{
    "status": "accepted"
  }'
```

### 6. Create Chat Channel

```bash
curl -X POST http://localhost:8080/api/v1/chat/channels \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <client_token>" \
  -d '{
    "project_id": "<project_id>"
  }'
```

### 7. Send a Message

```bash
curl -X POST http://localhost:8080/api/v1/chat/channels/<channel_id>/messages \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "text": "Hello! Let's discuss the project."
  }'
```

## Health Check

```bash
curl http://localhost:8080/health
```

Should return: `{"status":"ok"}`

## Troubleshooting

### Database Connection Error

- Verify PostgreSQL is running
- Check database credentials in `.env`
- Ensure database exists: `createdb freelance_marketplace`

### Redis Connection Error

- Verify Redis is running: `redis-cli ping`
- Check Redis connection in `.env`
- Rate limiting will be disabled if Redis is unavailable (but requests will still work)

### GetStream Errors

- Verify API keys in `.env`
- Check GetStream dashboard for account status
- Ensure API keys have chat and video permissions

### Port Already in Use

Change `PORT` in `.env` to a different port (e.g., `8081`)
