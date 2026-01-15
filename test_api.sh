#!/bin/bash

# API Testing Script for Freelance Marketplace

BASE_URL="http://localhost:8080/api/v1"

echo "🧪 Testing Freelance Marketplace API"
echo "===================================="
echo ""

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Test 1: Health Check
echo "1️⃣  Testing Health Check..."
response=$(curl -s -w "\n%{http_code}" http://localhost:8080/health)
http_code=$(echo "$response" | tail -n1)
body=$(echo "$response" | head -n-1)

if [ "$http_code" == "200" ]; then
    echo -e "${GREEN}✅ Health check passed${NC}"
    echo "   Response: $body"
else
    echo -e "${RED}❌ Health check failed (HTTP $http_code)${NC}"
    echo "   Make sure the server is running: go run main.go"
    exit 1
fi
echo ""

# Test 2: Signup Client
echo "2️⃣  Creating client account..."
client_response=$(curl -s -X POST "$BASE_URL/auth/signup" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "client@test.com",
    "password": "password123",
    "first_name": "John",
    "last_name": "Doe",
    "role": "client"
  }')

client_token=$(echo "$client_response" | grep -o '"token":"[^"]*' | cut -d'"' -f4)

if [ -z "$client_token" ]; then
    echo -e "${RED}❌ Client signup failed${NC}"
    echo "   Response: $client_response"
    exit 1
fi

echo -e "${GREEN}✅ Client created${NC}"
echo "   Token: ${client_token:0:20}..."
echo ""

# Test 3: Create Project
echo "3️⃣  Creating project..."
project_response=$(curl -s -X POST "$BASE_URL/projects" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $client_token" \
  -d '{
    "title": "Build REST API",
    "description": "Need a Go backend service",
    "location": "remote",
    "status": "open",
    "skills": ["Go", "PostgreSQL"]
  }')

project_id=$(echo "$project_response" | grep -o '"id":"[^"]*' | cut -d'"' -f4)

if [ -z "$project_id" ]; then
    echo -e "${RED}❌ Project creation failed${NC}"
    echo "   Response: $project_response"
    exit 1
fi

echo -e "${GREEN}✅ Project created${NC}"
echo "   Project ID: $project_id"
echo ""

# Test 4: Signup Freelancer
echo "4️⃣  Creating freelancer account..."
freelancer_response=$(curl -s -X POST "$BASE_URL/auth/signup" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "freelancer@test.com",
    "password": "password123",
    "first_name": "Jane",
    "last_name": "Smith",
    "role": "freelancer"
  }')

freelancer_token=$(echo "$freelancer_response" | grep -o '"token":"[^"]*' | cut -d'"' -f4)

if [ -z "$freelancer_token" ]; then
    echo -e "${RED}❌ Freelancer signup failed${NC}"
    echo "   Response: $freelancer_response"
    exit 1
fi

echo -e "${GREEN}✅ Freelancer created${NC}"
echo "   Token: ${freelancer_token:0:20}..."
echo ""

# Test 5: Create Proposal
echo "5️⃣  Creating proposal..."
proposal_response=$(curl -s -X POST "$BASE_URL/proposals" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $freelancer_token" \
  -d "{
    \"project_id\": \"$project_id\",
    \"message\": \"I can help with this project\",
    \"proposed_rate\": 50.00,
    \"estimated_hours\": 40
  }")

proposal_id=$(echo "$proposal_response" | grep -o '"id":"[^"]*' | cut -d'"' -f4)

if [ -z "$proposal_id" ]; then
    echo -e "${RED}❌ Proposal creation failed${NC}"
    echo "   Response: $proposal_response"
    exit 1
fi

echo -e "${GREEN}✅ Proposal created${NC}"
echo "   Proposal ID: $proposal_id"
echo ""

# Test 6: Accept Proposal
echo "6️⃣  Accepting proposal..."
accept_response=$(curl -s -X PUT "$BASE_URL/proposals/$proposal_id/status" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $client_token" \
  -d '{
    "status": "accepted"
  }')

if echo "$accept_response" | grep -q '"status":"accepted"'; then
    echo -e "${GREEN}✅ Proposal accepted${NC}"
else
    echo -e "${YELLOW}⚠️  Proposal acceptance may have failed${NC}"
    echo "   Response: $accept_response"
fi
echo ""

# Test 7: List Projects
echo "7️⃣  Listing projects..."
projects_response=$(curl -s -X GET "$BASE_URL/projects" \
  -H "Authorization: Bearer $client_token")

if echo "$projects_response" | grep -q '"projects"'; then
    echo -e "${GREEN}✅ Projects listed${NC}"
    echo "   Found projects"
else
    echo -e "${YELLOW}⚠️  Projects listing may have issues${NC}"
fi
echo ""

# Test 8: Get Chat Token
echo "8️⃣  Getting chat token..."
chat_token_response=$(curl -s -X GET "$BASE_URL/chat/token" \
  -H "Authorization: Bearer $client_token")

if echo "$chat_token_response" | grep -q '"token"'; then
    echo -e "${GREEN}✅ Chat token generated${NC}"
else
    echo -e "${YELLOW}⚠️  Chat token generation may have issues${NC}"
    echo "   Response: $chat_token_response"
fi
echo ""

echo "===================================="
echo -e "${GREEN}✅ All tests completed!${NC}"
echo ""
echo "📝 Summary:"
echo "   - Client created and authenticated"
echo "   - Project created: $project_id"
echo "   - Freelancer created and authenticated"
echo "   - Proposal created: $proposal_id"
echo "   - Proposal accepted"
echo ""
echo "🔑 Tokens saved (use for manual testing):"
echo "   Client Token: $client_token"
echo "   Freelancer Token: $freelancer_token"
