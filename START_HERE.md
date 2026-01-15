# 🚀 Quick Start Guide - Start & Test the Project

## Step 1: Install Dependencies

```bash
cd /Users/chipchip/go/src/GetStream
go mod download
```

## Step 2: Set Up Database

### Create the database:
```bash
createdb freelance_marketplace
```

### Run the schema:
```bash
psql -U postgres -d freelance_marketplace -f database/schema.sql
```

**Note:** If you don't have PostgreSQL running, start it:
- **macOS:** `brew services start postgresql`
- **Linux:** `sudo systemctl start postgresql`

## Step 3: Configure Environment

Create a `.env` file:

```bash
# Copy the example (if it exists) or create manually
cat > .env << 'EOF'
PORT=8080
ENV=development

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=freelance_marketplace
DB_SSLMODE=disable

# JWT - CHANGE THIS IN PRODUCTION!
JWT_SECRET=your-super-secret-jwt-key-change-in-production-min-32-chars
JWT_EXPIRY=24h

# GetStream - Get these from https://dashboard.getstream.io/
STREAM_API_KEY=your-stream-api-key
STREAM_API_SECRET=your-stream-api-secret

# Redis (optional - for rate limiting)
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0
EOF
```

**Important:** 
- Replace `STREAM_API_KEY` and `STREAM_API_SECRET` with your actual GetStream credentials
- Change `JWT_SECRET` to a secure random string (at least 32 characters)
- Update database credentials if different

## Step 4: Start Redis (Optional)

Rate limiting requires Redis. If you don't have it, the server will still run but rate limiting will be disabled.

```bash
# macOS
brew install redis
brew services start redis

# Linux
sudo apt install redis-server
sudo systemctl start redis

# Or run manually
redis-server
```

## Step 5: Start the Server

### Option A: Use the startup script
```bash
./start.sh
```

### Option B: Run manually
```bash
go run main.go
```

You should see:
```
Server starting on port 8080
```

## Step 6: Test the API

### Option A: Use the test script
```bash
./test_api.sh
```

This will automatically:
- ✅ Test health check
- ✅ Create a client account
- ✅ Create a project
- ✅ Create a freelancer account
- ✅ Create a proposal
- ✅ Accept the proposal
- ✅ Test chat token generation

### Option B: Manual Testing

#### 1. Health Check
```bash
curl http://localhost:8080/health
```
Expected: `{"status":"ok"}`

#### 2. Create Client Account
```bash
curl -X POST http://localhost:8080/api/v1/auth/signup \
  -H "Content-Type: application/json" \
  -d '{
    "email": "client@test.com",
    "password": "password123",
    "first_name": "John",
    "last_name": "Doe",
    "role": "client"
  }'
```

Save the `token` from the response.

#### 3. Create Project
```bash
curl -X POST http://localhost:8080/api/v1/projects \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -d '{
    "title": "Build REST API",
    "description": "Need a Go backend service",
    "location": "remote",
    "status": "open",
    "skills": ["Go", "PostgreSQL"]
  }'
```

#### 4. List Projects
```bash
curl -X GET http://localhost:8080/api/v1/projects \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

## Common Issues & Solutions

### ❌ "Failed to connect to database"
- **Solution:** Make sure PostgreSQL is running and database exists
  ```bash
  # Check if PostgreSQL is running
  psql -U postgres -c "SELECT 1"
  
  # Create database if missing
  createdb freelance_marketplace
  ```

### ❌ "Failed to create stream chat client"
- **Solution:** Check your GetStream API keys in `.env`
- Get keys from: https://dashboard.getstream.io/
- Make sure keys are correct (no extra spaces)

### ❌ "Port 8080 already in use"
- **Solution:** Change port in `.env`:
  ```
  PORT=8081
  ```

### ❌ "Redis connection failed"
- **Solution:** This is OK! Rate limiting will be disabled but server will still work
- To enable: `redis-server` or `brew services start redis`

### ❌ "Permission denied" when running scripts
- **Solution:** Make scripts executable:
  ```bash
  chmod +x start.sh test_api.sh
  ```

## Next Steps

1. ✅ Server is running
2. ✅ API is tested
3. 📖 Read `API_DOCUMENTATION.md` for full API reference
4. 🔧 Customize `.env` for your needs
5. 🚀 Integrate with your frontend!

## API Endpoints Summary

- `GET /health` - Health check
- `POST /api/v1/auth/signup` - Create account
- `POST /api/v1/auth/login` - Login
- `GET /api/v1/projects` - List projects
- `POST /api/v1/projects` - Create project
- `POST /api/v1/proposals` - Create proposal
- `POST /api/v1/chat/channels` - Create chat channel
- `POST /api/v1/chat/channels/:id/messages` - Send message

See `API_DOCUMENTATION.md` for complete documentation.
