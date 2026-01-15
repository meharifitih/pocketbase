# Freelance Marketplace API Documentation

Base URL: `http://localhost:8080/api/v1`

All endpoints require authentication except `/auth/signup` and `/auth/login`.

## Authentication

### Signup
**POST** `/auth/signup`

Create a new user account.

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "password123",
  "first_name": "John",
  "last_name": "Doe",
  "role": "client" // or "freelancer"
}
```

**Response:** `201 Created`
```json
{
  "token": "jwt_token_here",
  "user": {
    "id": "uuid",
    "email": "user@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "role": "client",
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

### Login
**POST** `/auth/login`

Authenticate and get JWT token.

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

**Response:** `200 OK`
```json
{
  "token": "jwt_token_here",
  "user": {
    "id": "uuid",
    "email": "user@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "role": "client"
  }
}
```

**Headers:**
```
Authorization: Bearer <token>
```

## Projects

### List Projects
**GET** `/projects?client_id=<uuid>&status=<status>&limit=20&offset=0`

Get list of projects with optional filters.

**Query Parameters:**
- `client_id` (optional): Filter by client ID
- `status` (optional): Filter by status (draft, open, in_progress, completed, cancelled)
- `limit` (optional): Number of results (default: 20, max: 100)
- `offset` (optional): Pagination offset (default: 0)

**Response:** `200 OK`
```json
{
  "projects": [
    {
      "id": "uuid",
      "client_id": "uuid",
      "title": "Project Title",
      "description": "Project description",
      "location": "remote", // remote, on-site, hybrid
      "status": "open",
      "budget_min": 1000.00,
      "budget_max": 5000.00,
      "currency": "USD",
      "skills": ["Go", "PostgreSQL"],
      "created_at": "2024-01-01T00:00:00Z"
    }
  ],
  "limit": 20,
  "offset": 0
}
```

### Get Project
**GET** `/projects/:id`

Get a specific project by ID.

**Response:** `200 OK`
```json
{
  "id": "uuid",
  "client_id": "uuid",
  "title": "Project Title",
  "description": "Project description",
  "location": "remote",
  "status": "open",
  "budget_min": 1000.00,
  "budget_max": 5000.00,
  "currency": "USD",
  "skills": ["Go", "PostgreSQL"],
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

### Create Project
**POST** `/projects`

Create a new project (clients only).

**Request Body:**
```json
{
  "title": "Project Title",
  "description": "Project description",
  "location": "remote", // remote, on-site, hybrid
  "status": "draft", // optional, defaults to draft
  "budget_min": 1000.00, // optional
  "budget_max": 5000.00, // optional
  "currency": "USD", // optional, defaults to USD
  "skills": ["Go", "PostgreSQL"] // optional
}
```

**Response:** `201 Created`

### Update Project
**PUT** `/projects/:id`

Update a project (project owner only).

**Request Body:** (all fields optional)
```json
{
  "title": "Updated Title",
  "description": "Updated description",
  "location": "hybrid",
  "status": "open",
  "budget_min": 2000.00,
  "budget_max": 6000.00,
  "currency": "EUR",
  "skills": ["Go", "PostgreSQL", "Docker"]
}
```

**Response:** `200 OK`

### Delete Project
**DELETE** `/projects/:id`

Soft delete a project (project owner only).

**Response:** `200 OK`
```json
{
  "message": "project deleted"
}
```

## Proposals

### Create Proposal
**POST** `/proposals`

Create a proposal for a project (freelancers only).

**Request Body:**
```json
{
  "project_id": "uuid",
  "message": "I'm interested in this project...",
  "proposed_rate": 50.00, // optional
  "currency": "USD", // optional, defaults to USD
  "estimated_hours": 40 // optional
}
```

**Response:** `201 Created`

### Get Proposal
**GET** `/proposals/:id`

Get a specific proposal (client or proposal creator only).

**Response:** `200 OK`
```json
{
  "id": "uuid",
  "project_id": "uuid",
  "freelancer_id": "uuid",
  "client_id": "uuid",
  "message": "Proposal message",
  "proposed_rate": 50.00,
  "currency": "USD",
  "estimated_hours": 40,
  "status": "sent", // sent, accepted, rejected, withdrawn
  "created_at": "2024-01-01T00:00:00Z"
}
```

### List Proposals by Project
**GET** `/projects/:project_id/proposals`

Get all proposals for a project.

**Response:** `200 OK`
```json
{
  "proposals": [...]
}
```

### List My Proposals
**GET** `/proposals/my`

Get all proposals created by the authenticated freelancer.

**Response:** `200 OK`
```json
{
  "proposals": [...]
}
```

### Update Proposal Status
**PUT** `/proposals/:id/status`

Update proposal status (client can accept/reject, freelancer can withdraw).

**Request Body:**
```json
{
  "status": "accepted" // accepted, rejected, withdrawn
}
```

**Response:** `200 OK`

### Delete Proposal
**DELETE** `/proposals/:id`

Soft delete a proposal (proposal creator only).

**Response:** `200 OK`
```json
{
  "message": "proposal deleted"
}
```

## Milestones

### Create Milestone
**POST** `/milestones`

Create a milestone for a project (project owner only).

**Request Body:**
```json
{
  "project_id": "uuid",
  "title": "Milestone 1",
  "description": "Complete feature X",
  "amount": 1000.00, // optional
  "currency": "USD", // optional, defaults to USD
  "due_date": "2024-02-01T00:00:00Z" // optional
}
```

**Response:** `201 Created`

### Get Milestone
**GET** `/milestones/:id`

Get a specific milestone.

**Response:** `200 OK`
```json
{
  "id": "uuid",
  "project_id": "uuid",
  "title": "Milestone 1",
  "description": "Complete feature X",
  "amount": 1000.00,
  "currency": "USD",
  "due_date": "2024-02-01T00:00:00Z",
  "status": "pending", // pending, in_progress, completed, rejected
  "created_at": "2024-01-01T00:00:00Z"
}
```

### List Milestones by Project
**GET** `/projects/:project_id/milestones`

Get all milestones for a project.

**Response:** `200 OK`
```json
{
  "milestones": [...]
}
```

### Update Milestone
**PUT** `/milestones/:id`

Update a milestone (project owner only).

**Request Body:** (all fields optional)
```json
{
  "title": "Updated Milestone",
  "description": "Updated description",
  "amount": 1500.00,
  "currency": "EUR",
  "due_date": "2024-03-01T00:00:00Z",
  "status": "in_progress"
}
```

**Response:** `200 OK`

### Delete Milestone
**DELETE** `/milestones/:id`

Soft delete a milestone (project owner only).

**Response:** `200 OK`
```json
{
  "message": "milestone deleted"
}
```

## Chat (GetStream Integration)

### Get Chat Token
**GET** `/chat/token`

Get GetStream chat token for the authenticated user.

**Response:** `200 OK`
```json
{
  "token": "stream_chat_token"
}
```

### Create Channel
**POST** `/chat/channels`

Create a chat channel for a project (requires accepted proposal).

**Request Body:**
```json
{
  "project_id": "uuid"
}
```

**Response:** `201 Created`
```json
{
  "id": "uuid",
  "project_id": "uuid",
  "channel_id": "stream_channel_id",
  "created_at": "2024-01-01T00:00:00Z"
}
```

### Send Message
**POST** `/chat/channels/:channel_id/messages`

Send a message in a chat channel.

**Request Body:**
```json
{
  "text": "Hello, how are you?"
}
```

**Response:** `200 OK`
```json
{
  "id": "message_id",
  "text": "Hello, how are you?",
  "user": {
    "id": "user_uuid"
  },
  "created_at": "2024-01-01T00:00:00Z"
}
```

### Get Messages
**GET** `/chat/channels/:channel_id/messages?limit=50`

Get messages from a chat channel.

**Query Parameters:**
- `limit` (optional): Number of messages (default: 50, max: 100)

**Response:** `200 OK`
```json
{
  "messages": [
    {
      "id": "message_id",
      "text": "Hello",
      "user": {
        "id": "user_uuid"
      },
      "created_at": "2024-01-01T00:00:00Z"
    }
  ]
}
```

## Video/Audio Calls (GetStream Integration)

### Get Call Token
**GET** `/video/token`

Get GetStream video/audio call token for the authenticated user.

**Response:** `200 OK`
```json
{
  "token": "stream_video_token"
}
```

### Create Call
**POST** `/video/calls`

Create a video or audio call for a project.

**Request Body:**
```json
{
  "project_id": "uuid",
  "call_type": "video" // or "audio"
}
```

**Response:** `201 Created`
```json
{
  "id": "call_id",
  "type": "video",
  "created_by": "system",
  "custom": {
    "project_id": "uuid"
  }
}
```

## Error Responses

All errors follow this format:

```json
{
  "error": "Error message here"
}
```

**Status Codes:**
- `200` - Success
- `201` - Created
- `400` - Bad Request
- `401` - Unauthorized
- `403` - Forbidden
- `404` - Not Found
- `409` - Conflict
- `429` - Too Many Requests
- `500` - Internal Server Error

## Rate Limiting

Rate limiting is applied to all authenticated endpoints:
- 100 requests per minute per IP address
- Returns `429 Too Many Requests` when exceeded

## Soft Deletes

All delete operations are soft deletes. Deleted records are marked with a `deleted_at` timestamp and excluded from queries.
