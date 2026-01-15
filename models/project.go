package models

import (
	"time"

	"github.com/google/uuid"
)

type ProjectLocationType string

const (
	LocationRemote  ProjectLocationType = "remote"
	LocationOnSite  ProjectLocationType = "on-site"
	LocationHybrid  ProjectLocationType = "hybrid"
)

type ProjectStatus string

const (
	ProjectStatusDraft      ProjectStatus = "draft"
	ProjectStatusOpen       ProjectStatus = "open"
	ProjectStatusInProgress ProjectStatus = "in_progress"
	ProjectStatusCompleted  ProjectStatus = "completed"
	ProjectStatusCancelled  ProjectStatus = "cancelled"
)

type Project struct {
	ID          uuid.UUID         `json:"id" db:"id"`
	ClientID    uuid.UUID         `json:"client_id" db:"client_id"`
	Title       string            `json:"title" db:"title"`
	Description string            `json:"description" db:"description"`
	Location    ProjectLocationType `json:"location" db:"location"`
	Status      ProjectStatus     `json:"status" db:"status"`
	BudgetMin   *float64          `json:"budget_min,omitempty" db:"budget_min"`
	BudgetMax   *float64          `json:"budget_max,omitempty" db:"budget_max"`
	Currency    string            `json:"currency" db:"currency"`
	Skills      []string          `json:"skills" db:"skills"` // Stored as JSON array
	CreatedAt   time.Time         `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at" db:"updated_at"`
	DeletedAt   *time.Time        `json:"deleted_at,omitempty" db:"deleted_at"` // Soft delete
}

func (p *Project) IsDeleted() bool {
	return p.DeletedAt != nil
}
