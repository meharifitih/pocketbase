#!/bin/bash

# Startup script for Freelance Marketplace Backend

echo "🚀 Starting Freelance Marketplace Backend..."

# Check if .env exists
if [ ! -f .env ]; then
    echo "⚠️  .env file not found. Creating from .env.example..."
    if [ -f .env.example ]; then
        cp .env.example .env
        echo "✅ Created .env file. Please edit it with your configuration."
        echo "   Required: DB_*, JWT_SECRET, STREAM_API_KEY, STREAM_API_SECRET"
        exit 1
    else
        echo "❌ .env.example not found. Please create .env manually."
        exit 1
    fi
fi

# Check if dependencies are installed
echo "📦 Checking dependencies..."
if ! go list -m all > /dev/null 2>&1; then
    echo "📥 Installing dependencies..."
    go mod download
fi

# Check PostgreSQL connection
echo "🗄️  Checking PostgreSQL..."
if ! psql -h localhost -U postgres -d freelance_marketplace -c "SELECT 1" > /dev/null 2>&1; then
    echo "⚠️  PostgreSQL connection failed. Please ensure:"
    echo "   1. PostgreSQL is running"
    echo "   2. Database 'freelance_marketplace' exists"
    echo "   3. Schema has been applied (psql -U postgres -d freelance_marketplace -f database/schema.sql)"
    echo ""
    read -p "Continue anyway? (y/n) " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        exit 1
    fi
fi

# Check Redis (optional)
echo "🔴 Checking Redis..."
if ! redis-cli ping > /dev/null 2>&1; then
    echo "⚠️  Redis not running. Rate limiting will be disabled."
    echo "   Start Redis with: redis-server"
fi

# Start the server
echo "✅ Starting server..."
echo "📍 Server will be available at http://localhost:8080"
echo "🏥 Health check: http://localhost:8080/health"
echo ""
go run main.go
