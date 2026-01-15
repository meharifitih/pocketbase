# Database Schema

## Overview

All tables use UUID primary keys and include soft delete support via `deleted_at` timestamps. All queries automatically filter out soft-deleted records.

## Tables

### users

User accounts for clients, freelancers, and admins.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | UUID | PRIMARY KEY | User identifier |
| email | VARCHAR(255) | UNIQUE, NOT NULL | User email |
| password | VARCHAR(255) | NOT NULL | Bcrypt hashed password |
| first_name | VARCHAR(100) | NOT NULL | First name |
| last_name | VARCHAR(100) | NOT NULL | Last name |
| role | VARCHAR(20) | NOT NULL, CHECK | Role: client, freelancer, admin |
| avatar_url | TEXT | NULL | Profile picture URL |
| bio | TEXT | NULL | User biography |
| created_at | TIMESTAMP | NOT NULL, DEFAULT NOW() | Creation timestamp |
| updated_at | TIMESTAMP | NOT NULL, DEFAULT NOW() | Last update timestamp |
| deleted_at | TIMESTAMP | NULL | Soft delete timestamp |

**Indexes:**
- `idx_users_email` on `email` (WHERE deleted_at IS NULL)
- `idx_users_role` on `role` (WHERE deleted_at IS NULL)

### projects

Job posts/projects created by clients.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | UUID | PRIMARY KEY | Project identifier |
| client_id | UUID | NOT NULL, FK → users(id) | Project owner |
| title | VARCHAR(255) | NOT NULL | Project title |
| description | TEXT | NOT NULL | Project description |
| location | VARCHAR(20) | NOT NULL, CHECK | Location type: remote, on-site, hybrid |
| status | VARCHAR(20) | NOT NULL, DEFAULT 'draft', CHECK | Status: draft, open, in_progress, completed, cancelled |
| budget_min | DECIMAL(12, 2) | NULL | Minimum budget |
| budget_max | DECIMAL(12, 2) | NULL | Maximum budget |
| currency | VARCHAR(10) | DEFAULT 'USD' | Currency code |
| skills | JSONB | DEFAULT '[]' | Array of required skills |
| created_at | TIMESTAMP | NOT NULL, DEFAULT NOW() | Creation timestamp |
| updated_at | TIMESTAMP | NOT NULL, DEFAULT NOW() | Last update timestamp |
| deleted_at | TIMESTAMP | NULL | Soft delete timestamp |

**Indexes:**
- `idx_projects_client_id` on `client_id` (WHERE deleted_at IS NULL)
- `idx_projects_status` on `status` (WHERE deleted_at IS NULL)
- `idx_projects_location` on `location` (WHERE deleted_at IS NULL)
- `idx_projects_skills` GIN index on `skills` (WHERE deleted_at IS NULL)

### proposals

Proposals from freelancers to clients for projects.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | UUID | PRIMARY KEY | Proposal identifier |
| project_id | UUID | NOT NULL, FK → projects(id) | Target project |
| freelancer_id | UUID | NOT NULL, FK → users(id) | Proposal creator |
| client_id | UUID | NOT NULL, FK → users(id) | Project owner |
| message | TEXT | NOT NULL | Proposal message |
| proposed_rate | DECIMAL(12, 2) | NULL | Proposed hourly/daily rate |
| currency | VARCHAR(10) | DEFAULT 'USD' | Currency code |
| estimated_hours | INTEGER | NULL | Estimated hours to complete |
| status | VARCHAR(20) | NOT NULL, DEFAULT 'sent', CHECK | Status: sent, accepted, rejected, withdrawn |
| created_at | TIMESTAMP | NOT NULL, DEFAULT NOW() | Creation timestamp |
| updated_at | TIMESTAMP | NOT NULL, DEFAULT NOW() | Last update timestamp |
| deleted_at | TIMESTAMP | NULL | Soft delete timestamp |

**Indexes:**
- `idx_proposals_project_id` on `project_id` (WHERE deleted_at IS NULL)
- `idx_proposals_freelancer_id` on `freelancer_id` (WHERE deleted_at IS NULL)
- `idx_proposals_client_id` on `client_id` (WHERE deleted_at IS NULL)
- `idx_proposals_status` on `status` (WHERE deleted_at IS NULL)
- `idx_proposals_unique_active` UNIQUE on `(project_id, freelancer_id)` (WHERE deleted_at IS NULL AND status != 'withdrawn')

### milestones

Project milestones for tracking progress.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | UUID | PRIMARY KEY | Milestone identifier |
| project_id | UUID | NOT NULL, FK → projects(id) | Parent project |
| title | VARCHAR(255) | NOT NULL | Milestone title |
| description | TEXT | NOT NULL | Milestone description |
| amount | DECIMAL(12, 2) | NULL | Payment amount for milestone |
| currency | VARCHAR(10) | DEFAULT 'USD' | Currency code |
| due_date | TIMESTAMP | NULL | Due date |
| status | VARCHAR(20) | NOT NULL, DEFAULT 'pending', CHECK | Status: pending, in_progress, completed, rejected |
| created_at | TIMESTAMP | NOT NULL, DEFAULT NOW() | Creation timestamp |
| updated_at | TIMESTAMP | NOT NULL, DEFAULT NOW() | Last update timestamp |
| deleted_at | TIMESTAMP | NULL | Soft delete timestamp |

**Indexes:**
- `idx_milestones_project_id` on `project_id` (WHERE deleted_at IS NULL)
- `idx_milestones_status` on `status` (WHERE deleted_at IS NULL)

### chat_channels

Mapping between projects and GetStream chat channels.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | UUID | PRIMARY KEY | Channel mapping identifier |
| project_id | UUID | NOT NULL, FK → projects(id) | Associated project |
| channel_id | VARCHAR(255) | NOT NULL, UNIQUE | GetStream channel ID |
| created_at | TIMESTAMP | NOT NULL, DEFAULT NOW() | Creation timestamp |
| updated_at | TIMESTAMP | NOT NULL, DEFAULT NOW() | Last update timestamp |
| deleted_at | TIMESTAMP | NULL | Soft delete timestamp |

**Indexes:**
- `idx_chat_channels_project_id` on `project_id` (WHERE deleted_at IS NULL)
- `idx_chat_channels_channel_id` on `channel_id` (WHERE deleted_at IS NULL)

## Relationships

```
users (1) ──< (many) projects
users (1) ──< (many) proposals (as freelancer)
users (1) ──< (many) proposals (as client)
projects (1) ──< (many) proposals
projects (1) ──< (many) milestones
projects (1) ──< (1) chat_channels
```

## Soft Delete Pattern

All tables implement soft deletes:
- `deleted_at` is NULL for active records
- `deleted_at` is set to current timestamp when deleted
- All queries automatically filter: `WHERE deleted_at IS NULL`
- No hard deletes are performed

## Auto-Update Timestamps

All tables have an `updated_at` trigger that automatically updates the timestamp on row updates.

## Data Types

- **UUID**: PostgreSQL UUID type (requires `uuid-ossp` extension)
- **JSONB**: PostgreSQL JSONB for flexible JSON storage (skills array)
- **DECIMAL(12, 2)**: Monetary values with 2 decimal places
- **TIMESTAMP**: Timezone-aware timestamps
